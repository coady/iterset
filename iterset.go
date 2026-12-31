// Package iterset provides set operations on maps and iterators.
package iterset

import (
	"iter"
	"maps"
)

func allFunc[V any](seq iter.Seq[V], f func(V) bool) bool {
	for value := range seq {
		if !f(value) {
			return false
		}
	}
	return true
}

// MapSet is a `map` extended with set methods.
//
// Set operations are key based; values are retained but otherwise ignored.
type MapSet[K comparable, V any] map[K]V

func (m MapSet[K, V]) add(key K) {
	var value V
	m[key] = value
}

func (m MapSet[K, V]) subsetOf(keys iter.Seq[K]) bool {
	s := Set[K]{}
	for key := range keys {
		if m.Contains(key) {
			s.add(key)
		}
		if len(m) == len(s) {
			break
		}
	}
	return len(m) == len(s)
}

func (m MapSet[K, V]) intersectionCount(keys iter.Seq[K]) int {
	if len(m) == 0 {
		return 0
	}
	count := 0
	for key := range keys {
		if m.Contains(key) {
			count += 1
		}
	}
	return count
}

func (m MapSet[K, V]) equal(keys iter.Seq[K]) bool {
	s := Set[K]{}
	superset := allFunc(keys, func(key K) bool {
		s.add(key)
		return m.Contains(key)
	})
	return superset && len(m) == len(s)
}

func (m MapSet[K, V]) intersection(keys iter.Seq[K]) MapSet[K, V] {
	s := MapSet[K, V]{}
	for key := range keys {
		value, ok := m[key]
		if ok {
			s[key] = value
		}
		if len(m) == len(s) {
			break
		}
	}
	return s
}

func intersectionWith[K comparable, V1, V2 any](m MapSet[K, V1], keys MapSet[K, V2]) {
	if len(keys) == 0 {
		clear(m)
	} else {
		m.DeleteFunc(keys.Missing)
	}
}

func (m MapSet[K, V]) differenceWith(keys iter.Seq[K]) {
	for key := range keys {
		delete(m, key)
		if len(m) == 0 {
			return
		}
	}
}

func (m MapSet[K, V]) overlap(keys iter.Seq[K]) (int, int, int) {
	inter, diff := Set[K]{}, Set[K]{}
	for key := range keys {
		if m.Contains(key) {
			inter.add(key)
		} else {
			diff.add(key)
		}
	}
	return len(m) - len(inter), len(inter), len(diff)
}

// [collection/set] interface

// Set is a [MapSet] with empty struct values.
// Compatible with the published collection/set type (`map[E]struct{}`).
type Set[K comparable] = MapSet[K, struct{}]

// Collect returns unique keys with an empty struct value.
//
// Related:
//   - [CollectDefault] for a different value type
func Collect[K comparable](keys iter.Seq[K]) Set[K] {
	return CollectDefault(keys, struct{}{})
}

// Of returns unique keys with an empty struct value.
//
// Related:
//   - [Collect] for an iter.Seq
func Of[K comparable](keys ...K) Set[K] {
	s := make(Set[K], len(keys))
	for _, key := range keys {
		s.add(key)
	}
	return s
}

// Clone returns a new non-nil map with the same keys and values.
//
// Related:
//   - [maps.Clone] to preserve a nil map
func (m MapSet[K, V]) Clone() MapSet[K, V] {
	if m == nil {
		return map[K]V{}
	}
	return maps.Clone(m)
}

// Contains returns whether the key is present.
//
// Related:
//   - [MapSet.ContainsAll] for multiple keys
func (m MapSet[K, V]) Contains(key K) bool {
	_, ok := m[key]
	return ok
}

// Delete removes the key.
// Returns whether the set changed.
//
// Related:
//   - [MapSet.DifferenceWith] for many keys
//   - [MapSet.DeleteFunc] for a predicate
func (m MapSet[K, V]) Delete(key K) bool {
	size := len(m)
	delete(m, key)
	return len(m) < size
}

// DeleteFunc deletes keys for which the predicate returns true.
// Returns whether the set changed.
//
// Related:
//   - [maps.DeleteFunc] for a key-value predicate
func (m MapSet[K, V]) DeleteFunc(del func(K) bool) bool {
	size := len(m)
	maps.DeleteFunc(m, func(key K, _ V) bool { return del(key) })
	return len(m) < size
}

// Insert adds the key with a zero value if it is not already present.
// Returns whether the set changed.
//
// Related:
//   - [Collect] to build a map from a sequence with a default value
//   - [maps.Insert] for an iter.Seq2
func (m MapSet[K, V]) Insert(key K) bool {
	if m.Contains(key) {
		return false
	}
	m.add(key)
	return true
}

// Missing returns whether the key is not present. ![MapSet.Contains] is preferred;
// Missing exists to pass as a function value, e.g. to [slices.DeleteFunc].
//
// Related:
//   - [MapSet.Intersects] for multiple keys
func (m MapSet[K, V]) Missing(key K) bool {
	_, ok := m[key]
	return !ok
}

// SymmetricDifferenceWith removes present keys and inserts missing keys with values.
//
// Related:
//   - [MapSet.Toggle] for a sequence
//   - [MapSet.SymmetricDifference] to not modify in-place
//
// Performance:
//   - time: O(k)
func (m MapSet[K, V]) SymmetricDifferenceWith(keys map[K]V) {
	for key, value := range keys {
		if !m.Delete(key) {
			m[key] = value
		}
	}
}

// additional constructors

// Cast returns a zero-copy [MapSet].
// Equivalent to `MapSet[K, V](m)` without having to specify concrete types.
//
// An instantiated type alias would have the same functionality.
// Methods can also be called as unbound functions: `MapSet[K, V].Method(m, ...)`.
func Cast[K comparable, V any](m map[K]V) MapSet[K, V] {
	return m
}

// CollectDefault returns unique keys with a default value.
// Equivalent to [Collect] when value is `struct{}{}`.
//
// Related:
//   - [maps.Collect] for an iter.Seq2
func CollectDefault[K comparable, V any](keys iter.Seq[K], value V) MapSet[K, V] {
	m := MapSet[K, V]{}
	for key := range keys {
		m[key] = value
	}
	return m
}

// Count returns unique keys with their counts.
//
// Related:
//   - [Compact] if the keys are already grouped
func Count[K comparable](keys iter.Seq[K]) MapSet[K, int] {
	m := MapSet[K, int]{}
	for key := range keys {
		m[key] += 1
	}
	return m
}

// Group returns values grouped by keys.
// Values for each key keep encounter order.
//
// Related:
//   - [GroupBy] for key function
func Group[K comparable, V any](seq iter.Seq2[K, V]) MapSet[K, []V] {
	m := MapSet[K, []V]{}
	for key, value := range seq {
		m[key] = append(m[key], value)
	}
	return m
}

// GroupBy returns values grouped by key function.
//
// Related:
//   - [IndexBy] to retain single value
//   - [CompactBy] if the values are already grouped by key
func GroupBy[K comparable, V any, S iter.Seq[V] | []V](values S, key func(V) K) MapSet[K, []V] {
	m := sized[K, []V, V](values)
	for value := range sequence[V](values) {
		k := key(value)
		m[k] = append(m[k], value)
	}
	return m
}

// Index returns unique keys with their first index position.
//
// Related:
//   - [Unique] to return an ordered sequence
//   - [Sorted] to restore original order
func Index[K comparable](keys iter.Seq[K]) MapSet[K, int] {
	m := MapSet[K, int]{}
	i := 0
	for key := range keys {
		if !m.Contains(key) {
			m[key] = i
		}
		i += 1
	}
	return m
}

// IndexBy returns values indexed by key function.
// If there are collisions, the last value remains.
//
// Related:
//   - [UniqueBy] to return an ordered sequence
//   - [GroupBy] to retain all values
func IndexBy[K comparable, V any, S iter.Seq[V] | []V](values S, key func(V) K) MapSet[K, V] {
	m := sized[K, V, V](values)
	for value := range sequence[V](values) {
		m[key(value)] = value
	}
	return m
}

// Memoize returns keys mapped to the result of calling f.
// Each distinct key is evaluated once; later duplicates reuse the stored value.
func Memoize[K comparable, V any, S iter.Seq[K] | []K](keys S, f func(K) V) MapSet[K, V] {
	m := sized[K, V, K](keys)
	for key := range sequence[K](keys) {
		if !m.Contains(key) {
			m[key] = f(key)
		}
	}
	return m
}

// Reduce combines values grouped by keys with binary function.
//
// Related:
//   - [Group] to collect into a slice
func Reduce[K comparable, V any](seq iter.Seq2[K, V], f func(V, V) V) MapSet[K, V] {
	m := MapSet[K, V]{}
	for key, value := range seq {
		v, ok := m[key]
		if ok {
			value = f(v, value)
		}
		m[key] = value
	}
	return m
}

// additional methods

// Absent returns the ordered keys which are not present in the map.
// Also known as the relative complement.
//
// Related:
//   - [MapSet.Difference] for reversed arguments
//   - [Difference] if the receiver was not a map
//
// Performance:
//   - time: O(k)
func (m MapSet[K, V]) Absent(keys iter.Seq[K]) iter.Seq[K] {
	if len(m) == 0 {
		return keys
	}
	return func(yield func(K) bool) {
		keys(func(key K) bool { return m.Contains(key) || yield(key) })
	}
}

// ContainsAll returns whether all keys are present.
//
// Related:
//   - [MapSet.SubsetOf] for a map with reversed arguments
//
// Performance:
//   - time: O(k)
func (m MapSet[K, V]) ContainsAll(keys iter.Seq[K]) bool {
	return allFunc(keys, m.Contains)
}

// Present returns the ordered keys which are present in the map.
// Also known as intersection.
//
// Related:
//   - [MapSet.Intersection] to collect a map of receiver pairs
//   - [Intersection] if neither input is a map
//
// Performance:
//   - time: O(k)
func (m MapSet[K, V]) Present(keys iter.Seq[K]) iter.Seq[K] {
	if len(m) == 0 {
		return func(func(K) bool) {}
	}
	return func(yield func(K) bool) {
		keys(func(key K) bool { return !m.Contains(key) || yield(key) })
	}
}

// Toggle removes present keys and inserts missing keys with value.
// Duplicate keys in the sequence are applied in order.
//
// Related:
//   - [MapSet.SymmetricDifferenceWith] for a map
func (m MapSet[K, V]) Toggle(keys iter.Seq[K], value V) {
	for key := range keys {
		if !m.Delete(key) {
			m[key] = value
		}
	}
}
