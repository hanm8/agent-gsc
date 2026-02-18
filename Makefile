CLIENT_ID     ?= $(GSC_CLIENT_ID)
CLIENT_SECRET ?= $(GSC_CLIENT_SECRET)

LDFLAGS = -X 'github.com/hanm8/agent-gsc/internal/auth.EmbeddedClientID=$(CLIENT_ID)' \
          -X 'github.com/hanm8/agent-gsc/internal/auth.EmbeddedClientSecret=$(CLIENT_SECRET)'

build:
	go build -ldflags "$(LDFLAGS)" -o agent-gsc .

release:
	GOOS=darwin  GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o dist/agent-gsc-darwin-arm64 .
	GOOS=darwin  GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/agent-gsc-darwin-amd64 .
	GOOS=linux   GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/agent-gsc-linux-amd64 .
	GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o dist/agent-gsc-windows-amd64.exe .

test:
	go test ./...

.PHONY: build release test
