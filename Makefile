.PHONY: build serve

build:
	@echo "Building WebAssembly module..."
	@GOOS=js GOARCH=wasm go build -o web/main.wasm .
	@echo "Build complete."

serve:
	@echo "Starting development server..."
	@go run server/server.go

all: build serve
