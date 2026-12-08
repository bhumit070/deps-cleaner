BINARY_NAME := deps-cleaner
VERSION ?=
LDFLAGS := $(if $(VERSION),-ldflags "-X github.com/bhumit070/deps-cleaner/cmd.version=$(VERSION)")

ARCH := $(or $(GOARCH),$(shell uname -m))
OS := $(or $(GOOS),$(shell uname))

ifneq (,$(filter $(OS),Darwin darwin MacOS macos))
	OS := darwin
else ifneq (,$(filter $(OS),Linux linux))
	OS := linux
else
	OS := windows
endif

ifeq ($(ARCH),x86_64)
	ARCH := amd64
else ifeq ($(ARCH),aarch64)
	ARCH := arm64
else ifeq ($(ARCH),i386)
	ARCH := 386
endif

.PHONY: build build_all clean run

build:
	@echo "Building $(OS) $(ARCH) binary..."
	@GOOS=$(OS) GOARCH=$(ARCH) go build $(LDFLAGS) $(ARGS) -o "bin/$(BINARY_NAME)" main.go

build_all:
	@echo "Building linux amd64 binary..."
	@GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o "bin/$(BINARY_NAME)-linux-amd64" main.go
	@echo "Building linux arm64 binary..."
	@GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o "bin/$(BINARY_NAME)-linux-arm64" main.go
	@echo "Building darwin amd64 binary..."
	@GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o "bin/$(BINARY_NAME)-darwin-amd64" main.go
	@echo "Building darwin arm64 binary..."
	@GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o "bin/$(BINARY_NAME)-darwin-arm64" main.go
	@echo "Building windows amd64 binary..."
	@GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o "bin/$(BINARY_NAME)-windows-amd64.exe" main.go

clean:
	@echo "Cleaning..."
	@go clean
	@rm -rf bin/*

run: build
	@echo "Running..."
	@./bin/$(BINARY_NAME)