[![build](https://github.com/coady/iterset/actions/workflows/build.yml/badge.svg)](https://github.com/coady/iterset/actions/workflows/build.yml)
[![codecov](https://codecov.io/gh/coady/iterset/branch/main/graph/badge.svg)](https://codecov.io/gh/coady/iterset/)
[![CodeQL](https://github.com/coady/iterset/actions/workflows/github-code-scanning/codeql/badge.svg)](https://github.com/coady/iterset/actions/workflows/github-code-scanning/codeql)
[![go ref](https://pkg.go.dev/badge/github.com/coady/iterset.svg)](https://pkg.go.dev/github.com/coady/iterset)

# iterset
A [set](https://en.wikipedia.org/wiki/Set_(abstract_data_type)) library based on maps and [iterators](https://pkg.go.dev/iter). A set type is not necessary to have set operations.

There are many `mapset` implementations available, but they restrict the values to `struct{}` or `bool`. Although it seems like the right abstract data type, in practice it limits the usability.
* Maps must be copied even though they already support iteration and O(1) lookup.
* Map values are lost.
* Slices must be copied even if they would have only been iterated.
* Slice ordering is lost.
* Copying effectively means no early exits, e.g., in a subset check.

Even when sets are built-in, they realistically are a secondary type. It is common to retain data in maps and slices, calling set operations on the elements, and retaining ordering of slices.

So `iterset` is built around generic maps with `any` value type, so legacy `map[K]bool` code can migrate without rewriting values to `struct{}`. Inspired by [Python sets](https://docs.python.org/3/library/stdtypes.html#set-types-set-frozenset), its methods support iterators. This integrates well with functions in [maps](https://pkg.go.dev/maps) and [slices](https://pkg.go.dev/slices), and addresses the typical `mapset` issues.
* Maps can be casted instead of copied.
* Map values are kept without affecting set operations.
* Slices can be iterated using `slices.Values` without copying.
* Slice iterators retain ordering.
* Iterators are lazily evaluated, inherently supporting early exits.

## Compatibility
[collection/set](https://pkg.go.dev/golang.org/x/exp/collection/set) is accepted and published (`map[E]struct{}`). `iterset` provides a compatible interface where possible, while keeping:
* `map[K]V` with any value type (no copy)
* `iter.Seq{2}` as first-class input to set algebra (lazy evaluation)

Binary `Intersection` and `Difference` return iterators instead of a new set. Materialize with `Collect(Keys(...))` when a set is needed. `Union` and `SymmetricDifference` return a new map.

Map builtins and [maps](https://pkg.go.dev/maps) cover the rest of the standard surface: use `len`, `clear`, `maps.Clone`, and `maps.Keys` (or `range`) instead of `Len`, `Clear`, `Clone`, and `All`. `String` is also omitted; `fmt` prints the underlying map.

## Usage
### Types
* `MapSet` with `any` value
* `Set` alias with `struct{}` value

### Constructors
There are constructors for all common use cases.
* `Cast` a map
* `Collect{Default}` with default value
* `Of` from variadic args
* `Unique{By}` iterates keys in order
* `Compact{By}` iterates consecutive grouped keys
* `Index` retains original position
* `Count` stores key counts
* `IndexBy` stores values by key function
* `Group{By}` stores slices grouped by keys
* `Reduce` combines values grouped by keys
* `Memoize` caches function call

### Methods
Methods support iterators, compatible with `slices.Values` and `maps.Keys`. Implementations are asymptotically optimal, and exit early where relevant.
* `Equal`
* `ContainsAll`
* `SubsetOf`
* `Intersects`
* `Union{With}`
* `Intersection{Count,With}`
* `Difference{With}`
* `ReverseDifference`
* `SymmetricDifference{With}`
* `Toggle`

As of Go 1.27, generic methods also accept slices and maps when that adds value: better performance, or compatibility with the standard set interface. Slices and maps may exit early based on size; maps may use an asymptotically better algorithm.
* `Equal`
* `SubsetOf`
* `Intersects`
* `Intersection{Count,With}`
* `Difference{With}`
* `SymmetricDifference`
* `Union{With}`
* `Overlap`

### Functions
Some operations are also functions, to avoid making unnecessary maps. Note there is a trade-off between early exits versus iteration overhead. If one sequence is expected to be smaller, it is often faster to collect it into a map anyway. Slice parameters are also optimized where possible.
* `Equal{Counts}`
* `SubsetOf`
* `Intersects`
* `Intersection`
* `Difference`
* `Sorted{Union,Intersection,Difference}`

Includes general sequence utilities which complement the set operations. These are subject to change as [iter patterns](https://github.com/golang/go/issues/61898) progress.
* `IsEmpty`
* `Size`
* `Keys`
* `Sorted`
* `Min`
* `Max`
* `GoIter`

Iterators avoid eager collection and preserve early exits. They are only [single-use](https://pkg.go.dev/iter#hdr-Single_Use_Iterators) if their input was.

## Installation
No dependencies. Go >=1.25 required; at least the past two Go releases supported.

```console
go get github.com/coady/iterset
```

## Tests
100% code coverage.

```console
go test -cover
go test -bench=.
```
