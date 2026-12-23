GO_VER_MIN := 1.22
GO_VER_MIN_PATCH := 12
GO_TOOLCHAIN_MIN := go$(GO_VER_MIN).$(GO_VER_MIN_PATCH)
GO ?= go
GOLANGCI_LINT ?= golangci-lint
GOVULNCHECK ?= govulncheck

# Go 1.22's internal linker does not write the LC_UUID required by modern macOS.
ifeq ($(shell uname -s),Darwin)
GO_TEST_MIN_LDFLAGS := -ldflags=-linkmode=external
endif

.PHONY: test test_min test_latest lint update_mod clean vuln

test: test_min test_latest lint

test_min:
	@echo "* Running unit tests with $(GO_TOOLCHAIN_MIN)"
	GOTOOLCHAIN=$(GO_TOOLCHAIN_MIN) $(GO) test -mod=readonly -race $(GO_TEST_MIN_LDFLAGS) ./...

# CI installs the latest stable Go before calling this target.
test_latest:
	GOTOOLCHAIN=local $(GO) version
	GOTOOLCHAIN=local $(GO) test -mod=readonly -race ./...

lint:
	$(GOLANGCI_LINT) run ./...

update_mod:
	GOTOOLCHAIN=$(GO_TOOLCHAIN_MIN) $(GO) get -u -t ./...
	GOTOOLCHAIN=$(GO_TOOLCHAIN_MIN) $(GO) mod tidy -go=$(GO_VER_MIN)
	$(MAKE) test_min

clean:
	$(GO) clean ./...

vuln:
	$(GOVULNCHECK) -test ./...
