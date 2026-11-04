// Copyright (c) 2026 Remac Technologies Inc.
//
// This source code is licensed under the MIT License found in the
// LICENSE file in the root directory of this source tree.
//
// SPDX-License-Identifier: MIT

package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"

	"github.com/getremac/rs17/uniform"
)

const (
	orderInsertPath             = "examples/uniform/algorithm_x/order_inserts.csv"
	openInsertErrorMessage      = "open order inserts: %w"
	closeInsertErrorMessage     = "close order inserts: %w"
	readInsertErrorMessage      = "read order insert: %w"
	invalidHeaderErrorMessage   = "validate order insert header: got %q"
	parseAmountErrorMessage     = "parse amount for order %q: %w"
	newPseudorandomErrorMessage = "create pseudorandom sampler: %w"
	newSecureErrorMessage       = "create secure sampler: %w"
	addInsertErrorMessage       = "sample order insert: %w"
	writeOutputErrorMessage     = "write sample output: %w"
	sampleHeader                = "sampled order inserts:"
	regionHeader                = "regions represented in the sample:"
	processedOutputFormat       = "processed inserts: %d\n"
	orderOutputFormat           = "%s %s region=%s status=%s amount_cents=%d\n"
	regionOutputFormat          = "%s: %d\n"

	insertedAtHeader = "inserted_at"
	orderIDHeader    = "order_id"
	regionHeaderName = "region"
	statusHeader     = "status"
	amountHeader     = "amount_cents"

	randomSeedOne  = 1
	randomSeedTwo  = 2
	sampleSize     = 8
	secureSampling = false

	insertedAtColumn = 0
	orderIDColumn    = 1
	regionColumn     = 2
	statusColumn     = 3
	amountColumn     = 4
	recordColumns    = 5
)

type orderInsert struct {
	insertedAt  string
	orderID     string
	region      string
	status      string
	amountCents int64
}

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
	sampler, err := uniform.NewX[orderInsert](sampleSize, random)
	if err != nil {
		return fmt.Errorf(newPseudorandomErrorMessage, err)
	}
	return sampleOrderInserts(sampler)
}

func runSecure() error {
	sampler, err := uniform.NewSecureX[orderInsert](sampleSize)
	if err != nil {
		return fmt.Errorf(newSecureErrorMessage, err)
	}
	return sampleOrderInserts(sampler)
}

func sampleOrderInserts(sampler *uniform.X[orderInsert]) (err error) {
	insertFile, err := os.Open(orderInsertPath)
	if err != nil {
		return fmt.Errorf(openInsertErrorMessage, err)
	}
	defer func() {
		if closeErr := insertFile.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf(closeInsertErrorMessage, closeErr))
		}
	}()

	reader := csv.NewReader(insertFile)
	header, err := reader.Read()
	if err != nil {
		return fmt.Errorf(readInsertErrorMessage, err)
	}
	if !validHeader(header) {
		return fmt.Errorf(invalidHeaderErrorMessage, header)
	}

	for {
		record, readErr := reader.Read()
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return fmt.Errorf(readInsertErrorMessage, readErr)
		}
		amountCents, parseErr := strconv.ParseInt(record[amountColumn], 10, 64)
		if parseErr != nil {
			return fmt.Errorf(parseAmountErrorMessage, record[orderIDColumn], parseErr)
		}
		insert := orderInsert{
			insertedAt:  record[insertedAtColumn],
			orderID:     record[orderIDColumn],
			region:      record[regionColumn],
			status:      record[statusColumn],
			amountCents: amountCents,
		}
		if err := sampler.Add(insert); err != nil {
			return fmt.Errorf(addInsertErrorMessage, err)
		}
	}

	if _, err := fmt.Fprintf(os.Stdout, processedOutputFormat, sampler.Seen()); err != nil {
		return fmt.Errorf(writeOutputErrorMessage, err)
	}
	if _, err := fmt.Fprintln(os.Stdout, sampleHeader); err != nil {
		return fmt.Errorf(writeOutputErrorMessage, err)
	}
	sample := sampler.Sample()
	regionCounts := make(map[string]int, len(sample))
	for _, insert := range sample {
		regionCounts[insert.region]++
		if _, err := fmt.Fprintf(
			os.Stdout,
			orderOutputFormat,
			insert.insertedAt,
			insert.orderID,
			insert.region,
			insert.status,
			insert.amountCents,
		); err != nil {
			return fmt.Errorf(writeOutputErrorMessage, err)
		}
	}

	if _, err := fmt.Fprintln(os.Stdout, regionHeader); err != nil {
		return fmt.Errorf(writeOutputErrorMessage, err)
	}
	regions := make([]string, 0, len(regionCounts))
	for region := range regionCounts {
		regions = append(regions, region)
	}
	slices.Sort(regions)
	for _, region := range regions {
		if _, err := fmt.Fprintf(os.Stdout, regionOutputFormat, region, regionCounts[region]); err != nil {
			return fmt.Errorf(writeOutputErrorMessage, err)
		}
	}
	return nil
}

func validHeader(header []string) bool {
	return len(header) == recordColumns &&
		header[insertedAtColumn] == insertedAtHeader &&
		header[orderIDColumn] == orderIDHeader &&
		header[regionColumn] == regionHeaderName &&
		header[statusColumn] == statusHeader &&
		header[amountColumn] == amountHeader
}
