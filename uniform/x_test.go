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
	"math/big"
	"testing"
	"testing/cryptotest"

	"github.com/getremac/rs17/internal/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	xTestRandomExhaustedMessage = "algorithm X test random sequence exhausted"
	xTestRandomRangeMessage     = "algorithm X test random value outside its bound"
	xTestRandomFailureMessage   = "algorithm X test random failure"
	xTestFirstIntervalName      = "first interval"
	xTestSecondIntervalName     = "second interval"
	xTestThirdIntervalName      = "third interval"
	xTestFourthIntervalName     = "fourth interval"
	xTestExactLowerBoundaryName = "exact lower boundary"
	xTestExactUpperBoundaryName = "exact upper boundary"
	xTestNonDyadicMessage       = "non-dyadic boundary at %d bits"
	xTestDyadicMessage          = "dyadic boundary at %d bits"
	xTestRandomCallsMessage     = "threshold words=%d replacement draws=%d"
	xTestExactSkipMessage       = "seen=%d size=%d prefix bucket=%d"
	xTestItemA                  = "A"
	xTestItemB                  = "B"
	xTestItemC                  = "C"
	xTestItemD                  = "D"

	xTestHalfWord           = uint64(1) << 63
	xTestQuarterWord        = uint64(1) << 62
	xTestEighthWord         = uint64(1) << 61
	xTestThreeThirtySeconds = uint64(3) << 59
)

var (
	errXTestRandomExhausted = errors.New(xTestRandomExhaustedMessage)
	errXTestRandomRange     = errors.New(xTestRandomRangeMessage)
	errXTestRandomFailure   = errors.New(xTestRandomFailureMessage)
)

type xScriptedRandom struct {
	words     []uint64
	slots     []uint64
	wordIndex int
	slotIndex int
}

func (r *xScriptedRandom) Word() (uint64, error) {
	if r.wordIndex >= len(r.words) {
		return 0, errXTestRandomExhausted
	}
	value := r.words[r.wordIndex]
	r.wordIndex++
	return value, nil
}

func (r *xScriptedRandom) uint64N(n uint64) (uint64, error) {
	if r.slotIndex >= len(r.slots) {
		return 0, errXTestRandomExhausted
	}
	value := r.slots[r.slotIndex]
	if value >= n {
		return 0, errXTestRandomRange
	}
	r.slotIndex++
	return value, nil
}

type xFailingRandom struct {
	failWord bool
}

func (r xFailingRandom) Word() (uint64, error) {
	if r.failWord {
		return 0, errXTestRandomFailure
	}
	return math.MaxUint64, nil
}

func (xFailingRandom) uint64N(uint64) (uint64, error) {
	return 0, errXTestRandomFailure
}

type xCountingRandom struct {
	random       skipRandom
	wordCalls    int
	boundedCalls int
}

func (r *xCountingRandom) Word() (uint64, error) {
	r.wordCalls++
	return r.random.Word()
}

func (r *xCountingRandom) uint64N(n uint64) (uint64, error) {
	r.boundedCalls++
	return r.random.uint64N(n)
}

func TestNewXRejectsInvalidConfiguration(t *testing.T) {
	t.Run(testNegativeSizeName, func(t *testing.T) {
		x, err := NewX[int](-1, testRandom())

		require.Error(t, err)
		assert.Nil(t, x)
	})

	t.Run(testSampleSizeOneName, func(t *testing.T) {
		x, err := NewX[int](1, testRandom())

		require.ErrorIs(t, err, ErrXSampleSizeOne)
		assert.Nil(t, x)
	})

	t.Run(testNilRandomName, func(t *testing.T) {
		x, err := NewX[int](2, nil)

		require.Error(t, err)
		assert.Nil(t, x)
	})
}

func TestNewSecureXRejectsInvalidConfiguration(t *testing.T) {
	t.Run(testNegativeSizeName, func(t *testing.T) {
		x, err := NewSecureX[int](-1)

		require.Error(t, err)
		assert.Nil(t, x)
	})

	t.Run(testSampleSizeOneName, func(t *testing.T) {
		x, err := NewSecureX[int](1)

		require.ErrorIs(t, err, ErrXSampleSizeOne)
		assert.Nil(t, x)
	})
}

func TestXHandlesZeroSize(t *testing.T) {
	x, err := NewX[int](0, testRandom())
	require.NoError(t, err)

	for item := range 10 {
		require.NoError(t, x.Add(item))
	}

	assert.Empty(t, x.Sample())
	assert.Zero(t, x.Len())
	assert.Equal(t, uint64(10), x.Seen())
}

func TestXRetainsEveryItemUntilReservoirIsFull(t *testing.T) {
	x, err := NewX[string](5, testRandom())
	require.NoError(t, err)

	for _, item := range []string{xTestItemA, xTestItemA, xTestItemB} {
		require.NoError(t, x.Add(item))
	}

	assert.Equal(t, []string{xTestItemA, xTestItemA, xTestItemB}, x.Sample())
	assert.Equal(t, 3, x.Len())
	assert.Equal(t, uint64(3), x.Seen())
}

func TestXReturnsEveryItemWhenStreamFillsReservoir(t *testing.T) {
	x, err := NewX[int](3, testRandom())
	require.NoError(t, err)

	for _, item := range []int{10, 20, 30} {
		require.NoError(t, x.Add(item))
	}

	assert.Equal(t, []int{10, 20, 30}, x.Sample())
	assert.Equal(t, 3, x.Len())
	assert.Equal(t, uint64(3), x.Seen())
}

func TestXSampleIsDefensiveCopy(t *testing.T) {
	x, err := NewX[int](2, testRandom())
	require.NoError(t, err)
	require.NoError(t, x.Add(10))
	require.NoError(t, x.Add(20))

	sample := x.Sample()
	sample[0] = 99

	assert.Equal(t, []int{10, 20}, x.Sample())
}

func TestXIsReproducibleWithMatchingRandomSources(t *testing.T) {
	first, err := NewX[int](5, testRandom())
	require.NoError(t, err)
	second, err := NewX[int](5, testRandom())
	require.NoError(t, err)

	for item := range 1_000 {
		require.NoError(t, first.Add(item))
		require.NoError(t, second.Add(item))
	}

	assert.Equal(t, first.Sample(), second.Sample())
	assert.Equal(t, first.Seen(), second.Seen())
}

func TestXUsesGeneratedSkipCount(t *testing.T) {
	random := &xScriptedRandom{
		words: []uint64{xTestQuarterWord},
		slots: []uint64{1},
	}
	x := &X[string]{
		random: random,
		items:  make([]string, 0, 2),
		size:   2,
	}

	require.NoError(t, x.Add(xTestItemA))
	require.NoError(t, x.Add(xTestItemB))
	require.NoError(t, x.Add(xTestItemC))
	assert.Equal(t, []string{xTestItemA, xTestItemB}, x.Sample())
	require.NoError(t, x.Add(xTestItemD))

	assert.Equal(t, []string{xTestItemA, xTestItemD}, x.Sample())
	assert.Equal(t, uint64(4), x.Seen())
	assert.Equal(t, 1, random.wordIndex)
	assert.Equal(t, 1, random.slotIndex)
}

func TestXNextSkipBoundaries(t *testing.T) {
	tests := []struct {
		name string
		seen uint64
		size uint64
		word uint64
		want uint64
	}{
		{name: xTestFirstIntervalName, seen: 2, size: 2, word: xTestHalfWord, want: 0},
		{name: xTestSecondIntervalName, seen: 2, size: 2, word: xTestQuarterWord, want: 1},
		{name: xTestThirdIntervalName, seen: 2, size: 2, word: xTestEighthWord, want: 2},
		{name: xTestFourthIntervalName, seen: 2, size: 2, word: xTestThreeThirtySeconds, want: 3},
		{name: xTestExactLowerBoundaryName, seen: 3, size: 2, word: xTestHalfWord, want: 0},
		{name: xTestExactUpperBoundaryName, seen: 3, size: 2, word: xTestHalfWord - 1, want: 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			x := &X[int]{
				random: &xScriptedRandom{words: []uint64{test.word}},
				size:   test.size,
				seen:   test.seen,
			}

			got, err := x.nextSkip()

			require.NoError(t, err)
			assert.Equal(t, test.want, got)
		})
	}
}

func TestLazyUniformUnresolvedPrefixCount(t *testing.T) {
	for precision := uint(1); precision <= 16; precision++ {
		assert.Equal(
			t,
			1,
			countUnresolvedPrefixes(1, 3, precision),
			xTestNonDyadicMessage,
			precision,
		)
		assert.Zero(
			t,
			countUnresolvedPrefixes(1, 2, precision),
			xTestDyadicMessage,
			precision,
		)
	}
}

func countUnresolvedPrefixes(numerator, denominator uint64, precision uint) int {
	scale := uint64(1) << precision
	scaledNumerator := numerator * scale
	unresolved := 0
	for prefix := uint64(0); prefix < scale; prefix++ {
		lowerNumerator := prefix * denominator
		upperNumerator := (prefix + 1) * denominator
		if scaledNumerator > lowerNumerator && scaledNumerator < upperNumerator {
			unresolved++
		}
	}
	return unresolved
}

func TestXTracksRandomConsumption(t *testing.T) {
	x, err := NewX[int](10, testRandom())
	require.NoError(t, err)
	random := &xCountingRandom{random: x.random}
	x.random = random

	for item := range 10_000 {
		require.NoError(t, x.Add(item))
	}

	assert.Positive(t, random.wordCalls)
	assert.Positive(t, random.boundedCalls)
	assert.GreaterOrEqual(t, random.wordCalls, random.boundedCalls)
	assert.LessOrEqual(t, random.wordCalls, random.boundedCalls+1)
	t.Logf(
		xTestRandomCallsMessage,
		random.wordCalls,
		random.boundedCalls,
	)
}

func TestXNextSkipMatchesExactBinomialCDF(t *testing.T) {
	tests := []struct {
		seen uint64
		size uint64
	}{
		{seen: 2, size: 2},
		{seen: 6, size: 3},
		{seen: 12, size: 5},
	}
	const prefixBuckets = 256
	secondWord := uint64(math.MaxUint64 / 2)

	for _, test := range tests {
		for bucket := range prefixBuckets {
			firstWord := uint64(bucket)<<56 | uint64(1)<<55
			random := &xScriptedRandom{words: []uint64{firstWord, secondWord}}
			x := &X[int]{random: random, size: test.size, seen: test.seen}

			got, err := x.nextSkip()
			require.NoError(t, err)
			want := exactSkipFromBinaryPrefix(test.seen, test.size, firstWord, secondWord)

			assert.Equal(
				t,
				want,
				got,
				xTestExactSkipMessage,
				test.seen,
				test.size,
				bucket,
			)
		}
	}
}

func exactSkipFromBinaryPrefix(seen, size, firstWord, secondWord uint64) uint64 {
	var prefix big.Int
	prefix.SetUint64(firstWord)
	prefix.Lsh(&prefix, xRandomWordBits)
	var lowWord big.Int
	lowWord.SetUint64(secondWord)
	prefix.Or(&prefix, &lowWord)

	var scale big.Int
	scale.SetUint64(1)
	scale.Lsh(&scale, 2*xRandomWordBits)
	var threshold big.Rat
	threshold.SetFrac(&prefix, &scale)

	sampleCombinations := new(big.Int).Binomial(int64(seen), int64(size))
	for skip := uint64(0); ; skip++ {
		populationCombinations := new(big.Int).Binomial(
			int64(seen+skip+1),
			int64(size),
		)
		var survival big.Rat
		survival.SetFrac(sampleCombinations, populationCombinations)
		if survival.Cmp(&threshold) <= 0 {
			return skip
		}
	}
}

func TestXMaintainsReservoirBounds(t *testing.T) {
	x, err := NewX[int](5, testRandom())
	require.NoError(t, err)

	for item := range 1_000 {
		require.NoError(t, x.Add(item))
		assert.LessOrEqual(t, x.Len(), 5)
	}

	assert.Len(t, x.Sample(), 5)
	assert.Equal(t, uint64(1_000), x.Seen())
}

func TestSecureXMaintainsReservoirBounds(t *testing.T) {
	cryptotest.SetGlobalRandom(t, 1)

	x, err := NewSecureX[int](5)
	require.NoError(t, err)

	for item := range 1_000 {
		require.NoError(t, x.Add(item))
		assert.LessOrEqual(t, x.Len(), 5)
	}

	assert.Len(t, x.Sample(), 5)
	assert.Equal(t, uint64(1_000), x.Seen())
}

func TestXCounterLimit(t *testing.T) {
	random := &xScriptedRandom{
		words: []uint64{math.MaxUint64},
		slots: []uint64{0},
	}
	x := &X[int]{
		random: random,
		items:  []int{1, 2},
		size:   2,
		seen:   math.MaxUint64 - 1,
	}

	require.NoError(t, x.Add(3))
	require.Equal(t, uint64(math.MaxUint64), x.Seen())
	require.ErrorIs(t, x.Add(4), helpers.ErrStreamTooLong)
}

func TestXCounterLimitSaturatesLongSkip(t *testing.T) {
	x := &X[int]{
		random: &xScriptedRandom{words: []uint64{0}},
		items:  []int{1, 2},
		size:   2,
		seen:   math.MaxUint64 - 1,
	}

	require.NoError(t, x.Add(3))
	assert.Equal(t, []int{1, 2}, x.Sample())
	assert.Equal(t, uint64(math.MaxUint64), x.Seen())
	require.ErrorIs(t, x.Add(4), helpers.ErrStreamTooLong)
}

func TestXLeavesStateUnchangedWhenSkipGenerationFails(t *testing.T) {
	x := &X[int]{
		random: xFailingRandom{failWord: true},
		items:  []int{10, 20},
		size:   2,
		seen:   2,
	}

	err := x.Add(30)

	require.ErrorIs(t, err, errXTestRandomFailure)
	assert.Equal(t, []int{10, 20}, x.Sample())
	assert.Equal(t, uint64(2), x.Seen())
}

func TestXLeavesStateUnchangedWhenReplacementGenerationFails(t *testing.T) {
	x := &X[int]{
		random: xFailingRandom{},
		items:  []int{10, 20},
		size:   2,
		seen:   2,
	}

	err := x.Add(30)

	require.ErrorIs(t, err, errXTestRandomFailure)
	assert.Equal(t, []int{10, 20}, x.Sample())
	assert.Equal(t, uint64(2), x.Seen())
	assert.True(t, x.skipReady)
}
