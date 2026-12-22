GO ?= go
BINARY ?= jotxt
DIST ?= dist
GOFLAGS_BUILD ?= -trimpath
LDFLAGS ?= -s -w

CROSS_BINS := \
	$(DIST)/jotxt-linux-amd64 \
	$(DIST)/jotxt-linux-arm64 \
	$(DIST)/jotxt-darwin-amd64 \
	$(DIST)/jotxt-darwin-arm64 \
	$(DIST)/jotxt-windows-amd64.exe \
	$(DIST)/jotxt-windows-arm64.exe

WINDOWS_LDFLAGS ?= $(LDFLAGS) -H=windowsgui

.PHONY: all build test vet run docker-build docker-up docker-down cross winres clean

all: build

build:
	CGO_ENABLED=0 GOTOOLCHAIN=local $(GO) build $(GOFLAGS_BUILD) -ldflags="$(LDFLAGS)" -o $(BINARY) .

test:
	$(GO) test . ./internal/...

vet:
	$(GO) vet . ./internal/...

winres:
	python3 scripts/gen-winres.py

run:
	CGO_ENABLED=0 GOTOOLCHAIN=local $(GO) run .

docker-build:
	docker build -t jotxt:local .

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

cross: $(CROSS_BINS)

$(DIST)/jotxt-linux-amd64:
	@mkdir -p $(DIST)
	CGO_ENABLED=0 GOTOOLCHAIN=local GOOS=linux GOARCH=amd64 $(GO) build $(GOFLAGS_BUILD) -ldflags="$(LDFLAGS)" -o $@ .

$(DIST)/jotxt-linux-arm64:
	@mkdir -p $(DIST)
	CGO_ENABLED=0 GOTOOLCHAIN=local GOOS=linux GOARCH=arm64 $(GO) build $(GOFLAGS_BUILD) -ldflags="$(LDFLAGS)" -o $@ .

$(DIST)/jotxt-darwin-amd64:
	@mkdir -p $(DIST)
	CGO_ENABLED=0 GOTOOLCHAIN=local GOOS=darwin GOARCH=amd64 $(GO) build $(GOFLAGS_BUILD) -ldflags="$(LDFLAGS)" -o $@ .

$(DIST)/jotxt-darwin-arm64:
	@mkdir -p $(DIST)
	CGO_ENABLED=0 GOTOOLCHAIN=local GOOS=darwin GOARCH=arm64 $(GO) build $(GOFLAGS_BUILD) -ldflags="$(LDFLAGS)" -o $@ .

$(DIST)/jotxt-windows-amd64.exe:
	@mkdir -p $(DIST)
	CGO_ENABLED=0 GOTOOLCHAIN=local GOOS=windows GOARCH=amd64 $(GO) build $(GOFLAGS_BUILD) -ldflags="$(WINDOWS_LDFLAGS)" -o $@ .

$(DIST)/jotxt-windows-arm64.exe:
	@mkdir -p $(DIST)
	CGO_ENABLED=0 GOTOOLCHAIN=local GOOS=windows GOARCH=arm64 $(GO) build $(GOFLAGS_BUILD) -ldflags="$(WINDOWS_LDFLAGS)" -o $@ .

clean:
	rm -rf $(DIST)
	rm -f $(BINARY)
