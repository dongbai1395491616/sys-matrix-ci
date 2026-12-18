BINARY := kmod-verify
VERSION ?= 0.1.0
LDFLAGS := -s -w -X github.com/dongbai1395491616/kmod-matrix-ci/internal/version.Version=$(VERSION)

.PHONY: build test vet fmt dogfood install clean

build:
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/kmod-verify

test:
	go test -race -v ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

dogfood:
	asg scan . --roast --lang en --fail-on low --max-slop-score 0

install: build
	mkdir -p $(HOME)/.local/bin
	cp bin/$(BINARY) $(HOME)/.local/bin/$(BINARY)

clean:
	rm -rf bin dist coverage.txt
