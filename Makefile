.PHONY: build run clean-run test test-race build-all clean

# get git latest tag 
VERSION := $(shell git describe --tags --always 2>/dev/null || echo "dev")

# default
build:
	go build -ldflags="-X main.Version=$(VERSION)" -o bin/sneedBot .

# build and run
run: build
	./bin/sneedBot $(ARGS)

# clean build artifacts and run
clean-run: clean run

test:
	go test -v ./...

test-race:
	go test -v -race ./...

build-all:
	# Linux
	GOOS=linux GOARCH=amd64 go build -ldflags="-X main.Version=$(VERSION)" -o bin/sneedBot-linux .
	# Windows
	GOOS=windows GOARCH=amd64 go build -ldflags="-X main.Version=$(VERSION)" -o bin/sneedBot-windows.exe .
	# macOS
	GOOS=darwin GOARCH=amd64 go build -ldflags="-X main.Version=$(VERSION)" -o bin/sneedBot-darwin .

# clean
clean:
	rm -rf bin/ sneedBot nfSNEED
	rm -rf logs/
