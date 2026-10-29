// Copyright (c) 2026 Remac Technologies Inc.
//
// This source code is licensed under the MIT License found in the
// LICENSE file in the root directory of this source tree.
//
// SPDX-License-Identifier: MIT

package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/getremac/rs17/uniform"
)

const (
	accessLogPath               = "examples/uniform/algorithm_r/access.log"
	openLogErrorMessage         = "open access log: %w"
	closeLogErrorMessage        = "close access log: %w"
	newPseudorandomErrorMessage = "create pseudorandom sampler: %w"
	newSecureErrorMessage       = "create secure sampler: %w"
	addLogEntryErrorMessage     = "sample log entry: %w"
	readLogErrorMessage         = "read access log: %w"
	writeOutputErrorMessage     = "write sampled log entry: %w"
	sampleHeader                = "sampled access-log entries:"

	randomSeedOne  = 1
	randomSeedTwo  = 2
	sampleSize     = 5
	secureSampling = false
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if secureSampling {
		return runSecure()
	}
	return runPseudorandom()
}

func runPseudorandom() error {
	//nolint:gosec // This mode intentionally demonstrates reproducible analytics sampling.
	random := rand.New(rand.NewPCG(randomSeedOne, randomSeedTwo))
	sampler, err := uniform.NewR[string](sampleSize, random)
	if err != nil {
		return fmt.Errorf(newPseudorandomErrorMessage, err)
	}
	return sampleAccessLog(sampler)
}

func runSecure() error {
	sampler, err := uniform.NewSecureR[string](sampleSize)
	if err != nil {
		return fmt.Errorf(newSecureErrorMessage, err)
	}
	return sampleAccessLog(sampler)
}

func sampleAccessLog(sampler *uniform.R[string]) (err error) {
	accessLog, err := os.Open(accessLogPath)
	if err != nil {
		return fmt.Errorf(openLogErrorMessage, err)
	}
	defer func() {
		if closeErr := accessLog.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf(closeLogErrorMessage, closeErr))
		}
	}()

	scanner := bufio.NewScanner(accessLog)
	for scanner.Scan() {
		if err := sampler.Add(scanner.Text()); err != nil {
			return fmt.Errorf(addLogEntryErrorMessage, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf(readLogErrorMessage, err)
	}

	if _, err := fmt.Fprintln(os.Stdout, sampleHeader); err != nil {
		return fmt.Errorf(writeOutputErrorMessage, err)
	}
	for _, entry := range sampler.Sample() {
		if _, err := fmt.Fprintln(os.Stdout, entry); err != nil {
			return fmt.Errorf(writeOutputErrorMessage, err)
		}
	}
	return nil
}
