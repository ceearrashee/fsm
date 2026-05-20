package fsm

type (
	// Options holds configuration flags that modify FSM query behavior.
	Options struct {
		// SkipGuards disables guard evaluation during MayFire, GetPermittedEvents, and GetPermittedStates checks.
		SkipGuards bool
	}

	// Option is a functional option for configuring FSM query behavior.
	Option func(*Options)
)

// SkipGuard returns an Option that controls whether guards are skipped
// during MayFire and permission checks.
//
// Parameters:
//   - value: true to skip guard evaluation, false to enforce it
//
// Returns:
//   - Option: a functional option that sets the SkipGuards flag
func SkipGuard(value bool) Option {
	return func(args *Options) {
		args.SkipGuards = value
	}
}
