// Copyright (c) 2026 Remac Technologies Inc.
//
// This source code is licensed under the MIT License found in the
// LICENSE file in the root directory of this source tree.
//
// SPDX-License-Identifier: MIT

package uniform

import "testing"

func BenchmarkXConstruction(b *testing.B) {
	b.Run(benchmarkPseudorandomModeName, func(b *testing.B) {
		random := newBenchmarkRandom()
		var (
			sampler *X[int]
			err     error
		)

		b.ReportAllocs()
		for b.Loop() {
			sampler, err = NewX[int](benchmarkAddSampleSize, random)
			if err != nil {
				b.Fatal(err)
			}
		}
		_ = sampler
	})

	b.Run(benchmarkSecureModeName, func(b *testing.B) {
		var (
			sampler *X[int]
			err     error
		)

		b.ReportAllocs()
		for b.Loop() {
			sampler, err = NewSecureX[int](benchmarkAddSampleSize)
			if err != nil {
				b.Fatal(err)
			}
		}
		_ = sampler
	})
}

func BenchmarkXAdd(b *testing.B) {
	b.Run(benchmarkPseudorandomModeName, func(b *testing.B) {
		benchmarkXAdd(b, func() (*X[int], error) {
			return NewX[int](benchmarkAddSampleSize, newBenchmarkRandom())
		})
	})

	b.Run(benchmarkSecureModeName, func(b *testing.B) {
		benchmarkXAdd(b, func() (*X[int], error) {
			return NewSecureX[int](benchmarkAddSampleSize)
		})
	})
}

func BenchmarkXSample(b *testing.B) {
	b.Run(benchmarkSmallSampleName, func(b *testing.B) {
		benchmarkXSample(b, benchmarkSmallSampleSize)
	})

	b.Run(benchmarkLargeSampleName, func(b *testing.B) {
		benchmarkXSample(b, benchmarkLargeSampleSize)
	})
}

func BenchmarkXStream(b *testing.B) {
	b.Run(benchmarkSparseStreamName, func(b *testing.B) {
		benchmarkXStreamModes(b, benchmarkStreamLength, benchmarkSparseSize)
	})

	b.Run(benchmarkDenseStreamName, func(b *testing.B) {
		benchmarkXStreamModes(b, benchmarkStreamLength, benchmarkDenseSize)
	})
}

func benchmarkXAdd(b *testing.B, newSampler func() (*X[int], error)) {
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

func benchmarkXSample(b *testing.B, size int) {
	b.Helper()

	sampler := newBenchmarkPseudorandomX(b, size)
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

func benchmarkXStreamModes(b *testing.B, streamLength, size int) {
	b.Helper()

	b.Run(benchmarkPseudorandomModeName, func(b *testing.B) {
		random := newBenchmarkRandom()
		benchmarkXStream(b, streamLength, func() (*X[int], error) {
			return NewX[int](size, random)
		})
	})

	b.Run(benchmarkSecureModeName, func(b *testing.B) {
		benchmarkXStream(b, streamLength, func() (*X[int], error) {
			return NewSecureX[int](size)
		})
	})
}

func benchmarkXStream(
	b *testing.B,
	streamLength int,
	newSampler func() (*X[int], error),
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

func newBenchmarkPseudorandomX(b *testing.B, size int) *X[int] {
	b.Helper()

	sampler, err := NewX[int](size, newBenchmarkRandom())
	if err != nil {
		b.Fatal(err)
	}
	return sampler
}
