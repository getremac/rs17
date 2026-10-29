// Copyright (c) 2026 Remac Technologies Inc.
//
// This source code is licensed under the MIT License found in the
// LICENSE file in the root directory of this source tree.
//
// SPDX-License-Identifier: MIT

package uniform

import (
	cryptorand "crypto/rand"
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"slices"
	// "github.com/getremac/rs17/internal/helpers"
)

const (
	negativeSizeErrorMessage = "uniform: reservoir size must not be negative"
	nilRandomErrorMessage    = "uniform: random generator must not be nil"
	secureRandomErrorMessage = "uniform: generate secure random integer: %w"

	// ErrStreamTooLong reports that another occurrence would overflow the
	// library's uint64 stream-position domain.
)

var (
	errNegativeSize  = errors.New(negativeSizeErrorMessage)
	ErrStreamTooLong = errors.New("uniform: stream contains more than uint64 items")

	errNilRandom = errors.New(nilRandomErrorMessage)
)

// boundedRandom supplies exact uniform integers for reservoir admission and
// replacement decisions. Callers must provide a positive upper bound.
type boundedRandom interface {
	// uint64N returns an integer uniformly distributed in [0, n).
	uint64N(n uint64) (uint64, error)
}

// pseudorandom adapts a caller-owned math/rand/v2 generator to the internal
// bounded-random contract. It does not seed or synchronize the generator.
type pseudorandom struct {
	// random remains owned and seeded by the caller.
	random *rand.Rand
}

// uint64N delegates exact bounded-integer generation to the caller's source.
func (p pseudorandom) uint64N(n uint64) (uint64, error) {
	return p.random.N(n), nil
}

// secureRandom obtains unpredictable sampling decisions from crypto/rand.
type secureRandom struct{}

// uint64N returns an exact uniform integer in [0, n) using crypto/rand.Int.
func (secureRandom) uint64N(n uint64) (uint64, error) {
	value, err := cryptorand.Int(cryptorand.Reader, new(big.Int).SetUint64(n))
	if err != nil {
		return 0, fmt.Errorf(secureRandomErrorMessage, err)
	}
	return value.Uint64(), nil
}

// R maintains an Algorithm R sample of up to size items from an
// insertion-only stream.
//
// After processing n items, where n is at least size, every subset of size
// items has equal probability of being the current sample. Use [NewR] for
// pseudorandom statistical sampling and [NewSecureR] when selections must
// resist prediction or manipulation. The zero value is a valid sampler with
// size zero. An R is not safe for concurrent use.
type R[T any] struct {
	// random supplies admission and replacement decisions after the reservoir
	// becomes full.
	random boundedRandom
	// items is the current reservoir; its length never exceeds size.
	items []T
	// size is the configured reservoir capacity.
	size uint64
	// seen counts successfully processed stream occurrences.
	seen uint64
}

// NewR returns a pseudorandom Algorithm R sampler with the requested sample
// size. It is suitable for statistical sampling, not security-sensitive
// selection. NewR returns an error if size is negative or random is nil.
func NewR[T any](size int, random *rand.Rand) (*R[T], error) {
	if size < 0 {
		return nil, errNegativeSize
	}
	if random == nil {
		return nil, errNilRandom
	}

	return &R[T]{
		size:   uint64(size),
		items:  make([]T, 0, size),
		random: pseudorandom{random: random},
	}, nil
}

// NewSecureR returns an Algorithm R sampler that obtains every random choice
// from [crypto/rand]. Use it when selections must resist prediction or
// manipulation. It returns an error if size is negative.
func NewSecureR[T any](size int) (*R[T], error) {
	if size < 0 {
		return nil, errNegativeSize
	}

	return &R[T]{
		size:   uint64(size),
		items:  make([]T, 0, size),
		random: secureRandom{},
	}, nil
}

// Add processes one occurrence from the stream.
// It returns [ErrStreamTooLong] before the internal stream counter overflows.
// If random generation fails, Add leaves the reservoir and stream counter
// unchanged.
func (r *R[T]) Add(item T) error {
	if r.seen == math.MaxUint64 {
		return ErrStreamTooLong
	}

	nextSeen := r.seen + 1
	if uint64(len(r.items)) < r.size {
		r.items = append(r.items, item)
		r.seen = nextSeen
		return nil
	}
	if r.size == 0 {
		r.seen = nextSeen
		return nil
	}

	slot, err := r.random.uint64N(nextSeen)
	if err != nil {
		return err
	}

	if slot < r.size {
		r.items[slot] = item
	}
	r.seen = nextSeen
	return nil
}

// Sample returns a new slice containing the current reservoir. It does not
// deep-copy values referenced by pointer, map, slice, or other reference-like
// elements. The returned order is unspecified.
func (r *R[T]) Sample() []T {
	return slices.Clone(r.items)
}

// Seen returns the number of successfully processed stream occurrences.
func (r *R[T]) Seen() uint64 {
	return r.seen
}

// Len returns the number of items currently held in the reservoir.
func (r *R[T]) Len() int {
	return len(r.items)
}
