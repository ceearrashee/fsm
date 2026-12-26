package fsm

import (
	"context"
	"fmt"
	"reflect"
	"sync"
)

type (
	// Guard is the legacy guard function type. It returns a boolean indicating
	// whether the transition is permitted, and an optional error for infrastructure
	// failures (e.g. database errors). Use IGuard for new guards that need to
	// return user-facing validation errors.
	Guard func(context.Context, *Event) (bool, error)

	// IGuard is the plugin interface for guard logic.
	// Implement this interface in domain packages and register instances via
	// EventTransition.GuardInstances. The FSM calls Guard for each registered
	// instance before executing a transition; a non-nil error cancels the
	// transition and propagates directly to the caller.
	//
	// Methods:
	//   - Guard: evaluates whether a state transition is permitted for the given object
	IGuard interface {
		// Guard evaluates whether a state transition is permitted for the given object.
		//
		// Parameters:
		//   - ctx: context for cancellation and deadline propagation
		//   - obj: the domain object undergoing the transition
		//
		// Returns:
		//   - error: non-nil if the transition should be canceled
		Guard(ctx context.Context, obj any) error
	}

	// Event represents a state machine event being processed during a transition.
	Event struct {
		// Event is the name of the event being fired.
		Event string
		// Source holds the domain object undergoing the transition.
		Source any
		// Destination is the target state the object will transition to.
		Destination State
	}

	// EventTransition defines a single transition rule in the FSM, specifying
	// the source states, target state, guards, and lifecycle callbacks.
	EventTransition struct {
		// Name is the identifier of the event that triggers this transition.
		Name string
		// From lists the source states from which this transition is valid.
		From []State
		// To is the destination state reached after a successful transition.
		To State
		// Guards holds legacy guard functions evaluated before the transition.
		Guards []Guard
		// GuardInstances holds IGuard implementations evaluated before the transition.
		GuardInstances []IGuard
		// After is an optional callback invoked after the state has been updated.
		After func(context.Context, *Event) error
		// Before is an optional callback invoked before the state is updated.
		Before func(context.Context, *Event) error
	}

	// Events is a slice of EventTransition definitions used to configure an FSM.
	Events []EventTransition

	fsm struct {
		column         string
		transitions    map[eventKey]State
		initialStates  map[State][]string
		guards         map[string][]Guard
		guardInstances map[string][]IGuard
		callbacks      map[cKey]func(context.Context, *Event) error
		instanceLocks  sync.Map // map[interface{}]*sync.Mutex for per-instance locking.
	}

	eventKey struct {
		event string
		src   State
	}

	cKey struct {
		event string
		cType string
	}
)

func newFSM(column string, events []EventTransition) *fsm {
	f := &fsm{
		column: column,
	}
	f.transitions = make(map[eventKey]State)
	f.guards = make(map[string][]Guard)
	f.guardInstances = make(map[string][]IGuard)
	f.callbacks = make(map[cKey]func(context.Context, *Event) error)
	f.initialStates = make(map[State][]string)

	for _, e := range events {
		if e.Guards != nil {
			f.guards[e.Name] = e.Guards
		}

		if e.GuardInstances != nil {
			f.guardInstances[e.Name] = e.GuardInstances
		}

		if e.After != nil {
			f.callbacks[cKey{event: e.Name, cType: "after"}] = e.After
		}

		if e.Before != nil {
			f.callbacks[cKey{event: e.Name, cType: "before"}] = e.Before
		}

		for _, src := range e.From {
			f.transitions[eventKey{event: e.Name, src: src}] = e.To
		}
	}

	for eventKey := range f.transitions {
		f.initialStates[eventKey.src] = append(f.initialStates[eventKey.src], eventKey.event)
	}

	return f
}

// getOrCreateInstanceLock returns or creates a mutex for the given instance
func (f *fsm) getOrCreateInstanceLock(s interface{}) *sync.Mutex {
	mu, _ := f.instanceLocks.LoadOrStore(s, &sync.Mutex{})
	return mu.(*sync.Mutex)
}

func (f *fsm) Fire(ctx context.Context, s interface{}, event string, options ...Option) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	// Setup options.
	args := &Options{}
	for _, option := range options {
		option(args)
	}

	state, err := f.getSourceState(s)
	if err != nil {
		return err
	}

	destination, ok := f.transitions[eventKey{event, State(state.String())}]
	if !ok {
		return UnknownEventError{event}
	}

	e := &Event{Event: event, Source: s, Destination: destination}

	if !args.SkipGuards {
		ok, err = f.guardEvent(ctx, e)
		if err != nil {
			return err
		}

		if !ok {
			return InvalidTransitionError{event, state.String()}
		}
	}

	// Lock this specific instance to allow concurrent transitions on different instances
	mu := f.getOrCreateInstanceLock(s)
	mu.Lock()
	defer mu.Unlock()

	err = f.beforeEventCallbacks(ctx, e)
	if err != nil {
		return err
	}

	state.SetString(string(destination))

	err = f.afterEventCallbacks(ctx, e)
	if err != nil {
		return err
	}

	return nil
}

func (f *fsm) MayFire(ctx context.Context, s interface{}, event string, options ...Option) (bool, error) {
	// Setup options.
	args := &Options{}
	for _, option := range options {
		option(args)
	}

	state, err := f.getSourceState(s)
	if err != nil {
		return false, err
	}

	destination, ok := f.transitions[eventKey{event, State(state.String())}]
	if !ok {
		return false, nil
	}

	e := &Event{Event: event, Source: s, Destination: destination}

	if !args.SkipGuards {
		ok, err = f.guardEvent(ctx, e)
		if err != nil {
			return false, err
		}
	}

	return ok, nil
}

func (f *fsm) GetPermittedEvents(ctx context.Context, s interface{}, options ...Option) ([]string, error) {
	state, err := f.getSourceState(s)
	if err != nil {
		return nil, err
	}

	events, ok := f.initialStates[State(state.String())]
	if !ok {
		return []string{}, nil
	}

	permittedEvents := []string{}
	for _, event := range events {
		ok, err := f.MayFire(ctx, s, event, options...)
		if err != nil {
			return nil, err
		}

		if ok {
			permittedEvents = append(permittedEvents, event)
		}
	}

	return permittedEvents, nil
}

func (f *fsm) GetPermittedStates(ctx context.Context, s interface{}, options ...Option) ([]State, error) {
	state, err := f.getSourceState(s)
	if err != nil {
		return nil, err
	}

	events, ok := f.initialStates[State(state.String())]
	if !ok {
		return []State{}, nil
	}

	permittedStates := []State{}
	for _, event := range events {
		destination, ok := f.transitions[eventKey{event, State(state.String())}]
		if !ok {
			return nil, UnknownEventError{event}
		}

		permittedStates = append(permittedStates, destination)
	}

	return permittedStates, nil
}

func (f *fsm) getSourceState(s interface{}) (state reflect.Value, err error) {
	val := reflect.ValueOf(s).Elem()

	if val.Kind() != reflect.Struct {
		return state, InternalError{}
	}

	state = val.FieldByName(f.column)
	if !state.IsValid() && !state.CanSet() && state.Kind() != reflect.String {
		return state, InternalError{}
	}

	return
}

func (f *fsm) guardEvent(ctx context.Context, e *Event) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, fmt.Errorf("context error: %w", err)
	}

	if fns, ok := f.guards[e.Event]; ok {
		for _, fn := range fns {
			if ok, err := fn(ctx, e); err != nil || !ok {
				return false, err
			}
		}
	}

	if instances, ok := f.guardInstances[e.Event]; ok {
		for _, g := range instances {
			if err := g.Guard(ctx, e.Source); err != nil {
				return false, fmt.Errorf("failed to guard event %s: %w", e.Event, err)
			}
		}
	}

	return true, nil
}

func (f *fsm) afterEventCallbacks(ctx context.Context, e *Event) error {
	fn, ok := f.callbacks[cKey{event: e.Event, cType: "after"}]
	if ok {
		return fn(ctx, e)
	}
	return nil
}

func (f *fsm) beforeEventCallbacks(ctx context.Context, e *Event) error {
	fn, ok := f.callbacks[cKey{event: e.Event, cType: "before"}]
	if ok {
		return fn(ctx, e)
	}
	return nil
}
