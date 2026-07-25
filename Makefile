.PHONY: assembly clean

assembly:
	GOEXPERIMENT=simd go build -o main.binary main.go
	objdump -d main.binary > main.assembly

clean:
	rm main.binary main.assembly
