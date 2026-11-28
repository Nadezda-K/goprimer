# Go Primer

Go Primer is a collection of small Go packages that reimplement selected operations from the Go standard library. The exercises cover data structures, sorting, bit manipulation, and text encoding. Each package has tests, and several test suites compare results with the corresponding standard library functions.

## Packages

| Package | What it covers |
| --- | --- |
| [`mybits`](mybits/) | Counting, rotating, and reversing bits in `uint32` values |
| [`myfmt`](myfmt/) | Converting supported values to strings with `Sprint` |
| [`myhex`](myhex/) | Hexadecimal encoding and decoding |
| [`mylist`](mylist/) | A doubly linked list |
| [`mymaps`](mymaps/) | Comparing, cloning, and clearing `map[string]int` values |
| [`myslices`](myslices/) | Comparing, cloning, inserting, filtering, and transforming integer slices |
| [`mysort`](mysort/) | Sorting through a `Len`, `Less`, and `Swap` interface, with helpers for integers, floats, and strings |
| [`mystrconv`](mystrconv/) | Integer formatting and parsing |
| [`mystrings`](mystrings/) | String search, splitting, trimming, lowercasing, and repetition |
| [`myunicode`](myunicode/) | Character classification and case conversion for ASCII runes |
| [`myutf8`](myutf8/) | Rune validation and UTF-8 encoding |

## Standard library compatibility

These tables describe the intended contracts. “Same” means the exercise calls for matching the standard signature and behavior. “Specialized” means matching behavior for the stated types. “Different” identifies an intentional API or behavior change.

### mybits

| Function | Standard counterpart | Intended contract |
| --- | --- | --- |
| `OnesCount32` | `math/bits.OnesCount32` | Same |
| `Len32` | `math/bits.Len32` | Same |
| `RotateLeft32` | `math/bits.RotateLeft32` | Same |
| `Reverse32` | `math/bits.Reverse32` | Same |
| `ReverseBytes32` | `math/bits.ReverseBytes32` | Same |

### myfmt

| Function | Standard counterpart | Intended contract |
| --- | --- | --- |
| `Sprint` | `fmt.Sprint` | Different. Takes one value. Supports nil, errors, strings, bools, ints, int64s, uint64s, and byte slices. It renders byte slices as text and returns `%!(unsupported type)` for other values. A panic from an error's `Error` method may propagate. |

### myhex

| Function | Standard counterpart | Intended contract |
| --- | --- | --- |
| `Encode` | `encoding/hex.Encode` | Different signature. Produces the same lowercase encoding in a new slice. |
| `Decode` | `encoding/hex.Decode` | Different signature and failure behavior. Accepts either case and returns a new slice and a success flag. Odd-length or invalid input returns `(nil, false)` with no partial result. |

### mylist

| Function or type | Standard counterpart | Intended contract |
| --- | --- | --- |
| `Element`, `List` | `container/list.Element`, `container/list.List` | Same public behavior for the supported methods, with a smaller method set. The zero value of `List` is ready to use. |
| `New` | `container/list.New` | Same |
| `Element.Next` | `container/list.Element.Next` | Same |
| `List.Init` | `container/list.List.Init` | Same |
| `List.Len` | `container/list.List.Len` | Same |
| `List.Front` | `container/list.List.Front` | Same |
| `List.PushBack` | `container/list.List.PushBack` | Same |
| `List.InsertAfter` | `container/list.List.InsertAfter` | Same |
| `List.Remove` | `container/list.List.Remove` | Same |
| `List.Back` | `container/list.List.Back` | Same return behavior. The implementation includes this helper beyond the exercise's required methods. |

### mymaps

| Function | Standard counterpart | Intended contract |
| --- | --- | --- |
| `Equal` | `maps.Equal` | Specialized to `map[string]int`. |
| `Clone` | `maps.Clone` | Specialized to `map[string]int`. |
| `Clear` | Built-in `clear` | Same clearing behavior for `map[string]int`, including nil maps. The `maps` package has no `Clear` function. |

### myslices

| Function | Standard counterpart | Intended contract |
| --- | --- | --- |
| `IntsEqual` | `slices.Equal` | Specialized to `[]int`. |
| `IntsClone` | `slices.Clone` | Specialized to `[]int`. |
| `IntsInsert` | `slices.Insert` | Different. Accepts the values as a slice, leaves the original backing array untouched, and returns a new slice. An index outside `0..len(s)` returns `(nil, false)`. |
| `IntsMax` | `slices.Max` | Different. Returns the maximum and a success flag. Empty input returns `(0, false)`. |
| `IntsDeleteFunc` | `slices.DeleteFunc` | Specialized to `[]int`. Updates the backing array, so use the returned slice. |
| `IntsFilter` | None | Returns a new slice of matching elements in input order, with a non-nil empty result when none match. |
| `IntsMap` | None | Returns a new slice with the function applied to each element. The result is non-nil even for empty input. |

### mysort

| Function or type | Standard counterpart | Intended contract |
| --- | --- | --- |
| `Interface` | `sort.Interface` | Same `Len`, `Less`, and `Swap` methods. |
| `Sort` | `sort.Sort` | Same sorting contract. |
| `IntSlice` | `sort.IntSlice` | Same behavior for `Len`, `Less`, and `Swap`, with a smaller method set. |
| `Float64Slice` | `sort.Float64Slice` | Same behavior for `Len`, `Less`, and `Swap`, including NaNs sorting before other values. The method set is smaller. |
| `Ints` | `sort.Ints` | Same |
| `Float64s` | `sort.Float64s` | Same |
| `StringSlice` | `sort.StringSlice` | Different. `Len` and `Swap` behave the same. `Less` compares byte lengths. |
| `Strs` | `sort.Strings` | Different. Sorts by byte length in place. |

### mystrconv

| Function | Standard counterpart | Intended contract |
| --- | --- | --- |
| `FormatUint` | `strconv.FormatUint` | Different. Returns the same text for bases 2 through 36 and `("", false)` for an invalid base. |
| `FormatInt` | `strconv.FormatInt` | Different. Returns the same text for bases 2 through 36 and `("", false)` for an invalid base. |
| `ParseUint` | `strconv.ParseUint` | Different. Requires an explicit base from 2 through 36 and a bit size from 1 through 64, with 0 meaning 64. Rejects signs, whitespace, and underscores. Any failure, including overflow, returns `(0, false)`. |
| `Atoi` | `strconv.Atoi` | Different. Parses signed decimal with an optional leading sign. The exercise specifies the 64-bit signed range and returns `(0, false)` for invalid input or overflow. |

### mystrings

| Function | Standard counterpart | Intended contract |
| --- | --- | --- |
| `Index` | `strings.Index` | Same |
| `HasPrefix` | `strings.HasPrefix` | Same |
| `Cut` | `strings.Cut` | Same |
| `Count` | `strings.Count` | Same |
| `IndexRune` | `strings.IndexRune` | Same |
| `TrimSpace` | `strings.TrimSpace` | Different. Trims only leading and trailing whitespace recognized by `myunicode.IsSpace`. |
| `ToLower` | `strings.ToLower` | Different. Lowercases ASCII uppercase letters only. Other runes are unchanged. |
| `Repeat` | `strings.Repeat` | Different. Returns the repeated string and a success flag. A negative count returns `("", false)`. |

### myunicode

The classification functions return false for negative runes and runes at or above `0x80`. The case conversion functions return those runes unchanged.

| Function | Standard counterpart | Intended contract |
| --- | --- | --- |
| `IsDigit` | `unicode.IsDigit` | Specialized to ASCII. |
| `IsLetter` | `unicode.IsLetter` | Specialized to ASCII. |
| `IsSpace` | `unicode.IsSpace` | Specialized to ASCII. |
| `IsUpper` | `unicode.IsUpper` | Specialized to ASCII. |
| `IsLower` | `unicode.IsLower` | Specialized to ASCII. |
| `IsControl` | `unicode.IsControl` | Specialized to ASCII. |
| `ToUpper` | `unicode.ToUpper` | Specialized to ASCII. |
| `ToLower` | `unicode.ToLower` | Specialized to ASCII. |
| `IsPunct` | `unicode.IsPunct` | Different even within ASCII. Includes every printable ASCII character except letters, digits, and space. For example, `myunicode.IsPunct('+')` is true and `unicode.IsPunct('+')` is false. |

### myutf8

| Function | Standard counterpart | Intended contract |
| --- | --- | --- |
| `ValidRune` | `unicode/utf8.ValidRune` | Same |
| `RuneLen` | `unicode/utf8.RuneLen` | Same |
| `EncodeRune` | `unicode/utf8.EncodeRune` | Different return signature. Uses the same encoding, including U+FFFD for invalid runes. A short buffer returns `(0, false)` and leaves the buffer untouched. |
| `AppendRune` | `unicode/utf8.AppendRune` | Same |

## Run the tests

Use Go 1.21 or newer. The tests use the standard library `maps` and `slices` packages.

From the `goprimer` directory, initialize the module once if `go.mod` is absent. The module name matches the package imports used in the source and tests.

```sh
go mod init goprimer
```

Run all tests, run one package's tests, or report coverage across all packages.

```sh
go test ./...
go test ./mystrings
go test -cover ./...
```
