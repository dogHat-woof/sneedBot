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
	@bash -c 'set -o pipefail; go test -v ./... | awk '\'' \
	  { print } \
	  /^--- PASS:/ { passed++ } \
	  /^--- FAIL:/ { failed++ } \
	  END { \
	    total = passed + failed; \
	    if (failed > 0) { \
	      printf "\n❌ %d/%d successful tests (%d failed)\n", passed, total, failed; \
	      exit 1; \
	    } else if (total > 0) { \
	      printf "\n✅ %d/%d successful tests\n", passed, total; \
	    } \
	  } \
	'\'''

test-race:
	@bash -c 'set -o pipefail; go test -v -race ./... | awk '\'' \
	  { print } \
	  /^--- PASS:/ { passed++ } \
	  /^--- FAIL:/ { failed++ } \
	  END { \
	    total = passed + failed; \
	    if (failed > 0) { \
	      printf "\n❌ %d/%d successful tests (%d failed)\n", passed, total, failed; \
	      exit 1; \
	    } else if (total > 0) { \
	      printf "\n✅ %d/%d successful tests\n", passed, total; \
	    } \
	  } \
	'\'''

build-all:
	# Linux
	GOOS=linux GOARCH=amd64 go build -ldflags="-X main.Version=$(VERSION)" -o bin/sneedBot-linux-amd64 .
	# Windows
	GOOS=windows GOARCH=amd64 go build -ldflags="-X main.Version=$(VERSION)" -o bin/sneedBot-windows-amd64.exe .
	# macOS (Intel & Apple Silicon)
	GOOS=darwin GOARCH=amd64 go build -ldflags="-X main.Version=$(VERSION)" -o bin/sneedBot-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build -ldflags="-X main.Version=$(VERSION)" -o bin/sneedBot-darwin-arm64 .

# clean
clean:
	rm -rf bin/ sneedBot nfSNEED
	rm -rf logs/
