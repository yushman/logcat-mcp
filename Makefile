.PHONY: build run test clean vet

build:
	cd src-go && go build -o logcat-mcp

run: build
	ADB_PATH=$(ADB_PATH) ./src-go/logcat-mcp

test:
	cd src-go && go test ./...

vet:
	cd src-go && go vet ./...

clean:
	rm -f src-go/logcat-mcp
