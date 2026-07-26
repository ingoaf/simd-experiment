package main

import (
	"fmt"
	"math/bits"
	"simd/archsimd"
	"slices"
	"unsafe"
)

func main() {
	ints := []int64{1, 2, 3, 4, 5, 6, 7, 8}
	var targetInt int64 = 6

	if targetIntExistsSimd(ints, targetInt) {
		fmt.Printf("found targetInt %d in %v\n", targetInt, ints)
	} else {
		fmt.Printf("cannot find targetInt %d in %v\n", targetInt, ints)
	}
}

// targetIntExistsSimd checks if the target integer exists in
// the given integer array using SIMD techniques
func targetIntExistsSimd(ints []int64, targetInt int64) bool {
	var targetIntVector archsimd.Int64x8
	targetIntVector = archsimd.BroadcastInt64x8(targetInt)

	end := 0

	// loop in 8-int64 steps with simd if possible
	for ; end+8 <= len(ints); end += 8 {
		// we move through the array with unsafe
		// to avoid slice to array conversion
		vector := archsimd.LoadInt64x8(
			(*[8]int64)(unsafe.Pointer(&ints[end])),
		)

		if vector.Equal(targetIntVector).ToBits() > 0 {
			return true
		}
	}

	// loop in regular int64 steps for the rest
	for ; end < len(ints); end++ {
		if ints[end] == targetInt {
			return true
		}
	}

	return false
}

func targetIntExists(ints []int64, targetInt int64) bool {
	return slices.Contains(ints, targetInt)
}

// targetIntIndexSimd returns the index of the first occurrence of targetInt in ints, or -1 if not present.
func targetIntIndexSimd(ints []int64, targetInt int64) int {
	var targetIntVector archsimd.Int64x8
	targetIntVector = archsimd.BroadcastInt64x8(targetInt)

	end := 0

	// loop in 8-int64 steps with simd if possible
	for ; end+8 <= len(ints); end += 8 {
		// we move through the array with unsafe
		// to avoid slice to array conversion
		vector := archsimd.LoadInt64x8(
			(*[8]int64)(unsafe.Pointer(&ints[end])),
		)
		bitmaskBits := vector.Equal(targetIntVector).ToBits()

		// get the index of the element
		if bitmaskBits > 0 {
			return end + bits.TrailingZeros8(bitmaskBits)
		}
	}

	// loop in regular int64 steps for the rest
	for ; end < len(ints); end++ {
		if ints[end] == targetInt {
			return end
		}
	}

	return -1
}

func targetIntIndex(ints []int64, targetInt int64) int {
	return slices.Index(ints, targetInt)
}
