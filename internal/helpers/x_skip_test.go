// Copyright (c) 2026 Remac Technologies Inc.
//
// This source code is licensed under the MIT License found in the
// LICENSE file in the root directory of this source tree.
//
// SPDX-License-Identifier: MIT

package helpers

import (
	"errors"
	"math"
	"math/big"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testSourceExhaustedMessage  = "helpers test source exhausted"
	testOneWordBelowName        = "one word below"
	testOneWordAboveName        = "one word above"
	testTwoWordsBelowName       = "two words below"
	testTwoWordsAboveName       = "two words above"
	testThreeWordsBelowName     = "three words below"
	testThreeWordsAboveName     = "three words above"
	testSmallName               = "small"
	testSparseName              = "sparse"
	testNearCounterLimitName    = "near counter limit"
	testRemainderFailureMessage = "value=%s divisor=%d"
	testProbabilityStepMessage  = "step=%d"
)

var (
	errTestSourceExhausted = errors.New(testSourceExhaustedMessage)
)

// scriptedSource returns a fixed word sequence and records consumption.
type scriptedSource struct {
	// words is the complete deterministic source sequence.
	words []uint64
	// wordIndex is the number of words already returned.
	wordIndex int
}

// Word returns the next scripted word or an exhaustion error.
func (s *scriptedSource) Word() (uint64, error) {
	if s.wordIndex >= len(s.words) {
		return 0, errTestSourceExhausted
	}
	word := s.words[s.wordIndex]
	s.wordIndex++
	return word, nil
}

func TestBinaryUniformExpandsPastOneWord(t *testing.T) {
	oneThirdPrefix := uint64(math.MaxUint64 / 3)
	tests := []struct {
		name  string
		words []uint64
		want  bool
	}{
		{name: testOneWordBelowName, words: []uint64{uint64(1) << 62}, want: false},
		{name: testOneWordAboveName, words: []uint64{uint64(1) << 63}, want: true},
		{name: testTwoWordsBelowName, words: []uint64{oneThirdPrefix, 0}, want: false},
		{name: testTwoWordsAboveName, words: []uint64{oneThirdPrefix, math.MaxUint64}, want: true},
		{name: testThreeWordsBelowName, words: []uint64{oneThirdPrefix, oneThirdPrefix, 0}, want: false},
		{name: testThreeWordsAboveName, words: []uint64{oneThirdPrefix, oneThirdPrefix, math.MaxUint64}, want: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			random := &scriptedSource{words: test.words}
			uniform := binaryUniform{random: random}
			var target probability
			target.setUint64(1, 3)

			got, err := uniform.atLeast(&target)

			require.NoError(t, err)
			assert.Equal(t, test.want, got)
			assert.Equal(t, len(test.words), random.wordIndex)
		})
	}
}

func TestRemainderUint64MatchesBigInt(t *testing.T) {
	multiword := new(big.Int).SetUint64(math.MaxUint64)
	multiword.Lsh(multiword, 130)
	multiword.Add(multiword, new(big.Int).SetUint64(12345))
	values := []*big.Int{
		new(big.Int),
		new(big.Int).SetUint64(math.MaxUint64),
		multiword,
	}
	divisors := []uint64{1, 2, 3, uint64(1)<<32 + 15, math.MaxUint64}

	for _, value := range values {
		for _, divisor := range divisors {
			divisorInteger := new(big.Int).SetUint64(divisor)
			want := new(big.Int).Mod(value, divisorInteger).Uint64()

			got := remainderUint64(value, divisor)

			assert.Equal(t, want, got, testRemainderFailureMessage, value, divisor)
		}
	}
}

func TestProbabilityMatchesBigRat(t *testing.T) {
	tests := []struct {
		name  string
		seen  uint64
		size  uint64
		steps int
	}{
		{name: testSmallName, seen: 2, size: 2, steps: 100},
		{name: testSparseName, seen: 10_000, size: 10, steps: 100},
		{name: testNearCounterLimitName, seen: math.MaxUint64 - 100, size: 10, steps: 99},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			position := test.seen + 1
			var got probability
			got.setUint64(position-test.size, position)
			want := testRatFromUint64(position-test.size, position)

			for step := range test.steps {
				gotRat := new(big.Rat).SetFrac(&got.numerator, &got.denominator)
				assert.Zero(t, gotRat.Cmp(want), testProbabilityStepMessage, step)

				position++
				got.multiplyUint64(position-test.size, position)
				want.Mul(want, testRatFromUint64(position-test.size, position))
			}
		})
	}
}

// testRatFromUint64 constructs an exact rational from unsigned components.
func testRatFromUint64(numerator, denominator uint64) *big.Rat {
	numeratorInteger := new(big.Int).SetUint64(numerator)
	denominatorInteger := new(big.Int).SetUint64(denominator)
	return new(big.Rat).SetFrac(numeratorInteger, denominatorInteger)
}
