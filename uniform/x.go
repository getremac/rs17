// Copyright (c) 2026 Remac Technologies Inc.
//
// This source code is licensed under the MIT License found in the
// LICENSE file in the root directory of this source tree.
//
// SPDX-License-Identifier: MIT

package uniform

import (
	cryptorand "crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/getremac/rs17/internal/helpers"
)

const (
	xSampleSizeOneErrorMessage   = "uniform: algorithm X does not support sample size 1, use algorithm R"
	secureRandomWordErrorMessage = "uniform: generate secure random word: %w"

	xRandomWordBits  = helpers.WordBits
	xRandomWordBytes = xRandomWordBits / 8
)

var (
	// ErrXSampleSizeOne is returned when Algorithm X is configured with a
	// sample size of one. Use Algorithm R for that sample size.
	ErrXSampleSizeOne = errors.New(xSampleSizeOneErrorMessage)
)

// skipRandom supplies both exact replacement slots and independent uniform
// 64-bit words used to construct Algorithm X's lazy binary threshold.
type skipRandom interface {
	boundedRandom
	helpers.Source
}

// Word returns one pseudorandom word from the caller-owned generator.
func (p pseudorandom) Word() (uint64, error) {
	return p.random.Uint64(), nil
}

// Word reads one cryptographically secure word without converting it
// through floating-point arithmetic.
func (secureRandom) Word() (uint64, error) {
	var data [xRandomWordBytes]byte
	if _, err := io.ReadFull(cryptorand.Reader, data[:]); err != nil {
		return 0, fmt.Errorf(secureRandomWordErrorMessage, err)
	}
	return binary.BigEndian.Uint64(data[:]), nil
}

// X maintains an Algorithm X sample of up to size items from an insertion-only
// stream. It generates skip counts internally, reducing random calls while the
// caller continues to pass every item to [X.Add].
//
// X supports sample size zero and sizes greater than one. Use Algorithm R for
// sample size one. X provides an exact distribution by comparing exact
// rational probabilities with lazily generated random bits. It is not safe
// for concurrent use.
type X[T any] struct {
	// random supplies exact threshold words and replacement slots.
	random skipRandom
	// workspace is allocated on the first skip calculation and then reused.
	workspace *helpers.Workspace
	// items is the current reservoir, its length never exceeds size.
	items []T
	// size is the configured reservoir capacity.
	size uint64
	// seen counts successfully processed stream occurrences.
	seen uint64
	// remainingSkip counts incoming occurrences still to ignore.
	remainingSkip uint64
	// skipReady distinguishes a generated zero skip from no generated skip.
	skipReady bool
}

// NewX returns a pseudorandom Algorithm X sampler with the requested sample
// size. It is suitable for statistical sampling, not security-sensitive
// selection. NewX returns an error if size is negative, size is one, or random
// is nil.
func NewX[T any](size int, random *rand.Rand) (*X[T], error) {
	validatedSize, err := validateXSize(size)
	if err != nil {
		return nil, err
	}
	if random == nil {
		return nil, errNilRandom
	}

	return &X[T]{
		random: pseudorandom{random: random},
		items:  make([]T, 0, size),
		size:   validatedSize,
	}, nil
}

// NewSecureX returns an Algorithm X sampler that obtains every random choice
// from crypto/rand. Use it when selections must resist prediction or
// manipulation. NewSecureX returns an error if size is negative or size is
// one.
func NewSecureX[T any](size int) (*X[T], error) {
	validatedSize, err := validateXSize(size)
	if err != nil {
		return nil, err
	}

	return &X[T]{
		random: secureRandom{},
		items:  make([]T, 0, size),
		size:   validatedSize,
	}, nil
}

// validateXSize enforces Algorithm X's supported capacities and returns the
// internal unsigned representation.
func validateXSize(size int) (uint64, error) {
	if size < 0 {
		return 0, errNegativeSize
	}
	if size == 1 {
		return 0, ErrXSampleSizeOne
	}

	// #nosec G115 -- size is non-negative, and every int value fits in uint64.
	return uint64(size), nil
}

// Add processes one occurrence from the stream. Items covered by the current
// skip count are accepted as processed but do not enter the reservoir.
//
// Add returns [helpers.ErrStreamTooLong] before the internal stream counter overflows.
// If random generation fails, Add leaves the reservoir and stream counter
// unchanged.
//
//nolint:dupl // X and Z retain direct algorithm-specific ingestion hot paths.
func (x *X[T]) Add(item T) error {
	// TODO: Add the approved skippable-source API so callers can fast-forward
	// without passing occurrences covered by a generated skip through Add.
	//
	// Physical skipping is possible only when the source provides an operation
	// that can advance by S occurrences without reading and passing each one to Add.

	if x.seen == math.MaxUint64 {
		return helpers.ErrStreamTooLong
	}

	nextSeen := x.seen + 1
	if uint64(len(x.items)) < x.size {
		x.items = append(x.items, item)
		x.seen = nextSeen
		return nil
	}
	if x.size == 0 {
		x.seen = nextSeen
		return nil
	}

	if !x.skipReady {
		skip, err := x.nextSkip()
		if err != nil {
			return err
		}
		x.remainingSkip = skip
		x.skipReady = true
	}

	if x.remainingSkip > 0 {
		x.remainingSkip--
		x.seen = nextSeen
		return nil
	}

	slot, err := x.random.uint64N(x.size)
	if err != nil {
		return err
	}
	x.items[slot] = item
	x.seen = nextSeen
	x.skipReady = false
	return nil
}

// nextSkip generates the number of incoming occurrences to ignore before the
// next replacement. If the exact skip extends beyond the uint64 stream limit,
// it returns the number of representable positions remaining.
func (x *X[T]) nextSkip() (uint64, error) {
	skip, workspace, err := helpers.NextXSkip(x.seen, x.size, x.random, x.workspace)
	x.workspace = workspace
	return skip, err
}

// Sample returns a new slice containing the current reservoir. It does not
// deep-copy values referenced by pointer, map, slice, or other reference-like
// elements. The returned order is unspecified.
func (x *X[T]) Sample() []T {
	return slices.Clone(x.items)
}

// Seen returns the number of successfully processed stream occurrences.
func (x *X[T]) Seen() uint64 {
	return x.seen
}

// Len returns the number of items currently held in the reservoir.
func (x *X[T]) Len() int {
	return len(x.items)
}
