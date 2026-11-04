# rs17

`rs17` keeps fixed-capacity random samples from streams whose final length is
unknown. Its Go APIs state the probability contract, ownership rules, and
operational trade-offs for each algorithm.

Status: early development. The public API is not stable yet.

## Requirements

- Go 1.27.3

## Installation

After the standalone repository is published:

```text
go get github.com/getremac/rs17
```

## License

MIT. Every Go source file carries a copyright notice, a pointer to the complete
license, and an SPDX identifier. See [`LICENSE`](LICENSE) for the full terms.
