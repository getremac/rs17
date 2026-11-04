# Algorithm X database-insert example

This program reads 64 synthetic order insertions from a CSV stream and keeps
an exact uniform eight-order backing sample.

## Idea in simple terms

Database systems use backing samples to summarize large relations without
keeping every tuple in memory. This example models an insertion-only order
feed and retains a bounded sample that a downstream statistics job could use.

The program:

1. creates an Algorithm X sampler with eight slots
2. decodes each row from `order_inserts.csv`
3. passes every typed order insertion to `Add`
4. prints the retained orders and their sample-region counts.

Algorithm X stores at most eight orders. It generates skip counts instead of a
new random admission draw for every row. The item-by-item API still reads and
passes every row, it does not skip CSV I/O.

Pseudorandom sampling is the default so the output is reproducible. Set
`secureSampling` to `true` in `main.go` to use
`uniform.NewSecureX[orderInsert]` when selections must be difficult to predict
or manipulate.

## Run

From the rs17 module root:

```text
go run ./examples/uniform/algorithm_x
```

