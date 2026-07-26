.PHONY: run assembly clean fuzz

run:
	@GOEXPERIMENT=simd go run main.go

assembly:
	@GOEXPERIMENT=simd go build -o main.binary main.go
	@objdump -d main.binary > main.assembly

clean:
	@rm -rf main.binary main.assembly
	@go clean -fuzzcache -testcache
	
fuzz:
	@GOEXPERIMENT=simd go test -fuzz=.