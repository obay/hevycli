package e2e

import (
	"errors"
	"testing"
	"time"
)

const (
	// Hevy does not document its limit. It has lasted for more than two
	// minutes, and other sessions on the same machine can prolong it.
	limitPause  = 30 * time.Second
	limitBudget = 10 * time.Minute // for a whole run; the Makefile's -timeout leaves room for it

	// cliRateLimited is the exit code the README documents for RATE_LIMITED.
	cliRateLimited = 4
)

var errRateLimited = errors.New("not checked: Hevy's rate limit did not lift")

// rateLimit decides what happens when the API answers 429: wait and try again,
// until the run has waited for limitBudget in total. After that the run is
// invalid, and every later 429 ends its check at once. One value is shared by
// every request and command of a run.
type rateLimit struct {
	sleep  func(time.Duration)
	log    func(format string, args ...any)
	waited time.Duration
	gaveUp bool
}

// newRateLimit returns the rateLimit of the run that t is the top test of. If
// the limit does not lift, t fails with one message that says so.
func newRateLimit(t *testing.T, sleep func(time.Duration)) *rateLimit {
	l := &rateLimit{sleep: sleep, log: t.Logf}
	t.Cleanup(func() {
		if l.gaveUp {
			t.Errorf("RUN INVALID: Hevy's rate limit did not lift after %s of waiting. "+
				"Skipped checks were not tested; only checks marked FAIL below this test really failed. "+
				"Wait some minutes, make sure no other session uses the API, and run again.", l.waited)
		}
	})
	return l
}

// do calls try until it is not rate limited, waiting between the calls. It
// returns errRateLimited once the run has no waiting time left.
func (l *rateLimit) do(try func() (limited bool, err error)) error {
	for {
		limited, err := try()
		if err != nil || !limited {
			return err
		}
		if l == nil {
			return errRateLimited
		}
		if l.waited >= limitBudget {
			l.gaveUp = true
			return errRateLimited
		}
		l.log("rate limited by Hevy; trying again in %s (waited %s of at most %s)", limitPause, l.waited, limitBudget)
		l.sleep(limitPause)
		l.waited += limitPause
	}
}

// giveUp ends the test t, which cannot go on because of err. A rate limit is
// no result, so it skips t; the run as a whole still fails.
func (l *rateLimit) giveUp(t *testing.T, err error) {
	t.Helper()
	if errors.Is(err, errRateLimited) {
		t.Skip(err)
	}
	t.Fatal(err)
}
