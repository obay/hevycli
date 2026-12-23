# Run the live, read-only suite against the real Hevy API. Needs HEVYCLI_API_KEY.
# It waits out Hevy's rate limit for up to 10 minutes in total.
# REPO=/path/to/checkout tests the hevycli of another checkout.
.PHONY: e2e-live
e2e-live:
	HEVYCLI_E2E_REPO="$(abspath $(REPO))" go test -tags live -count=1 -timeout 30m -v -run '^TestLive$$' ./e2e
