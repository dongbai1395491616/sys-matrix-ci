BINARY := sys-verify
VERSION ?= 0.2.0
LDFLAGS := -s -w -X github.com/dongbai1395491616/sys-matrix-ci/internal/version.Version=$(VERSION)

.PHONY: build test vet fmt lint clean

build:
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/sys-verify

test:
	go test -race -v ./...

vet:
	go vet ./...

fmt:
	gofmt -w cmd internal

lint:
	test -z "$(shell gofmt -l cmd internal)"
	bash -n scripts/fix-eol-repos.sh scripts/inside-container-build.sh scripts/run-matrix-target.sh
	go vet ./...
	go test -race ./...

clean:
	rm -rf bin dist
