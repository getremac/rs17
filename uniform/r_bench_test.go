// Copyright (c) 2026 Remac Technologies Inc.
//
// This source code is licensed under the MIT License found in the
// LICENSE file in the root directory of this source tree.
//
// SPDX-License-Identifier: MIT

package uniform

import (
	"math/rand/v2"
	"testing"
)

const (
	benchmarkPseudorandomModeName = "mode=pseudorandom"
	benchmarkSecureModeName       = "mode=secure"
	benchmarkSmallSampleName      = "size=64"
	benchmarkLargeSampleName      = "size=4096"
	benchmarkSparseStreamName     = "n=10000/k=10"
	benchmarkDenseStreamName      = "n=10000/k=5000"
	benchmarkItemsPerOpMetric     = "items/op"

	benchmarkRandomSeedOne   = 1
	benchmarkRandomSeedTwo   = 2
	benchmarkAddSampleSize   = 64
	benchmarkSmallSampleSize = 64
	benchmarkLargeSampleSize = 4_096
	benchmarkStreamLength    = 10_000
	benchmarkSparseSize      = 10
	benchmarkDenseSize       = 5_000
)

func BenchmarkRConstruction(b *testing.B) {
	b.Run(benchmarkPseudorandomModeName, func(b *testing.B) {
		random := newBenchmarkRandom()
		var (
			sampler *R[int]
			err     error
		)

		b.ReportAllocs()
		for b.Loop() {
			sampler, err = NewR[int](benchmarkAddSampleSize, random)
			if err != nil {
				b.Fatal(err)
			}
		}
		_ = sampler
	})

	b.Run(benchmarkSecureModeName, func(b *testing.B) {
		var (
			sampler *R[int]
			err     error
		)

		b.ReportAllocs()
		for b.Loop() {
			sampler, err = NewSecureR[int](benchmarkAddSampleSize)
			if err != nil {
				b.Fatal(err)
			}
		}
		_ = sampler
	})
}

func BenchmarkRAdd(b *testing.B) {
	b.Run(benchmarkPseudorandomModeName, func(b *testing.B) {
		benchmarkRAdd(b, func() (*R[int], error) {
			return NewR[int](benchmarkAddSampleSize, newBenchmarkRandom())
		})
	})

	b.Run(benchmarkSecureModeName, func(b *testing.B) {
		benchmarkRAdd(b, func() (*R[int], error) {
			return NewSecureR[int](benchmarkAddSampleSize)
		})
	})
}

func BenchmarkRSample(b *testing.B) {
	b.Run(benchmarkSmallSampleName, func(b *testing.B) {
		benchmarkRSample(b, benchmarkSmallSampleSize)
	})

	b.Run(benchmarkLargeSampleName, func(b *testing.B) {
		benchmarkRSample(b, benchmarkLargeSampleSize)
	})
}

func BenchmarkRStream(b *testing.B) {
	b.Run(benchmarkSparseStreamName, func(b *testing.B) {
		benchmarkRStreamModes(b, benchmarkStreamLength, benchmarkSparseSize)
	})

	b.Run(benchmarkDenseStreamName, func(b *testing.B) {
		benchmarkRStreamModes(b, benchmarkStreamLength, benchmarkDenseSize)
	})
}

func benchmarkRAdd(b *testing.B, newSampler func() (*R[int], error)) {
	b.Helper()

	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		sampler, err := newSampler()
		if err != nil {
			b.Fatal(err)
		}
		sampler.items = sampler.items[:benchmarkAddSampleSize]
		sampler.seen = benchmarkAddSampleSize
		b.StartTimer()

		if err := sampler.Add(benchmarkAddSampleSize); err != nil {
			b.Fatal(err)
		}
	}
}

func benchmarkRSample(b *testing.B, size int) {
	b.Helper()

	sampler := newBenchmarkPseudorandomR(b, size)
	for item := range size {
		if err := sampler.Add(item); err != nil {
			b.Fatal(err)
		}
	}

	var sample []int
	b.ReportAllocs()
	for b.Loop() {
		sample = sampler.Sample()
	}
	_ = sample
}

func benchmarkRStreamModes(b *testing.B, streamLength, size int) {
	b.Helper()

	b.Run(benchmarkPseudorandomModeName, func(b *testing.B) {
		random := newBenchmarkRandom()
		benchmarkRStream(b, streamLength, func() (*R[int], error) {
			return NewR[int](size, random)
		})
	})

	b.Run(benchmarkSecureModeName, func(b *testing.B) {
		benchmarkRStream(b, streamLength, func() (*R[int], error) {
			return NewSecureR[int](size)
		})
	})
}

func benchmarkRStream(
	b *testing.B,
	streamLength int,
	newSampler func() (*R[int], error),
) {
	b.Helper()

	b.ReportAllocs()
	b.ReportMetric(float64(streamLength), benchmarkItemsPerOpMetric)
	for b.Loop() {
		sampler, err := newSampler()
		if err != nil {
			b.Fatal(err)
		}
		for item := range streamLength {
			if err := sampler.Add(item); err != nil {
				b.Fatal(err)
			}
		}
	}
}

func newBenchmarkPseudorandomR(b *testing.B, size int) *R[int] {
	b.Helper()

	sampler, err := NewR[int](size, newBenchmarkRandom())
	if err != nil {
		b.Fatal(err)
	}
	return sampler
}

func newBenchmarkRandom() *rand.Rand {
	return rand.New(rand.NewPCG(benchmarkRandomSeedOne, benchmarkRandomSeedTwo))
}
