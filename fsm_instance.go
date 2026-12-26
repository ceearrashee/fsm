package fsm

import (
	"context"
	"reflect"
)

type (
	// FSM is the top-level finite state machine registry that manages per-type
	// state machine configurations and dispatches transitions.
	FSM struct {
		// machines maps a Go type to its corresponding state machine configuration.
		machines map[reflect.Type]*fsm
	}
)

// NewFSM creates and returns an empty FSM instance ready for machine registration.
//
// Returns:
//   - *FSM: a new FSM with an initialized machine registry
func NewFSM() *FSM {
	f := &FSM{}
	f.machines = make(map[reflect.Type]*fsm)
	return f
}

// Register associates a state machine configuration with a specific Go type.
//
// Parameters:
//   - tag: the reflect.Type of the domain object to register
//   - column: the struct field name that holds the state value
//   - events: the list of transition definitions for this machine
//
// Returns:
//   - error: always nil; reserved for future validation
func (f *FSM) Register(tag reflect.Type, column string, events []EventTransition) error {
	f.machines[tag] = newFSM(column, events)
	return nil
}

// Fire executes a named state transition on the given object.
//
// Parameters:
//   - ctx: context for cancellation and deadline propagation
//   - s: pointer to the domain object to transition
//   - event: the name of the event to fire
//   - options: optional modifiers, e.g. SkipGuard to bypass guard evaluation; callbacks still run
//
// Returns:
//   - error: if the transition fails
//
// Errors:
//   - InternalError if no machine is registered for the object's type
//   - UnknownEventError if the event does not exist for the current state
//   - InvalidTransitionError if a guard prevents the transition
//   - ctx.Err() if the context is canceled or expired
func (f *FSM) Fire(ctx context.Context, s interface{}, event string, options ...Option) error {
	machine, ok := f.machines[reflect.TypeOf(s)]
	if !ok {
		return InternalError{}
	}

	return machine.Fire(ctx, s, event, options...)
}

// MayFire reports whether a named event can be fired for the given object
// without executing the transition.
//
// Parameters:
//   - ctx: context for cancellation and deadline propagation
//   - s: pointer to the domain object to check
//   - event: the name of the event to check
//   - options: optional modifiers, e.g. SkipGuard to bypass guard evaluation
//
// Returns:
//   - bool: true if the transition is permitted
//   - error: if the check itself fails
//
// Errors:
//   - InternalError if no machine is registered for the object's type
func (f *FSM) MayFire(ctx context.Context, s interface{}, event string, options ...Option) (bool, error) {
	machine, ok := f.machines[reflect.TypeOf(s)]
	if !ok {
		return false, InternalError{}
	}

	return machine.MayFire(ctx, s, event, options...)
}

// GetPermittedEvents returns the names of all events that can currently be
// fired for the given object based on its state and active guards.
//
// Parameters:
//   - ctx: context for cancellation and deadline propagation
//   - s: pointer to the domain object to inspect
//   - options: optional modifiers, e.g. SkipGuard to bypass guard evaluation
//
// Returns:
//   - []string: names of all currently permitted events
//   - error: if the evaluation fails
//
// Errors:
//   - InternalError if no machine is registered for the object's type
func (f *FSM) GetPermittedEvents(ctx context.Context, s interface{}, options ...Option) ([]string, error) {
	machine, ok := f.machines[reflect.TypeOf(s)]
	if !ok {
		return nil, InternalError{}
	}

	return machine.GetPermittedEvents(ctx, s, options...)
}

// GetPermittedStates returns all destination states reachable from the
// object's current state. Unlike GetPermittedEvents, guards are never evaluated;
// all structurally valid transitions are returned regardless of guard conditions.
// The options parameter is accepted for API consistency but has no effect here.
//
// Parameters:
//   - ctx: context for cancellation and deadline propagation
//   - s: pointer to the domain object to inspect
//   - options: accepted for API consistency; guards are not evaluated and SkipGuard has no effect
//
// Returns:
//   - []State: all states reachable via valid transitions from the current state
//   - error: if the evaluation fails
//
// Errors:
//   - InternalError if no machine is registered for the object's type
//   - UnknownEventError if an internal transition key is inconsistent
func (f *FSM) GetPermittedStates(ctx context.Context, s interface{}, options ...Option) ([]State, error) {
	machine, ok := f.machines[reflect.TypeOf(s)]
	if !ok {
		return nil, InternalError{}
	}

	return machine.GetPermittedStates(ctx, s, options...)
}

// Release removes the instance lock for the given object from memory.
// This is optional and should be called when an instance is no longer needed
// to prevent memory accumulation in long-running applications.
func (f *FSM) Release(s interface{}) {
	machine, ok := f.machines[reflect.TypeOf(s)]
	if !ok {
		return
	}

	machine.instanceLocks.Delete(s)
}
