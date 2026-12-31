# Changelog
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## Unreleased
### Changed
* Go >=1.26 required
* `Set` is a type instead of aliased constructor `Of`
* `Collect{Default}` distinguishes value type
* `{Symmetric}Difference` and `Intersection` return a map
* `IntersectionWith` restricts input
* `ReverseDifference` renamed `Absent`
* Generic methods accept `Set`
* Binary map methods optimize for sizes

### Added
* `Present` replaces `Intersection` sequence
* `Seq`
* `Clone`

## [0.7.0](https://github.com/coady/iterset/releases/tag/v0.7.0) - 2026-11-11
### Changed
* `Add` replaced by unary `Insert`
* `Delete` is unary
* `Intersect{Count}` renamed `Intersection{Count}`
* `Keep` renamed `IntersectionWith`
* `Remove` renamed `DifferenceWith`
* `SortedIntersect` renamed `SortedIntersection`
* `IsDisjoint` replaced by `Intersects` (inverted)
* `IsSubset` renamed `SubsetOf`
* `IsSuperset` renamed `ContainsAll`
* `Union`, `Intersection`, and `Difference` are binary
* Binary methods accept maps in Go >=1.27

### Added
* `DeleteFunc`
* `Of` as an alias for `Set`
* `UnionWith`
* `SymmetricDifferenceWith`

## [0.6.0](https://github.com/coady/iterset/releases/tag/v0.6.0) - 2026-08-21
### Changed
* Go >=1.25 required
* `GoIter` accepts context parameter
* `Sorted*` functions and intersection support multisets
* Iteration optimized for slices

### Added
* Generic methods in Go >=1.27
* `IntersectCount`
* `Keep`

## [0.5.0](https://github.com/coady/iterset/releases/tag/v0.5.0) - 2025-09-19
### Added
* `Group`
* `Reduce`
* `Overlap`
* `CompareValues`

### Changed
* `Contains` and `Missing` are unary

## [0.4.0](https://github.com/coady/iterset/releases/tag/v0.4.0) - 2025-04-26
### Added
* `Equal` and `EqualCounts`
* `IsEmpty`, `Size`, and `Keys`
* `IsDisjoint`
* `SortedUnion`, `SortedIntersect`, and `SortedDifference`
* `GoIter`

### Changed
* `Toggle` values
* `Min` and `Max` support sequences
* Multi-use iterators
* Functions optimized for shorter sequences

## [0.3.0](https://github.com/coady/iterset/releases/tag/v0.3.0) - 2025-01-26
### Added
* `Intersect` function
* `UniqueBy`
* `Compact` and `CompactBy`
* `Remove` and `Toggle`
* `Min` and `Max`

### Removed
* `Get` 
* `Missing`

## [0.2.0](https://github.com/coady/iterset/releases/tag/v0.2.0) - 2024-12-06
### Added
* `Equal` and `IsSubset`
* `Collect` and `Insert`
* `Union` and `SymmetricDifference`
* `Memoize`

### Changed
* `Difference` renamed `ReverseDifference`

## [0.1.0](https://github.com/coady/iterset/releases/tag/v0.1.0) - 2024-11-15
