package fsm

type (
	// InvalidTransitionError is returned when a guard prevents a state transition
	// from occurring for the specified event.
	InvalidTransitionError struct {
		// Event is the name of the event that was attempted.
		Event string
		// State is the current state from which the transition was blocked.
		State string
	}
	// UnknownEventError is returned when an event is fired that has no registered
	// transition for the object's current state.
	UnknownEventError struct {
		// Event is the name of the unrecognized event.
		Event string
	}
	// InternalError is returned when the FSM encounters an unexpected internal
	// condition, such as an unregistered type or invalid reflection state.
	InternalError struct{}
)

func (e InvalidTransitionError) Error() string {
	return "Event " + e.Event + " cannot transition from " + e.State
}

func (e UnknownEventError) Error() string {
	return "event " + e.Event + " does not exist"
}

func (InternalError) Error() string {
	return "internal error"
}
