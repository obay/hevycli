# The command contract. README.md says what each command needs and prints.
# Pinned tools: change a version here and nowhere else.
GITLEAKS     := go run github.com/zricethezav/gitleaks/v8@v8.30.1
# CI names the same version of the linter in ci.yaml.
GOLANGCI     := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
GOVULNCHECK  := go run golang.org/x/vuln/cmd/govulncheck@v1.11.0
PRETTIER     := npx --yes prettier@3.10.3
MARKDOWNLINT := npx --yes markdownlint-cli2@0.25.0
GORELEASER   ?= goreleaser

# The release identity: the tag without its v, or the tag, the number of
# commits since and the commit. "-dirty" means uncommitted changes.
VERSION = $(shell git describe --tags --always --dirty | sed 's/^v//')

.PHONY: build
build:
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X github.com/obay/hevycli/cmd.Version=$(VERSION)" -o hevycli .

# The second run forces colour on, as a colour terminal does: these tests
# compare plain text and must pass there too. The third gives every test that
# asks for JSON the output in axi, turned into JSON: see run in cmd/cli_test.go.
.PHONY: test
test:
	go test -race ./...
	CLICOLOR_FORCE=1 TERM=xterm-256color go test ./cmd/...
	HEVYCLI_TEST_AXI=1 go test ./cmd

.PHONY: lint
lint:
	$(GOLANGCI) run --timeout=5m --build-tags=live

.PHONY: scan
scan: scan-secrets scan-vulnerabilities

# Every commit of this branch. Known test values: .gitleaksignore
.PHONY: scan-secrets
scan-secrets:
	$(GITLEAKS) git --redact --no-banner --log-opts=HEAD .

.PHONY: scan-vulnerabilities
scan-vulnerabilities:
	$(GOVULNCHECK) ./...

# Fails only for calls of vulnerable functions that the commit BASE does not
# have. CI runs it on pull requests, where it blocks the merge.
BASE ?= origin/main
.PHONY: scan-new-vulnerabilities
scan-new-vulnerabilities:
	go run ./scripts/newvulns $(BASE) $(GOVULNCHECK) -format json ./...

# The release archives, unpublished and unsigned, in dist/. Built with the Go
# of a release, which Go downloads when another version is installed.
.PHONY: package
package:
	GOTOOLCHAIN=go$$(cat .go-version) $(GORELEASER) release --snapshot --clean --skip=sign

.PHONY: smoke
smoke:
	sh scripts/smoke.sh

.PHONY: version
version:
	@echo $(VERSION)

# package-lock.json in scripts/mermaidcheck pins the tools of the Mermaid check.
.PHONY: docs
docs:
	$(PRETTIER) --prose-wrap never --print-width Infinity --check $$(git ls-files '*.md')
	$(MARKDOWNLINT) "**/*.md"
	go run ./scripts/doccheck
	npm ci --prefix scripts/mermaidcheck --ignore-scripts --no-audit --no-fund
	npm test --prefix scripts/mermaidcheck
	node scripts/mermaidcheck/check.mjs $$(git ls-files '*.md')

# Asks GitHub about the commit REF, which has to be pushed. Needs gh.
REF ?= $(shell git rev-parse HEAD)
.PHONY: codeowners
codeowners:
	sh scripts/codeowners.sh $(REF)

# Run the live, read-only suite against the real Hevy API. Needs HEVYCLI_API_KEY.
# It waits out Hevy's rate limit for up to 10 minutes in total.
# REPO=/path/to/checkout tests the hevycli of another checkout.
.PHONY: e2e-live
e2e-live:
	HEVYCLI_E2E_REPO="$(abspath $(REPO))" go test -tags live -count=1 -timeout 30m -v -run '^TestLive$$' ./e2e
