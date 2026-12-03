# Makefile — Faîtage (suite Géomètre). Compilation croisée sans cgo vers
# Windows amd64 et arm64 ; builds reproductibles (-trimpath, buildid vide).
GO       ?= go
TOOL     := faitage
VERSION  ?= $(or $(shell git describe --tags --match 'v*' --always --dirty 2>/dev/null | sed 's/^v//'),0.0.0-dev)
COMMIT   ?= $(shell git rev-parse --short=12 HEAD 2>/dev/null || echo inconnu)
DATE     ?= $(shell git log -1 --format=%cI 2>/dev/null || echo inconnue)
PKG_BI   := github.com/maxb1906/socle/v2/buildinfo
LDFLAGS  := -s -w -buildid= -X $(PKG_BI).Version=$(VERSION) -X $(PKG_BI).Commit=$(COMMIT) -X $(PKG_BI).Date=$(DATE)
DIST     ?= dist

.PHONY: all fmt-check vet lint test build-all windows clean

all: fmt-check vet test build-all

fmt-check:
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)

vet:
	$(GO) vet ./...
	GOOS=windows GOARCH=amd64 $(GO) vet ./...
	GOOS=windows GOARCH=arm64 $(GO) vet ./...

lint:
	golangci-lint run ./...
	GOOS=windows golangci-lint run ./...

test:
	$(GO) test ./...

windows build-all:
	@mkdir -p $(DIST)
	@for arch in amd64 arm64; do \
	  CGO_ENABLED=0 GOOS=windows GOARCH=$$arch $(GO) build -trimpath -buildvcs=false -ldflags "$(LDFLAGS)" -o $(DIST)/$(TOOL)-windows-$$arch.exe ./cmd/$(TOOL) || exit 1; \
	done
	CGO_ENABLED=0 $(GO) build -trimpath -buildvcs=false -ldflags "$(LDFLAGS)" -o $(DIST)/$(TOOL)-linux ./cmd/$(TOOL)

clean:
	rm -rf $(DIST)
