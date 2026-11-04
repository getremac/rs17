// Copyright (c) 2026 Remac Technologies Inc.
//
// This source code is licensed under the MIT License found in the
// LICENSE file in the root directory of this source tree.
//
// SPDX-License-Identifier: MIT

// Package uniform implements uniform reservoir-sampling algorithms without
// replacement for insertion-only streams.
//
// Sampling is performed over stream occurrences. Equal values that arrive at
// different positions are separate sampling units.
//
// Algorithms that offer cryptographically secure sampling provide an explicit
// secure constructor. They never silently downgrade to pseudorandom sampling.
// Algorithm Z also requires an explicit exact numeric engine selection.
//
// Samplers in this package are not safe for concurrent use.
package uniform
