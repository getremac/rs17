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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	fuzzEmptySize  = 0
	fuzzSampleSize = 3
	fuzzSeedOne    = 1
	fuzzSeedTwo    = 2
	fuzzByteValues = 256
)

func FuzzRStateInvariants(f *testing.F) {
	f.Add(uint8(fuzzEmptySize), []byte{}, uint64(fuzzSeedOne), uint64(fuzzSeedTwo))
	f.Add(
		uint8(fuzzSampleSize),
		[]byte{1, 2, 3, 4, 5},
		uint64(fuzzSeedOne),
		uint64(fuzzSeedTwo),
	)

	f.Fuzz(func(t *testing.T, size uint8, stream []byte, seedOne, seedTwo uint64) {
		random := rand.New(rand.NewPCG(seedOne, seedTwo))
		sampler, err := NewR[byte](int(size), random)
		require.NoError(t, err)

		inputCounts := [fuzzByteValues]int{}
		for _, item := range stream {
			inputCounts[item]++
			require.NoError(t, sampler.Add(item))
		}

		expectedLength := min(int(size), len(stream))
		assert.Equal(t, expectedLength, sampler.Len())
		assert.Equal(t, uint64(len(stream)), sampler.Seen())

		sampleCounts := [fuzzByteValues]int{}
		for _, item := range sampler.Sample() {
			sampleCounts[item]++
			assert.LessOrEqual(t, sampleCounts[item], inputCounts[item])
		}
	})
}
