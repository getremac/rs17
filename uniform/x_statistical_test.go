// Copyright (c) 2026 Remac Technologies Inc.
//
// This source code is licensed under the MIT License found in the
// LICENSE file in the root directory of this source tree.
//
// SPDX-License-Identifier: MIT

package uniform

import (
	"testing"
	"testing/cryptotest"
)

func TestXStatisticalUniformity(t *testing.T) {
	t.Run(statisticalPseudorandomModeName, func(t *testing.T) {
		random := testRandom()
		assertSubsetsAreUniform(t, func() (statisticalSampler, error) {
			return NewX[int](statisticalSampleSize, random)
		})
	})

	t.Run(statisticalSecureModeName, func(t *testing.T) {
		cryptotest.SetGlobalRandom(t, statisticalSecureSeed)
		assertSubsetsAreUniform(t, func() (statisticalSampler, error) {
			return NewSecureX[int](statisticalSampleSize)
		})
	})
}
