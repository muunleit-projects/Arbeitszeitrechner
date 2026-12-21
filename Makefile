VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: test lint run windows

test:
	go vet ./...
	go test ./...

lint:
	go run honnef.co/go/tools/cmd/staticcheck@latest ./...

run:
	go run ./cmd

# Windows-Programme (ohne Icon; das wird nur im GitHub-Build eingebettet)
windows:
	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o bin/arbeitszeitrechner-windows-amd64.exe ./cmd
	GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o bin/arbeitszeitrechner-windows-arm64.exe ./cmd
