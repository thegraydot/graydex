SHELL := /bin/bash

BINARY  := graydex
MODULE  := github.com/thegraydot/graydex
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -s -w -X $(MODULE)/cmd.Version=$(VERSION)

TAG ?= $(shell git describe --tags --abbrev=0 2>/dev/null)

.PHONY: help
help: ## Show this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "  %-18s %s\n", $$1, $$2}'

# BUILD
.PHONY: build
build: ## Build the binary to dist/
	@go build -ldflags="$(LDFLAGS)" -o dist/$(BINARY) .

.PHONY: snapshot
snapshot: ## Build a snapshot release with goreleaser
	@goreleaser release --snapshot --clean

# LINT
.PHONY: fmt
fmt: ## Format source files
	@gofmt -w .

.PHONY: fmt_check
fmt_check: ## Check source files are formatted
	@out="$$(gofmt -l .)"; \
	if [[ -n "$$out" ]]; then \
	  printf 'These files are not gofmt-clean:\n%s\n' "$$out" >&2; \
	  exit 1; \
	fi

.PHONY: mod_check
mod_check: ## Check go.mod and go.sum are tidy
	@go mod tidy && git diff --exit-code go.mod go.sum

.PHONY: vet
vet: ## Run go vet
	@go vet ./...

.PHONY: check_cross
check_cross: ## Type-check the windows and darwin builds
	@GOOS=windows go vet ./...
	@GOOS=darwin go vet ./...

# TEST
.PHONY: test
test: ## Run tests with the race detector
	@go test -race -count=1 ./...

.PHONY: test_coverage
test_coverage: ## Run tests with a coverage report (internal/ only; cmd/ is wiring)
	@go test -race -count=1 -coverpkg=./internal/... -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out
	@rm coverage.out

# The binary embeds internal/web/templates, so validating the embedded content
# means rendering it. The web package's tests are the only thing that does.
.PHONY: check
check: ## Validate the embedded web templates render
	@go test -race -count=1 ./internal/web/...

.PHONY: check_all
check_all: fmt_check mod_check vet check_cross check ## Run all static checks

.PHONY: vuln
vuln: ## Scan for known vulnerabilities reachable from this code
	@go run golang.org/x/vuln/cmd/govulncheck@latest ./...

# GET
.PHONY: get_changelog
get_changelog: ## Print release notes for TAG to stdout (override with TAG=v1.0.0)
	@tag="$(TAG)"; tag="$${tag#v}"; \
	if [[ -z "$$tag" ]]; then \
	  printf 'get_changelog: TAG is empty; pass TAG=v1.0.0 or create a git tag\n' >&2; \
	  exit 1; \
	fi; \
	notes="$$(awk -v tag="$$tag" ' \
	  /^## / { if (found) exit; if (index($$0,"## "tag" ")==1 || $$0=="## "tag) found=1; next } \
	  found { lines[n++]=$$0 } \
	  END { \
	    s=0; while (s<n && lines[s]~/^[[:space:]]*$$/) s++; \
	    e=n-1; while (e>=s && lines[e]~/^[[:space:]]*$$/) e--; \
	    for (i=s;i<=e;i++) print lines[i] \
	  }' CHANGELOG.md)"; \
	if [[ -z "$$notes" ]]; then \
	  printf 'get_changelog: no CHANGELOG entry for %s\n' "$$tag" >&2; \
	  exit 1; \
	fi; \
	printf '%s\n' "$$notes"

# TASKS
.PHONY: ci
ci: check_all test ## Run all CI checks locally

.PHONY: clean
clean: ## Remove build artefacts
	@rm -rf dist/ coverage.out install.sh install.ps1 checksums.txt checksums.txt.sigstore.json
