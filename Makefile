.PHONY: build test clean install build-all lint run version help

VERSION := $(shell cat VERSION)
LDFLAGS := "-X main.version=$(VERSION)"

# Build the binary
build:
	go build -ldflags $(LDFLAGS) -o splunk .

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -f splunk

# Install to /usr/local/bin
install: build
	sudo cp splunk /usr/local/bin/splunk
	sudo chmod +x /usr/local/bin/splunk

# Build for all platforms
build-all:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags $(LDFLAGS) -o dist/splunk_$(VERSION)_darwin_amd64 .
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -ldflags $(LDFLAGS) -o dist/splunk_$(VERSION)_darwin_arm64 .
	CGO_ENABLED=0 GOOS=linux GOARCH=386 go build -ldflags $(LDFLAGS) -o dist/splunk_$(VERSION)_linux_386 .
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags $(LDFLAGS) -o dist/splunk_$(VERSION)_linux_amd64 .
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags $(LDFLAGS) -o dist/splunk_$(VERSION)_linux_arm64 .
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags $(LDFLAGS) -o dist/splunk_$(VERSION)_windows_amd64.exe .

# Run linter
lint:
	go vet ./...
	go fmt ./...

# Run the binary
run: build
	./splunk

# Print current version
version:
	@cat VERSION

# Show help
help:
	@echo "Available targets:"
	@echo "  build      - Build the splunk binary"
	@echo "  test       - Run tests"
	@echo "  clean      - Remove build artifacts"
	@echo "  install    - Install to /usr/local/bin"
	@echo "  build-all  - Build for all platforms"
	@echo "  lint       - Run go vet and go fmt"
	@echo "  run        - Build and run the binary"
	@echo "  version    - Print the current version"
	@echo "  help       - Show this help message"
