package fsm

import (
	"context"
	"fmt"
)

type (
	// Chain is a composite IGuard that runs a sequence of guards in order.
	// It implements IGuard itself, so it can be nested or used wherever IGuard is accepted.
	// The first guard to return a non-nil error stops execution and returns that error.
	Chain struct {
		Guards []IGuard
	}
)

// Guard implements IGuard. It iterates over all guards in order, returning the
// first non-nil error encountered, or nil if all guards pass.
//
// Parameters:
//   - ctx: context passed to each guard.
//   - obj: the domain object being transitioned (typically *Event or similar).
//
// Returns:
//   - error: the first validation error from any guard, or nil if all pass.
func (c *Chain) Guard(ctx context.Context, obj any) error {
	for _, g := range c.Guards {
		if err := g.Guard(ctx, obj); err != nil {
			return fmt.Errorf("guard chain failed: %w", err)
		}
	}

	return nil
}
