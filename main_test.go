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
			name:      "array too small",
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

func generateRandomInts(size int, seed int64) []int64 {
	rng := rand.New(rand.NewSource(seed))

	ints := make([]int64, size)
	for i := range ints {
		ints[i] = rng.Int63()
	}

	return ints
}

func benchmarkTargetIntExists(
	b *testing.B,
	fn func([]int64, int64) bool,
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

					var result bool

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
	benchmarkTargetIntExists(
		b,
		targetIntExists,
	)
}

func BenchmarkTargetIntExistsSimd(b *testing.B) {
	benchmarkTargetIntExists(
		b,
		targetIntExistsSimd,
	)
}
