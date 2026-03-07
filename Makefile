BINARY := metaset
PKG := ./cmd/metaset

build_all: build_macos build_linux

build:
	go build -o bin/metaset ./cmd/metaset

build_macos:
	mkdir -p bin
	GOOS=darwin GOARCH=arm64 go build -o bin/metaset-darwin-arm64 ./cmd/metaset
	GOOS=darwin GOARCH=amd64 go build -o bin/metaset-darwin-amd64 ./cmd/metaset

build_linux:
	mkdir -p bin
	GOOS=linux GOARCH=amd64  go build -o bin/metaset-linux-amd64  ./cmd/metaset
	GOOS=linux GOARCH=arm64  go build -o bin/metaset-linux-arm64  ./cmd/metaset

clean:
	rm -rf bin/
