package stick

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"
)

// neverPattern does not match any text.
var neverPattern = regexp.MustCompile(`[^\s\S]`)

// rebootGrace is the time given to the stick to close the connection.
const rebootGrace = 5 * time.Second

// Timing contains the durations to use while waiting for the stick.
type Timing struct {
	// Retry is the time between two attempts.
	Retry time.Duration
	// Appear is the maximum time to plug the stick in and to reach it.
	Appear time.Duration
	// Refused is the maximum time during which a device may refuse telnet or be busy:
	// a stick refuses it for a few seconds when it starts.
	Refused time.Duration
	// Restart is the time that the stick needs to stop.
	Restart time.Duration
	// Return is the maximum time for the stick to answer after a restart.
	Return time.Duration
	// Accept is the maximum time for Orange to accept the stick.
	Accept time.Duration
}

// DefaultTiming suits a real stick, which starts in about 90 seconds.
var DefaultTiming = Timing{
	Retry:   3 * time.Second,
	Appear:  10 * time.Minute,
	Refused: 90 * time.Second,
	Restart: 10 * time.Second,
	Return:  5 * time.Minute,
	Accept:  3 * time.Minute,
}

// Wait connects to the stick as soon as it answers.
func Wait(ctx context.Context, address string, timing Timing) (*Stick, error) {
	start := time.Now()
	var refusedSince time.Time
	for {
		stick, err := Dial(ctx, address)
		if err == nil {
			if err = stick.Check(); err == nil {
				return stick, nil
			}
			stick.Close()
		}
		switch {
		case ctx.Err() != nil:
			return nil, ctx.Err()
		case errors.Is(err, ErrLogin), errors.Is(err, ErrNotLEOX):
			return nil, err
		case !errors.Is(err, ErrTelnetClosed) && !errors.Is(err, ErrBusy):
			refusedSince = time.Time{}
		case refusedSince.IsZero():
			refusedSince = time.Now()
		case time.Since(refusedSince) > timing.Refused:
			return nil, err
		}
		if time.Since(start) > timing.Appear {
			return nil, err
		}
		if err := sleep(ctx, timing.Retry); err != nil {
			return nil, err
		}
	}
}

// Restart restarts the stick and connects to it again.
func Restart(ctx context.Context, stick *Stick, address string, timing Timing) (*Stick, error) {
	if err := stick.Reboot(); err != nil {
		return nil, err
	}
	// Without this pause, GO-BOX could connect to a stick that is still stopping.
	if err := sleep(ctx, timing.Restart); err != nil {
		return nil, err
	}
	timing.Appear = timing.Return
	stick, err := Wait(ctx, address, timing)
	if err != nil {
		return nil, fmt.Errorf("the stick did not come back after its restart: %w", err)
	}
	return stick, nil
}

// WaitAccepted waits until Orange accepts the stick, and returns the last state.
// It calls changed each time the state changes.
func (s *Stick) WaitAccepted(ctx context.Context, timing Timing, changed func(State)) (State, error) {
	start := time.Now()
	for last, first := State(""), true; ; first = false {
		state, err := s.State()
		if err != nil {
			return last, err
		}
		if first || state != last {
			changed(state)
		}
		last = state
		if state == Accepted || time.Since(start) > timing.Accept {
			return state, nil
		}
		if err := sleep(ctx, timing.Retry); err != nil {
			return state, err
		}
	}
}

func sleep(ctx context.Context, duration time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(duration):
		return nil
	}
}
