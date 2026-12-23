package e2e

import (
	"testing"
	"time"
)

// rateLimit decides what happens when the API answers 429. One value is shared
// by every request and command of a run.
type rateLimit struct {
	sleep func(time.Duration)
}

// newRateLimit returns the rateLimit of the run that t is the top test of.
func newRateLimit(t *testing.T, sleep func(time.Duration)) *rateLimit {
	return &rateLimit{sleep: sleep}
}

// giveUp ends the test t, which cannot go on because of err.
func (l *rateLimit) giveUp(t *testing.T, err error) {
	t.Helper()
	t.Fatal(err)
}

// do calls try until it is not rate limited, waiting between the calls. After
// the last wait it returns what the last call left behind.
func (l *rateLimit) do(try func() (limited bool, err error)) error {
	for attempt := 1; ; attempt++ {
		limited, err := try()
		if err != nil || !limited || attempt == 4 {
			return err
		}
		l.sleep(time.Duration(attempt) * 5 * time.Second)
	}
}
