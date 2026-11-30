# Unit 1 — Numbers and Bits

This unit focuses on number representation, bit manipulation, hexadecimal encoding, and integer formatting and parsing in Go.

The assignments recreate selected functionality from the Go standard library.

## Packages

### 1. `mybits`

Modelled on [`math/bits`](https://pkg.go.dev/math/bits).

Implements 32-bit bit manipulation functions:

- `OnesCount32` – Counts set bits.
- `Len32` – Returns the bit length.
- `RotateLeft32` – Rotates bits to the left.
- `Reverse32` – Reverses all bits.
- `ReverseBytes32` – Reverses byte order.

### 2. `myhex`

Modelled on [`encoding/hex`](https://pkg.go.dev/encoding/hex).

Implements hexadecimal encoding and decoding:

- `Encode` – Converts bytes into a lowercase hexadecimal string.
- `Decode` – Converts hexadecimal data back into bytes and reports success or failure.

### 3. `mystrconv`

Modelled on [`strconv`](https://pkg.go.dev/strconv).

Implements integer formatting and parsing:

- `FormatUint` – Formats unsigned integers in bases 2–36.
- `FormatInt` – Formats signed integers in bases 2–36.
- `ParseUint` – Parses unsigned integers with a specified base and bit size.
- `Atoi` – Parses a base-10 signed integer.

## Learning Goals

- Understand binary and hexadecimal representations.
- Practise bitwise operations and bit manipulation.
- Work with bytes, slices, and strings.
- Implement integer formatting and parsing.
- Handle invalid input and integer overflow.
- Explore Go standard library implementations.
