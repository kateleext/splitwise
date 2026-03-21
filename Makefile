VERSION ?= 0.1.0
BINARY  := splitwise

.PHONY: build build-all install clean

build:
	go build -ldflags "-s -w" -o $(BINARY) .

build-all:
	GOOS=darwin  GOARCH=arm64 go build -ldflags "-s -w" -o dist/$(BINARY)_darwin_arm64 .
	GOOS=darwin  GOARCH=amd64 go build -ldflags "-s -w" -o dist/$(BINARY)_darwin_amd64 .
	GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o dist/$(BINARY)_windows_amd64.exe .
	GOOS=linux   GOARCH=amd64 go build -ldflags "-s -w" -o dist/$(BINARY)_linux_amd64 .

install: build
	sudo cp $(BINARY) /usr/local/bin/$(BINARY)

clean:
	rm -f $(BINARY)
	rm -rf dist/
