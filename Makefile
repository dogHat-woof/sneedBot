# get git latest tag 
VERSION := $(shell git describe --tags --always 2>/dev/null || echo "dev")

# default
build:
	go build -ldflags="-X main.Version=$(VERSION)" -o bin/nfSNEED .

test:
	go test -v ./...

test-race:
	go test -v -race ./...

build-all:
	# Linux
	GOOS=linux GOARCH=amd64 go build -ldflags="-X main.Version=$(VERSION)" -o bin/nfSNEED-linux .
	# Windows
	GOOS=windows GOARCH=amd64 go build -ldflags="-X main.Version=$(VERSION)" -o bin/nfSNEED-windows.exe .
	# macOS
	GOOS=darwin GOARCH=amd64 go build -ldflags="-X main.Version=$(VERSION)" -o bin/nfSNEED-darwin .

# clean
clean:
	rm -rf bin/ nfSNEED
	rm -rf logs/
