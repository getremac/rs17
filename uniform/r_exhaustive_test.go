// Copyright (c) 2026 Remac Technologies Inc.
//
// This source code is licensed under the MIT License found in the
// LICENSE file in the root directory of this source tree.
//
// SPDX-License-Identifier: MIT

package uniform

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	exhaustiveSequenceErrorMessage = "test random sequence is exhausted"
	exhaustiveRangeErrorMessage    = "test random value is outside its bound"

	exhaustivePopulationSize = 5
	exhaustiveSampleSize     = 2
	exhaustiveDrawCount      = 3
	exhaustiveSequenceCount  = 60
	exhaustiveSubsetCount    = 10
	exhaustiveExpectedCount  = 6
)

var (
	errExhaustiveSequence = errors.New(exhaustiveSequenceErrorMessage)
	errExhaustiveRange    = errors.New(exhaustiveRangeErrorMessage)
)

type sequenceRandom struct {
	values [exhaustiveDrawCount]uint64
	index  int
}

func (s *sequenceRandom) uint64N(n uint64) (uint64, error) {
	if s.index >= len(s.values) {
		return 0, errExhaustiveSequence
	}

	value := s.values[s.index]
	if value >= n {
		return 0, errExhaustiveRange
	}
	s.index++
	return value, nil
}

func TestRExhaustiveUniformity(t *testing.T) {
	counts := make(map[[exhaustiveSampleSize]int]int, exhaustiveSubsetCount)
	sequences := 0

	for thirdDraw := uint64(0); thirdDraw < 3; thirdDraw++ {
		for fourthDraw := uint64(0); fourthDraw < 4; fourthDraw++ {
			for fifthDraw := uint64(0); fifthDraw < 5; fifthDraw++ {
				random := &sequenceRandom{
					values: [exhaustiveDrawCount]uint64{
						thirdDraw,
						fourthDraw,
						fifthDraw,
					},
				}
				sampler := &R[int]{
					random: random,
					items:  make([]int, 0, exhaustiveSampleSize),
					size:   exhaustiveSampleSize,
				}

				for item := range exhaustivePopulationSize {
					require.NoError(t, sampler.Add(item))
				}
				require.Equal(t, exhaustiveDrawCount, random.index)

				sample := sampler.Sample()
				require.Len(t, sample, exhaustiveSampleSize)
				if sample[0] > sample[1] {
					sample[0], sample[1] = sample[1], sample[0]
				}
				counts[[exhaustiveSampleSize]int(sample)]++
				sequences++
			}
		}
	}

	require.Equal(t, exhaustiveSequenceCount, sequences)
	require.Len(t, counts, exhaustiveSubsetCount)

	for first := range exhaustivePopulationSize {
		for second := first + 1; second < exhaustivePopulationSize; second++ {
			assert.Equal(
				t,
				exhaustiveExpectedCount,
				counts[[exhaustiveSampleSize]int{first, second}],
			)
		}
	}
}
