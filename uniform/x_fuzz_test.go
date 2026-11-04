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
	xFuzzEmptySize     = 0
	xFuzzSampleSize    = 3
	xFuzzSeedOne       = 1
	xFuzzSeedTwo       = 2
	xFuzzByteValues    = 256
	xFuzzMaxStreamSize = 256
)

func FuzzXStateInvariants(f *testing.F) {
	f.Add(uint8(xFuzzEmptySize), []byte{}, uint64(xFuzzSeedOne), uint64(xFuzzSeedTwo))
	f.Add(
		uint8(xFuzzSampleSize),
		[]byte{1, 2, 3, 4, 5},
		uint64(xFuzzSeedOne),
		uint64(xFuzzSeedTwo),
	)

	f.Fuzz(func(t *testing.T, size uint8, stream []byte, seedOne, seedTwo uint64) {
		if len(stream) > xFuzzMaxStreamSize {
			stream = stream[:xFuzzMaxStreamSize]
		}
		random := rand.New(rand.NewPCG(seedOne, seedTwo))
		sampler, err := NewX[byte](int(size), random)
		if size == 1 {
			require.ErrorIs(t, err, ErrXSampleSizeOne)
			assert.Nil(t, sampler)
			return
		}
		require.NoError(t, err)

		inputCounts := [xFuzzByteValues]int{}
		for _, item := range stream {
			inputCounts[item]++
			require.NoError(t, sampler.Add(item))
		}

		expectedLength := min(int(size), len(stream))
		assert.Equal(t, expectedLength, sampler.Len())
		assert.Equal(t, uint64(len(stream)), sampler.Seen())

		sampleCounts := [xFuzzByteValues]int{}
		for _, item := range sampler.Sample() {
			sampleCounts[item]++
			assert.LessOrEqual(t, sampleCounts[item], inputCounts[item])
		}
	})
}
