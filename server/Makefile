HALF := $(shell expr $$(nproc) / 2)
VERSION := $(shell cat ../VERSION)
LDFLAGS := -X main.version=$(VERSION)

ARCH ?= arm64

export GOMAXPROCS := $(HALF)
export GOMEMLIMIT := $(shell awk '/MemTotal/ {printf "%d", $$2 / 2048}' /proc/meminfo)MiB

.PHONY: install build release fmt vet test live-binary

install:
	go mod tidy

build:
	go build -p $(HALF) -ldflags "$(LDFLAGS)" -o quindim_binary ./cmd/quindim

release:
	CGO_ENABLED=0 GOOS=linux GOARCH=$(ARCH) go build -p $(HALF) -trimpath -ldflags "$(LDFLAGS)" -o quindim_linux_$(ARCH) ./cmd/quindim

fmt:
	go fmt ./...

vet:
	go vet -p $(HALF) -tags live ./...

test:
	go test -p $(HALF) ./...

live-binary:
	CGO_ENABLED=0 GOOS=linux GOARCH=$(ARCH) go test -p $(HALF) -c -tags live -o agent_live_$(ARCH) ./internal/agent/
