// Copyright (c) 2026 Remac Technologies Inc.
//
// This source code is licensed under the MIT License found in the
// LICENSE file in the root directory of this source tree.
//
// SPDX-License-Identifier: MIT

package helpers

import "errors"

const (
	streamTooLongErrorMessage = "uniform: stream contains more than uint64 items"

	// WordBits is the number of unbiased bits supplied by one [Source] word.
	WordBits = 64
)

var (
	// ErrStreamTooLong reports that another occurrence would overflow the
	// library's uint64 stream-position domain.
	ErrStreamTooLong = errors.New( "uniform: stream contains more than uint64 items")
)

// Source supplies independent, uniformly distributed 64-bit words.
type Source interface {
	// Word returns one value uniformly distributed over [0, 2^64).
	Word() (uint64, error)
}
