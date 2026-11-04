# Copyright (c) 2026 Remac Technologies Inc.
#
# This source code is licensed under the MIT License found in the
# LICENSE file in the root directory of this source tree.
#
# SPDX-License-Identifier: MIT

GO ?= go
TEST_PACKAGES := ./...
COVERAGE_PACKAGES := ./uniform,./internal/...
COVERAGE_DIRECTORY := .coverage
COVERAGE_PROFILE := $(COVERAGE_DIRECTORY)/coverage.out
COVERAGE_REPORT := $(COVERAGE_DIRECTORY)/coverage.html
BENCHSTAT ?= benchstat
BENCH_OUTPUT_DIR ?= .benchmarks
BENCH_COUNT ?= 20
BENCH_TIME ?= 3s
BENCH_ADD_ITERATIONS ?= 10000x

.PHONY: test test-coverage example-r example-x example-z \
	bench-public bench-r bench-x bench-z bench-r-add bench-r-core \
	bench-x-add bench-x-core bench-z-add bench-z-core \
	bench-stream-comparison bench-stream-matrix

.NOTPARALLEL:

test:
	$(GO) test $(TEST_PACKAGES) -v -count=1

test-coverage:
	mkdir -p $(COVERAGE_DIRECTORY)
	$(GO) test $(TEST_PACKAGES) -count=1 \
		-coverpkg=$(COVERAGE_PACKAGES) \
		-coverprofile=$(COVERAGE_PROFILE)
	$(GO) tool cover -func=$(COVERAGE_PROFILE)
	$(GO) tool cover -html=$(COVERAGE_PROFILE) -o $(COVERAGE_REPORT)
	@echo "coverage report: $(COVERAGE_REPORT)"

example-r:
	$(GO) run ./examples/uniform/algorithm_r

example-x:
	$(GO) run ./examples/uniform/algorithm_x

example-z:
	$(GO) run ./examples/uniform/algorithm_z

bench-public: bench-r bench-x bench-z

bench-r: bench-r-add bench-r-core

bench-x: bench-x-add bench-x-core

bench-z: bench-z-add bench-z-core

bench-r-add: | $(BENCH_OUTPUT_DIR)
	$(GO) test ./uniform -run '^$$' -bench '^BenchmarkRAdd$$' \
		-benchtime=$(BENCH_ADD_ITERATIONS) -count=$(BENCH_COUNT) -benchmem \
		> $(BENCH_OUTPUT_DIR)/r-add.txt
	$(BENCHSTAT) $(BENCH_OUTPUT_DIR)/r-add.txt \
		> $(BENCH_OUTPUT_DIR)/r-add-summary.txt
	cat $(BENCH_OUTPUT_DIR)/r-add-summary.txt

bench-r-core: | $(BENCH_OUTPUT_DIR)
	$(GO) test ./uniform -run '^$$' \
		-bench '^BenchmarkR(Construction|Sample|Stream)$$' \
		-benchtime=$(BENCH_TIME) -count=$(BENCH_COUNT) -benchmem \
		> $(BENCH_OUTPUT_DIR)/r-core.txt
	$(BENCHSTAT) $(BENCH_OUTPUT_DIR)/r-core.txt \
		> $(BENCH_OUTPUT_DIR)/r-core-summary.txt
	cat $(BENCH_OUTPUT_DIR)/r-core-summary.txt

bench-x-add: | $(BENCH_OUTPUT_DIR)
	$(GO) test ./uniform -run '^$$' -bench '^BenchmarkXAdd$$' \
		-benchtime=$(BENCH_ADD_ITERATIONS) -count=$(BENCH_COUNT) -benchmem \
		> $(BENCH_OUTPUT_DIR)/x-add.txt
	$(BENCHSTAT) $(BENCH_OUTPUT_DIR)/x-add.txt \
		> $(BENCH_OUTPUT_DIR)/x-add-summary.txt
	cat $(BENCH_OUTPUT_DIR)/x-add-summary.txt

bench-x-core: | $(BENCH_OUTPUT_DIR)
	$(GO) test ./uniform -run '^$$' \
		-bench '^BenchmarkX(Construction|Sample|Stream)$$' \
		-benchtime=$(BENCH_TIME) -count=$(BENCH_COUNT) -benchmem \
		> $(BENCH_OUTPUT_DIR)/x-core.txt
	$(BENCHSTAT) $(BENCH_OUTPUT_DIR)/x-core.txt \
		> $(BENCH_OUTPUT_DIR)/x-core-summary.txt
	cat $(BENCH_OUTPUT_DIR)/x-core-summary.txt

bench-z-add: | $(BENCH_OUTPUT_DIR)
	$(GO) test ./uniform -timeout=0 -run '^$$' -bench '^BenchmarkZAdd$$' \
		-benchtime=$(BENCH_ADD_ITERATIONS) -count=$(BENCH_COUNT) -benchmem \
		> $(BENCH_OUTPUT_DIR)/z-add.txt
	$(BENCHSTAT) $(BENCH_OUTPUT_DIR)/z-add.txt \
		> $(BENCH_OUTPUT_DIR)/z-add-summary.txt
	cat $(BENCH_OUTPUT_DIR)/z-add-summary.txt

bench-z-core: | $(BENCH_OUTPUT_DIR)
	$(GO) test ./uniform -timeout=0 -run '^$$' \
		-bench '^BenchmarkZ(Construction|Sample|Stream)$$' \
		-benchtime=$(BENCH_TIME) -count=$(BENCH_COUNT) -benchmem \
		> $(BENCH_OUTPUT_DIR)/z-core.txt
	$(BENCHSTAT) $(BENCH_OUTPUT_DIR)/z-core.txt \
		> $(BENCH_OUTPUT_DIR)/z-core-summary.txt
	cat $(BENCH_OUTPUT_DIR)/z-core-summary.txt

bench-stream-comparison: | $(BENCH_OUTPUT_DIR)
	truncate -s 0 $(BENCH_OUTPUT_DIR)/r-stream-raw.txt
	truncate -s 0 $(BENCH_OUTPUT_DIR)/x-stream-raw.txt
	truncate -s 0 $(BENCH_OUTPUT_DIR)/z-stream-raw.txt
	set -e; for run in $$(seq 1 $(BENCH_COUNT)); do \
		$(GO) test ./uniform -run '^$$' -bench '^BenchmarkRStream$$' \
			-benchtime=$(BENCH_TIME) -count=1 -benchmem \
			>> $(BENCH_OUTPUT_DIR)/r-stream-raw.txt; \
		$(GO) test ./uniform -run '^$$' -bench '^BenchmarkXStream$$' \
			-benchtime=$(BENCH_TIME) -count=1 -benchmem \
			>> $(BENCH_OUTPUT_DIR)/x-stream-raw.txt; \
		$(GO) test ./uniform -timeout=0 -run '^$$' -bench '^BenchmarkZStream$$' \
			-benchtime=$(BENCH_TIME) -count=1 -benchmem \
			>> $(BENCH_OUTPUT_DIR)/z-stream-raw.txt; \
	done
	sed 's/^BenchmarkRStream/BenchmarkUniformStream/' \
		$(BENCH_OUTPUT_DIR)/r-stream-raw.txt \
		> $(BENCH_OUTPUT_DIR)/r-stream.txt
	sed 's/^BenchmarkXStream/BenchmarkUniformStream/' \
		$(BENCH_OUTPUT_DIR)/x-stream-raw.txt \
		> $(BENCH_OUTPUT_DIR)/x-stream.txt
	sed -n -E \
		'/^(goos:|goarch:|pkg:|cpu:|BenchmarkZStream.*engine=expression)/p' \
		$(BENCH_OUTPUT_DIR)/z-stream-raw.txt \
		| sed -E \
		's#^BenchmarkZStream/phase=(x-to-z|x-only)/#BenchmarkUniformStream/#; s#/engine=expression##' \
		> $(BENCH_OUTPUT_DIR)/z-expression-stream.txt
	sed -n -E \
		'/^(goos:|goarch:|pkg:|cpu:|BenchmarkZStream.*engine=formula)/p' \
		$(BENCH_OUTPUT_DIR)/z-stream-raw.txt \
		| sed -E \
		's#^BenchmarkZStream/phase=(x-to-z|x-only)/#BenchmarkUniformStream/#; s#/engine=formula##' \
		> $(BENCH_OUTPUT_DIR)/z-formula-stream.txt
	$(BENCHSTAT) \
		$(BENCH_OUTPUT_DIR)/r-stream.txt \
		$(BENCH_OUTPUT_DIR)/x-stream.txt \
		$(BENCH_OUTPUT_DIR)/z-expression-stream.txt \
		$(BENCH_OUTPUT_DIR)/z-formula-stream.txt \
		> $(BENCH_OUTPUT_DIR)/stream-comparison-summary.txt
	cat $(BENCH_OUTPUT_DIR)/stream-comparison-summary.txt

bench-stream-matrix: | $(BENCH_OUTPUT_DIR)
	truncate -s 0 $(BENCH_OUTPUT_DIR)/stream-matrix-raw.txt
	set -e; for run in $$(seq 1 $(BENCH_COUNT)); do \
		$(GO) test ./uniform -timeout=0 -run '^$$' \
			-bench '^BenchmarkUniformStreamMatrix$$' \
			-benchtime=$(BENCH_TIME) -count=1 -benchmem \
			>> $(BENCH_OUTPUT_DIR)/stream-matrix-raw.txt; \
	done
	$(BENCHSTAT) $(BENCH_OUTPUT_DIR)/stream-matrix-raw.txt \
		> $(BENCH_OUTPUT_DIR)/stream-matrix-summary.txt
	cat $(BENCH_OUTPUT_DIR)/stream-matrix-summary.txt

$(BENCH_OUTPUT_DIR):
	mkdir -p $(BENCH_OUTPUT_DIR)
