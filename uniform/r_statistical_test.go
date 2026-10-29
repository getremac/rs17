// Copyright (c) 2026 Remac Technologies Inc.
//
// This source code is licensed under the MIT License found in the
// LICENSE file in the root directory of this source tree.
//
// SPDX-License-Identifier: MIT

package uniform

import (
	"testing"
	"testing/cryptotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	statisticalPseudorandomModeName = "pseudorandom"
	statisticalSecureModeName       = "secure"
	chiSquareFailureMessage         = "chi-square = %.3f; subset counts = %v"

	statisticalPopulationSize = 5
	statisticalSampleSize     = 2
	statisticalSubsetCount    = 10
	statisticalTrials         = 100_000
	statisticalExpectedCount  = statisticalTrials / statisticalSubsetCount
	statisticalSecureSeed     = 2
	chiSquareCriticalValue    = 27.877
)

type statisticalSampler interface {
	Add(int) error
	Sample() []int
}

type statisticalSamplerConstructor func() (statisticalSampler, error)

func TestRStatisticalUniformity(t *testing.T) {
	t.Run(statisticalPseudorandomModeName, func(t *testing.T) {
		random := testRandom()
		assertSubsetsAreUniform(t, func() (statisticalSampler, error) {
			return NewR[int](statisticalSampleSize, random)
		})
	})

	t.Run(statisticalSecureModeName, func(t *testing.T) {
		cryptotest.SetGlobalRandom(t, statisticalSecureSeed)
		assertSubsetsAreUniform(t, func() (statisticalSampler, error) {
			return NewSecureR[int](statisticalSampleSize)
		})
	})
}

func assertSubsetsAreUniform(
	t *testing.T,
	newSampler statisticalSamplerConstructor,
) {
	t.Helper()

	counts := make(map[[statisticalSampleSize]int]int, statisticalSubsetCount)
	for range statisticalTrials {
		sampler, err := newSampler()
		require.NoError(t, err)

		for item := range statisticalPopulationSize {
			require.NoError(t, sampler.Add(item))
		}

		sample := sampler.Sample()
		require.Len(t, sample, statisticalSampleSize)
		if sample[0] > sample[1] {
			sample[0], sample[1] = sample[1], sample[0]
		}
		counts[[statisticalSampleSize]int(sample)]++
	}

	require.Len(t, counts, statisticalSubsetCount)

	expected := float64(statisticalExpectedCount)
	chiSquare := 0.0
	for first := range statisticalPopulationSize {
		for second := first + 1; second < statisticalPopulationSize; second++ {
			observed := float64(counts[[statisticalSampleSize]int{first, second}])
			difference := observed - expected
			chiSquare += difference * difference / expected
		}
	}

	assert.LessOrEqual(
		t,
		chiSquare,
		chiSquareCriticalValue,
		chiSquareFailureMessage,
		chiSquare,
		counts,
	)
}
