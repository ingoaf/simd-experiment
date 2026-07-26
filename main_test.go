package main

import (
	"fmt"
	"math/rand"
	"testing"
)

func Test_targetIntExists(t *testing.T) {
	tests := []struct {
		name      string
		ints      []int64
		targetInt int64
		want      bool
	}{
		{
			name:      "array empty",
			ints:      []int64{},
			targetInt: 1,
			want:      false,
		},
		{
			name:      "array too small for SIMD",
			ints:      []int64{1, 2, 3},
			targetInt: 1,
			want:      true,
		},
		{
			name:      "array size not divisible by 8, target in regular",
			ints:      []int64{1, 2, 3, 4, 5, 6, 7, 8, 9},
			targetInt: 8,
			want:      true,
		},
		{
			name:      "array size not divisible by 8 , target in SIMD",
			ints:      []int64{1, 2, 3, 4, 5, 6, 7, 8, 9},
			targetInt: 5,
			want:      true,
		},
		{
			name:      "target size divisible by 8 twice",
			ints:      []int64{1, 2, 3, 1, 1, 1, 1, 1, 1, 2, 3, 1, 1, 1, 9, 1},
			targetInt: 9,
			want:      true,
		},
		{
			name:      "target size divisible by 8 twice, target int not in array",
			ints:      []int64{1, 2, 3, 1, 1, 1, 1, 1, 1, 2, 3, 1, 1, 1, 9, 1},
			targetInt: 88,
			want:      false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := targetIntExistsSimd(tt.ints, tt.targetInt)
			if got != tt.want {
				t.Errorf("targetIntExists() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_targetIntIndexSimd(t *testing.T) {
	tests := []struct {
		name      string
		ints      []int64
		targetInt int64
		want      int
	}{
		{
			name:      "array empty",
			ints:      []int64{},
			targetInt: 1,
			want:      -1,
		},
		{
			name:      "array too small for SIMD",
			ints:      []int64{1, 2, 3},
			targetInt: 1,
			want:      0,
		},
		{
			name:      "array size not divisible by 8, target in regular",
			ints:      []int64{1, 2, 3, 4, 5, 6, 7, 8, 9},
			targetInt: 8,
			want:      7,
		},
		{
			name:      "array size not divisible by 8 , target in SIMD",
			ints:      []int64{1, 2, 3, 4, 5, 6, 7, 8, 9},
			targetInt: 5,
			want:      4,
		},
		{
			name:      "target size divisible by 8 twice",
			ints:      []int64{1, 2, 3, 1, 1, 1, 1, 1, 1, 2, 3, 1, 1, 1, 9, 1},
			targetInt: 9,
			want:      14,
		},
		{
			name:      "target size divisible by 8 twice, target int not in array",
			ints:      []int64{1, 2, 3, 1, 1, 1, 1, 1, 1, 2, 3, 1, 1, 1, 9, 1},
			targetInt: 88,
			want:      -1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := targetIntIndexSimd(tt.ints, tt.targetInt)
			if got != tt.want {
				t.Errorf("targetIntIndexSimd() = %v, want %v", got, tt.want)
			}
		})
	}
}

func FuzzTargetIntIndexSimd(f *testing.F) {
	f.Add(0, int64(0))
	f.Add(1, int64(1))
	f.Add(7, int64(7))
	f.Add(8, int64(8))
	f.Add(9, int64(9))
	f.Add(15, int64(15))
	f.Add(16, int64(16))
	f.Add(17, int64(17))

	f.Fuzz(func(t *testing.T, arraySize int, seed int64) {
		if arraySize < 0 {
			return
		}
		// set an upper bound, so that the arrays don't become huge
		if arraySize > 60000 {
			arraySize = 60000
		}

		ints := generateRandomInts(arraySize, seed)

		rng := rand.New(rand.NewSource(seed))

		var targetInt int64
		if len(ints) > 0 {
			switch rng.Intn(5) {
			case 0:
				// First element
				targetInt = ints[0]
			case 1:
				// Random existing element
				targetInt = ints[rng.Intn(len(ints))]
			case 2:
				// Last element
				targetInt = ints[len(ints)-1]
			case 3:
				// Duplicate
				targetInt = ints[rng.Intn(len(ints))]
				ints[rng.Intn(len(ints))] = targetInt
			default:
				// Very likely a miss
				targetInt = rng.Int63()
			}
		}
		if len(ints) == 0 {
			targetInt = rng.Int63()
		}

		indexSimd := targetIntIndexSimd(ints, targetInt)
		index := targetIntIndex(ints, targetInt)
		if indexSimd != index {
			t.Fatalf("index mismatch, simd: %d, normal: %d", index, indexSimd)
		}
	})
}

func generateRandomInts(size int, seed int64) []int64 {
	rng := rand.New(rand.NewSource(seed))

	ints := make([]int64, size)
	for i := range ints {
		ints[i] = rng.Int63()
	}

	return ints
}

// benchmarktargetInt prepares slices of random int arrays of different sizes
// and runs target int benchmarks on them
// covered scenarios:
// target int first,
// target int middle,
// target int random,
// target int miss
func benchmarkTargetInt[T int | bool](
	b *testing.B,
	fn func([]int64, int64) T,
) {
	sizes := []int{
		100,
		1000,
		10000,
		100000,
		1000000,
	}

	for _, size := range sizes {
		ints := generateRandomInts(size, 42)

		cases := []struct {
			name   string
			target func([]int64) int64
		}{
			{
				name: "First",
				target: func(data []int64) int64 {
					return data[0]
				},
			},
			{
				name: "Middle",
				target: func(data []int64) int64 {
					return data[len(data)/2]
				},
			},
			{
				name: "RandomHit",
				target: func(data []int64) int64 {
					rng := rand.New(rand.NewSource(42))
					return data[rng.Intn(len(data))]
				},
			},
			{
				name: "Miss",
				target: func([]int64) int64 {
					return -1
				},
			},
		}

		for _, tc := range cases {
			b.Run(
				fmt.Sprintf("Size=%d/%s", size, tc.name),
				func(b *testing.B) {
					target := tc.target(ints)

					var result T

					for i := 0; i < b.N; i++ {
						result = fn(ints, target)
					}

					_ = result
				},
			)
		}
	}
}

func BenchmarkTargetIntExists(b *testing.B) {
	benchmarkTargetInt(
		b,
		targetIntExists,
	)
}

func BenchmarkTargetIntExistsSimd(b *testing.B) {
	benchmarkTargetInt(
		b,
		targetIntExistsSimd,
	)
}

func BenchmarkTargetIntIndex(b *testing.B) {
	benchmarkTargetInt(
		b,
		targetIntIndex,
	)
}

func BenchmarkTargetIntIndexSimd(b *testing.B) {
	benchmarkTargetInt(
		b,
		targetIntIndexSimd,
	)
}
