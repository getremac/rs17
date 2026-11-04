// Copyright (c) 2026 Remac Technologies Inc.
//
// This source code is licensed under the MIT License found in the
// LICENSE file in the root directory of this source tree.
//
// SPDX-License-Identifier: MIT

package helpers

import (
	"math"
	"math/big"
	"math/bits"
)

// binaryUniform represents one uniform binary fraction as a nested interval.
// Its integer fields retain comparison storage across skip calculations.
type binaryUniform struct {
	// random supplies each independent 64-bit extension.
	random Source
	// prefix is the integer represented by every generated threshold bit.
	prefix big.Int
	// scale is 2^m, where m is the number of retained threshold bits.
	scale big.Int
	// scaledNumerator stores probability.numerator*scale during comparison.
	scaledNumerator big.Int
	// lowerNumerator stores prefix*probability.denominator.
	lowerNumerator big.Int
	// upperNumerator stores (prefix+1)*probability.denominator.
	upperNumerator big.Int
	// wordInteger is reusable storage for the newest random word.
	wordInteger big.Int
}

// reset starts a new independent binary fraction while retaining allocated
// integer storage.
func (u *binaryUniform) reset(random Source) {
	u.random = random
	u.prefix.SetUint64(0)
	u.scale.SetUint64(0)
}

// atLeast reports whether the uniform fraction is at least probability,
// requesting more random words only while the comparison remains unresolved.
func (u *binaryUniform) atLeast(probability *probability) (bool, error) {
	for {
		if u.scale.Sign() == 0 {
			if err := u.appendWord(); err != nil {
				return false, err
			}
		}

		u.scaledNumerator.Mul(&probability.numerator, &u.scale)
		u.lowerNumerator.Mul(&u.prefix, &probability.denominator)
		if u.scaledNumerator.Cmp(&u.lowerNumerator) <= 0 {
			return true, nil
		}

		u.upperNumerator.Add(&u.lowerNumerator, &probability.denominator)
		if u.scaledNumerator.Cmp(&u.upperNumerator) >= 0 {
			return false, nil
		}

		if err := u.appendWord(); err != nil {
			return false, err
		}
	}
}

// appendWord extends the retained threshold prefix by 64 independent bits.
func (u *binaryUniform) appendWord() error {
	word, err := u.random.Word()
	if err != nil {
		return err
	}

	u.wordInteger.SetUint64(word)
	u.prefix.Lsh(&u.prefix, WordBits)
	u.prefix.Or(&u.prefix, &u.wordInteger)
	if u.scale.Sign() == 0 {
		u.scale.SetUint64(1)
	}
	u.scale.Lsh(&u.scale, WordBits)
	return nil
}

// probability stores a positive reduced rational and reusable update storage.
type probability struct {
	// numerator and denominator hold the reduced survival probability.
	numerator   big.Int
	denominator big.Int
	// factorNumerator and factorDenominator retain update-factor storage.
	factorNumerator   big.Int
	factorDenominator big.Int
	// divisor retains cross-cancellation storage.
	divisor big.Int
}

// Workspace retains Algorithm X's arbitrary-precision state across skip
// generations. Its zero value is ready for use.
type Workspace struct {
	// threshold is reset for each skip while retaining allocated integer words.
	threshold binaryUniform
	// survival is the current exact Algorithm X tail probability.
	survival probability
}

// setUint64 sets p to the reduced fraction numerator/denominator. Both values
// must be positive.
func (p *probability) setUint64(numerator, denominator uint64) {
	divisor := greatestCommonDivisor(numerator, denominator)
	p.numerator.SetUint64(numerator / divisor)
	p.denominator.SetUint64(denominator / divisor)
}

// multiplyUint64 multiplies p by numerator/denominator while keeping the
// stored fraction reduced through factor and cross cancellation.
func (p *probability) multiplyUint64(numerator, denominator uint64) {
	divisor := greatestCommonDivisor(numerator, denominator)
	numerator /= divisor
	denominator /= divisor

	divisor = p.gcdWithUint64(&p.numerator, denominator)
	if divisor > 1 {
		p.divisor.SetUint64(divisor)
		p.numerator.Quo(&p.numerator, &p.divisor)
		denominator /= divisor
	}

	divisor = p.gcdWithUint64(&p.denominator, numerator)
	if divisor > 1 {
		p.divisor.SetUint64(divisor)
		p.denominator.Quo(&p.denominator, &p.divisor)
		numerator /= divisor
	}

	p.factorNumerator.SetUint64(numerator)
	p.numerator.Mul(&p.numerator, &p.factorNumerator)
	p.factorDenominator.SetUint64(denominator)
	p.denominator.Mul(&p.denominator, &p.factorDenominator)
}

// gcdWithUint64 returns gcd(value, small) without constructing a quotient.
func (p *probability) gcdWithUint64(value *big.Int, small uint64) uint64 {
	return greatestCommonDivisor(small, remainderUint64(value, small))
}

// greatestCommonDivisor returns gcd(a,b) using Euclid's algorithm.
func greatestCommonDivisor(a, b uint64) uint64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// remainderUint64 computes non-negative value modulo positive divisor without
// constructing a quotient.
func remainderUint64(value *big.Int, divisor uint64) uint64 {
	remainder := uint64(0)
	words := value.Bits()
	for index := len(words); index > 0; index-- {
		word := uint64(words[index-1])
		if bits.UintSize == 64 {
			_, remainder = bits.Div64(remainder, word, divisor)
			continue
		}

		high := remainder >> 32
		low := remainder<<32 | word
		_, remainder = bits.Div64(high, low, divisor)
	}
	return remainder
}

// NextXSkip generates the number of occurrences Algorithm X skips after seen
// processed occurrences for a reservoir of size. The caller must provide
// seen >= size > 1 and a non-nil random source. The returned workspace remains
// reusable even when the random source reports an error.
func NextXSkip(
	seen, size uint64,
	random Source,
	workspace *Workspace,
) (uint64, *Workspace, error) {
	if workspace == nil {
		workspace = new(Workspace)
	}
	workspace.threshold.reset(random)
	position := seen + 1
	workspace.survival.setUint64(position-size, position)
	skip := uint64(0)

	for {
		stop, err := workspace.threshold.atLeast(&workspace.survival)
		if err != nil {
			return 0, workspace, err
		}
		if stop {
			return skip, workspace, nil
		}

		skip++
		if position == math.MaxUint64 {
			return skip, workspace, nil
		}
		position++
		workspace.survival.multiplyUint64(position-size, position)
	}
}
