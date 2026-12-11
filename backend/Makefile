# Backend tasks. Run from backend/.  (Windows: use Git Bash, or run the commands directly.)
BINARY  := bin/location-telemetry-api
PKG     := ./cmd/api
LDFLAGS := -s -w

.PHONY: run build build-linux test test-race vet fmt tidy docker-test clean

run:            ## run locally (reads env vars; see ../.env.example)
	go run $(PKG)

build:          ## build for the current OS
	go build -trimpath -ldflags="$(LDFLAGS)" -o $(BINARY) $(PKG)

build-linux:    ## static Linux amd64 binary for Ubuntu servers (no libc needed)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="$(LDFLAGS)" -o $(BINARY)-linux-amd64 $(PKG)

test:
	go test ./...

test-race:      ## race detector needs CGO (gcc)
	go test -race -count=1 ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

tidy:
	go mod tidy

docker-test:    ## run vet + race tests without a local Go install
	docker run --rm -v "$(CURDIR):/src" -w /src golang:1.27 sh -c "go vet ./... && go test -race -count=1 ./..."

clean:
	rm -rf bin
