// Copyright (c) 2026 Remac Technologies Inc.
//
// This source code is licensed under the MIT License found in the
// LICENSE file in the root directory of this source tree.
//
// SPDX-License-Identifier: MIT

package uniform

import (
	"errors"
	"math"
	"math/rand/v2"
	"testing"
	"testing/cryptotest"

	"github.com/getremac/rs17/internal/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	randomFailureErrorMessage = "test random failure"
	testDuplicateValue        = "same"
	testNegativeSizeName      = "negative size"
	testSampleSizeOneName     = "sample size one"
	testNilRandomName         = "nil random generator"
	testInvalidEngineName     = "invalid engine"
	testExpressionName        = "expression"
	testFormulaName           = "formula"
)

var (
	errRandomFailure = errors.New(randomFailureErrorMessage)
)

type failingRandom struct{}

func (failingRandom) uint64N(uint64) (uint64, error) {
	return 0, errRandomFailure
}

func testRandom() *rand.Rand {
	return rand.New(rand.NewPCG(1, 2))
}

func TestNewRRejectsInvalidConfiguration(t *testing.T) {
	t.Run(testNegativeSizeName, func(t *testing.T) {
		r, err := NewR[int](-1, testRandom())

		require.Error(t, err)
		assert.Nil(t, r)
	})

	t.Run(testNilRandomName, func(t *testing.T) {
		r, err := NewR[int](1, nil)

		require.Error(t, err)
		assert.Nil(t, r)
	})
}

func TestNewSecureRRejectsNegativeSize(t *testing.T) {
	r, err := NewSecureR[int](-1)

	require.Error(t, err)
	assert.Nil(t, r)
}

func TestSecureRMaintainsReservoirBounds(t *testing.T) {
	cryptotest.SetGlobalRandom(t, 1)

	r, err := NewSecureR[int](5)
	require.NoError(t, err)

	for item := range 1_000 {
		require.NoError(t, r.Add(item))
		assert.LessOrEqual(t, r.Len(), 5)
	}

	assert.Len(t, r.Sample(), 5)
	assert.Equal(t, uint64(1_000), r.Seen())
}

func TestRWithZeroSizeRemainsEmpty(t *testing.T) {
	r, err := NewR[int](0, testRandom())
	require.NoError(t, err)

	for item := range 10 {
		require.NoError(t, r.Add(item))
	}

	assert.Zero(t, r.Len())
	assert.Empty(t, r.Sample())
	assert.Equal(t, uint64(10), r.Seen())
}

func TestRReturnsAllItemsWhenStreamIsShorterThanSize(t *testing.T) {
	r, err := NewR[int](5, testRandom())
	require.NoError(t, err)

	for _, item := range []int{10, 20, 30} {
		require.NoError(t, r.Add(item))
	}

	assert.Equal(t, []int{10, 20, 30}, r.Sample())
	assert.Equal(t, 3, r.Len())
	assert.Equal(t, uint64(3), r.Seen())
}

func TestRNeverExceedsConfiguredSize(t *testing.T) {
	r, err := NewR[int](5, testRandom())
	require.NoError(t, err)

	for item := range 1_000 {
		require.NoError(t, r.Add(item))
		assert.LessOrEqual(t, r.Len(), 5)
	}

	assert.Len(t, r.Sample(), 5)
	assert.Equal(t, uint64(1_000), r.Seen())
}

func TestRSamplesOccurrencesRatherThanDistinctValues(t *testing.T) {
	r, err := NewR[string](3, testRandom())
	require.NoError(t, err)

	for _, item := range []string{testDuplicateValue, testDuplicateValue, testDuplicateValue} {
		require.NoError(t, r.Add(item))
	}

	assert.Equal(t, []string{testDuplicateValue, testDuplicateValue, testDuplicateValue}, r.Sample())
}

func TestSampleReturnsDefensiveCopy(t *testing.T) {
	r, err := NewR[int](2, testRandom())
	require.NoError(t, err)
	require.NoError(t, r.Add(1))
	require.NoError(t, r.Add(2))

	sample := r.Sample()
	sample[0] = 99

	assert.Equal(t, []int{1, 2}, r.Sample())
}

func TestRRejectsCounterOverflow(t *testing.T) {
	r, err := NewR[int](1, testRandom())
	require.NoError(t, err)
	r.seen = math.MaxUint64

	err = r.Add(1)

	require.ErrorIs(t, err, helpers.ErrStreamTooLong)
	assert.Equal(t, uint64(math.MaxUint64), r.Seen())
}

func TestRLeavesStateUnchangedWhenRandomGenerationFails(t *testing.T) {
	r := &R[int]{
		random: failingRandom{},
		items:  []int{10},
		size:   1,
		seen:   1,
	}

	err := r.Add(20)

	require.ErrorIs(t, err, errRandomFailure)
	assert.Equal(t, []int{10}, r.Sample())
	assert.Equal(t, uint64(1), r.Seen())
}

func TestZeroValueRIsUsable(t *testing.T) {
	var r R[int]

	require.NoError(t, r.Add(1))

	assert.Zero(t, r.Len())
	assert.Empty(t, r.Sample())
	assert.Equal(t, uint64(1), r.Seen())
}
