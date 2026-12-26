package fsm

type (
	// Options holds configuration flags that modify how the FSM fires and queries events.
	Options struct {
		// SkipGuards disables guard evaluation during Fire, MayFire, GetPermittedEvents, and GetPermittedStates.
		SkipGuards bool
	}

	// Option is a functional option for configuring how the FSM fires and queries events.
	Option func(*Options)
)

// SkipGuard returns an Option that controls whether guards are skipped
// during Fire, MayFire and permission checks.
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
