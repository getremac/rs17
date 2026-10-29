# Algorithm R access-log example

This example streams 120 synthetic access-log entries through
`uniform.NewR[string]` and prints a five-entry uniform sample. It never loads
the complete log into memory.

## Idea in simple terms

A production access log can contain millions of lines. Loading the complete
file just to choose a few representative entries wastes memory.

This program instead reads `access.log` one line at a time:

1. It creates an Algorithm R sampler that can hold five log entries.
2. The first five lines fill the sampler.
3. Every later line gets a fair chance to replace one of the stored lines.
4. After the file ends, it prints the five retained entries.

The sampler stores at most five log entries whether the input contains 120
lines or millions. Every input line has the same probability of appearing in
the final sample.

Pseudorandom sampling is used by default for reproducible analytics. Set
`secureSampling` to `true` in `main.go` to use `uniform.NewSecureR[string]`
instead.

- Keep the default for repeatable analytics and testing.
- Use secure mode when the selected entries must be difficult to predict or
  manipulate.

## Run

Run it from the rs17 module root:

```text
go run ./examples/uniform/algorithm_r
```

The program reads the checked-in `access.log` fixture and writes the sampled
lines to standard output.
 