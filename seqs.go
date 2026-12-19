package iterset

import (
	"cmp"
	"context"
	"iter"
	"maps"
	"slices"
)

type iterable[V any] interface {
	iter.Seq[V] | []V
}

func sequence[V any, I iterable[V]](it I) (seq iter.Seq[V]) {
	switch it := any(it).(type) {
	case iter.Seq[V]:
		seq = it
	case []V:
		seq = slices.Values(it)
	}
	return seq
}

func sized[K comparable, V, E any, I iterable[E]](it I) MapSet[K, V] {
	slc, ok := any(it).([]E)
	if ok {
		return make(MapSet[K, V], len(slc))
	}
	return MapSet[K, V]{}
}

func pull[V any, I iterable[V]](it I) (next func() (V, bool), stop func()) {
	switch it := any(it).(type) {
	case iter.Seq[V]:
		return iter.Pull(it)
	case []V:
		i := 0
		var zero V
		next = func() (V, bool) {
			if i >= len(it) {
				return zero, false
			}
			value := it[i]
			i += 1
			return value, true
		}
	}
	return next, func() {}
}

type zipSource struct {
	index int8 // which sequence the value is from
	empty bool // whether the other sequence is empty
}

func zip[K comparable, S iterable[K]](keys iter.Seq[K], seq S) iter.Seq2[K, zipSource] {
	source := zipSource{index: 1}
	return func(yield func(K, zipSource) bool) {
		next, stop := pull[K](seq)
		defer stop()
		for key := range keys {
			k, ok := next()
			if !yield(key, zipSource{empty: !ok}) || (ok && !yield(k, source)) {
				return
			}
		}
		source.empty = true
		for k, ok := next(); ok && yield(k, source); k, ok = next() {
		}
	}
}

// Equal returns whether the sets of keys are equal.
//
// Related:
//   - [MapSet.Equal] if either sequence was a map
//
// Performance:
//   - time: O(k)
//   - space: O(k)
func Equal[K comparable, S iter.Seq[K] | []K](keys iter.Seq[K], seq S) bool {
	sets := [3]Set[K]{sized[K, struct{}, K](seq), sized[K, struct{}, K](seq), {}}
	for key, source := range zip(keys, seq) {
		if !source.empty {
			sets[source.index].add(key)
		} else if len(sets[source.index]) > len(sets[1-source.index]) {
			return false
		} else if sets[1-source.index].Contains(key) {
			delete(sets[0], key)
			delete(sets[1], key)
			sets[2].add(key)
		} else if !sets[2].Contains(key) {
			return false
		}
	}
	return maps.Equal(sets[0], sets[1])
}

// EqualCounts returns whether the multisets of keys are equal.
//
// Related:
//   - [Equal] to ignore counts
//   - [Count] and [maps.Equal] if either sequence were counts
//
// Performance:
//   - time: O(k)
//   - space: O(k)
func EqualCounts[K comparable, S iter.Seq[K] | []K](keys iter.Seq[K], seq S) bool {
	m := sized[K, int, K](seq)
	switch seq := any(seq).(type) {
	case iter.Seq[K]:
		for key, source := range zip(keys, seq) {
			if source.empty {
				return false
			}
			m[key] += int(cmp.Or(source.index, -1))
			if m[key] == 0 {
				delete(m, key)
			}
		}
		return len(m) == 0
	case []K:
		count := 0
		for key := range keys {
			m[key] += 1
			count += 1
			if count > len(seq) {
				return false
			}
		}
		if count < len(seq) {
			return false
		}
		for _, key := range seq {
			m[key] -= 1
			if m[key] < 0 {
				return false
			}
		}
	}
	return true
}

// SubsetOf returns whether all keys are present in the sequence.
//
// Related:
//   - [MapSet.SubsetOf] if the keys were a map
//   - [MapSet.ContainsAll] if the sequence was a map
//
// Performance:
//   - time: O(k)
//   - space: O(k)
func SubsetOf[K comparable, S iter.Seq[K] | []K](keys iter.Seq[K], seq S) bool {
	return IsEmpty(Difference(keys, seq))
}

// Intersects reports whether any key is present in the sequence.
//
// Related:
//   - [MapSet.Intersects] if the sequence was a map
//
// Performance:
//   - time: O(k)
//   - space: O(k)
func Intersects[K comparable, S iter.Seq[K] | []K](keys iter.Seq[K], seq S) bool {
	return !IsEmpty(Intersection(keys, seq))
}

// Intersection returns the ordered keys which are present in both sequences.
// Duplicates are matched one-to-one.
//
// Related:
//   - [MapSet.Present] if the sequence was a map
//   - [SortedIntersection] if sequences are sorted
//
// Performance:
//   - time: O(k)
//   - space: O(k)
func Intersection[K comparable, S iter.Seq[K] | []K](keys iter.Seq[K], seq S) iter.Seq[K] {
	return func(yield func(K) bool) {
		counts := [2]MapSet[K, int]{{}, {}}
		for key, source := range zip(keys, seq) {
			m := counts[1-source.index]
			if m[key] > 0 {
				m[key] -= 1
				if m[key] == 0 {
					delete(m, key)
				}
				if !yield(key) {
					return
				}
			} else if !source.empty {
				counts[source.index][key] += 1
			} else if len(m) == 0 {
				return
			}
		}
	}
}

// Difference returns the ordered keys which are not present in the other sequence.
//
// Related:
//   - [MapSet.Absent] if the sequence was a map
//   - [SortedDifference] if sequences are sorted
//
// Performance:
//   - time: O(k)
//   - space: O(k)
func Difference[K comparable, S iter.Seq[K] | []K](keys iter.Seq[K], seq S) iter.Seq[K] {
	s := sized[K, struct{}, K](seq)
	return func(yield func(K) bool) {
		next, stop := pull[K](seq)
		defer stop()
		k, ok := next()
		for key := range keys {
			for ; ok && !s.Contains(key); k, ok = next() {
				s.add(k)
			}
			if !s.Contains(key) && !yield(key) {
				return
			}
		}
	}
}

// Unique returns keys in order without duplicates.
//
// Related:
//   - [Index] to return a map
//   - [Compact] if the keys are already grouped
//
// Performance:
//   - time: O(k)
//   - space: O(k)
func Unique[K comparable](keys iter.Seq[K]) iter.Seq[K] {
	return func(yield func(K) bool) {
		s := Set[K]{}
		keys(func(key K) bool { return !s.Insert(key) || yield(key) })
	}
}

// UniqueBy is like [Unique] but uses a key function to compare values.
// For values that compare equal, the first key-value pair is returned.
//
// Related:
//   - [IndexBy] to return a map
//   - [CompactBy] if the values are already grouped by key
//
// Performance:
//   - time: O(k)
//   - space: O(k)
func UniqueBy[K comparable, V any, S iter.Seq[V] | []V](values S, key func(V) K) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		s := sized[K, struct{}, V](values)
		for value := range sequence[V](values) {
			k := key(value)
			if s.Insert(k) && !yield(k, value) {
				return
			}
		}
	}
}

// Compact returns consecutive runs of deduplicated keys, with counts.
//
// Related:
//   - [Unique] to ignore adjacency
//   - [Count] to return a map
func Compact[K comparable](keys iter.Seq[K]) iter.Seq2[K, int] {
	return func(yield func(K, int) bool) {
		var current K
		count := 0
		for key := range keys {
			if count > 0 && key != current {
				if !yield(current, count) {
					return
				}
				count = 0
			}
			current = key
			count += 1
		}
		if count > 0 {
			yield(current, count)
		}
	}
}

// CompactBy is like [Compact] but uses a key function and collects all values.
//
// Related:
//   - [UniqueBy] to ignore adjacency
//   - [GroupBy] to return a map
func CompactBy[K comparable, V any](values iter.Seq[V], key func(V) K) iter.Seq2[K, []V] {
	return func(yield func(K, []V) bool) {
		var current K
		var group []V
		for value := range values {
			k := key(value)
			if group != nil && k != current {
				if !yield(current, group) {
					return
				}
				group = nil
			}
			current = k
			group = append(group, value)
		}
		if group != nil {
			yield(current, group)
		}
	}
}

// CompareValues returns a function which compares by value.
//
// Related:
//   - [Sorted] to sort by value
//   - [slices] functions with a custom [cmp.Compare]
func CompareValues[K comparable, V cmp.Ordered](m map[K]V) func(K, K) int {
	return func(a, b K) int { return cmp.Compare(m[a], m[b]) }
}

// Sorted returns keys ordered by corresponding value.
//
// Related:
//   - [Index] to retain original order
//   - [Count] to rank by frequency
//   - [slices.SortedFunc] with [CompareValues]
func Sorted[K comparable, V cmp.Ordered](m map[K]V) []K {
	return slices.SortedFunc(maps.Keys(m), CompareValues(m))
}

func minFunc[K any, V comparable](seq iter.Seq2[K, V], less func(V, V) bool) []K {
	keys := []K{}
	var current V
	for key, value := range seq {
		if len(keys) == 0 || less(value, current) {
			keys, current = []K{key}, value
		} else if value == current {
			keys = append(keys, key)
		}
	}
	return keys
}

// Min returns the key(s) with the minimum corresponding value.
// Will be empty only if the sequence is empty.
//
// Related:
//   - [Count] to rank by frequency
//   - [slices.MinFunc] with [CompareValues]
func Min[K any, V cmp.Ordered](seq iter.Seq2[K, V]) []K {
	return minFunc(seq, cmp.Less)
}

// Max returns the key(s) with the maximum corresponding value.
// Will be empty only if the sequence is empty.
//
// Related:
//   - [Count] to rank by frequency
//   - [slices.MaxFunc] with [CompareValues]
func Max[K any, V cmp.Ordered](seq iter.Seq2[K, V]) []K {
	return minFunc(seq, func(a, b V) bool { return cmp.Less(b, a) })
}

// IsEmpty returns whether a sequence yields no values.
// Iteration stops at the first value.
//
// Related:
//   - [Size] to count values
func IsEmpty[V any](seq iter.Seq[V]) bool {
	for range seq {
		return false
	}
	return true
}

// Size returns the number of values in a sequence.
// The sequence is fully consumed.
//
// Related:
//   - [IsEmpty] when only emptiness matters
func Size[V any](seq iter.Seq[V]) int {
	count := 0
	for range seq {
		count += 1
	}
	return count
}

// Seq returns a sequence from variadic values.
// Equivalent to [slices.Values].
//
// Related:
//   - [Of] to collect a set
func Seq[V any](values ...V) iter.Seq[V] {
	return slices.Values(values)
}

// Keys returns the keys from a sequence of pairs.
//
// Related:
//   - [maps.Keys] for a map
func Keys[K, V any](seq iter.Seq2[K, V]) iter.Seq[K] {
	return func(yield func(K) bool) {
		seq(func(key K, _ V) bool { return yield(key) })
	}
}

// SortedUnion returns the merged sorted keys.
// Duplicates are retained.
//
// Related:
//   - [Compact] to deduplicate
//
// Performance:
//   - time: O(k)
func SortedUnion[K cmp.Ordered, S iter.Seq[K] | []K](keys iter.Seq[K], seq S) iter.Seq[K] {
	return sortedUnionFunc(keys, seq, cmp.Compare)
}

func sortedUnionFunc[V any, S iterable[V]](
	keys iter.Seq[V], values S, compare func(V, V) int,
) iter.Seq[V] {
	return func(yield func(V) bool) {
		next, stop := pull[V](values)
		defer stop()
		value, ok := next()
		for key := range keys {
			for ok && compare(key, value) > 0 {
				if !yield(value) {
					return
				}
				value, ok = next()
			}
			if !yield(key) {
				return
			}
		}
		for ok && yield(value) {
			value, ok = next()
		}
	}
}

// SortedIntersection returns the intersection of sorted keys.
// Duplicates are matched one-to-one.
//
// Related:
//   - [Intersection] if sequences are unsorted
//
// Performance:
//   - time: O(k)
func SortedIntersection[K cmp.Ordered, S iter.Seq[K] | []K](keys iter.Seq[K], seq S) iter.Seq[K] {
	return Keys(sortedIntersectionFunc(keys, seq, cmp.Compare))
}

func sortedIntersectionFunc[K, V any, S iterable[V]](
	keys iter.Seq[K], values S, compare func(K, V) int,
) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		next, stop := pull[V](values)
		defer stop()
		value, ok := next()
		for key := range keys {
			for ok && compare(key, value) > 0 {
				value, ok = next()
			}
			if ok && compare(key, value) == 0 {
				if !yield(key, value) {
					return
				}
				value, ok = next()
			} else if !ok {
				return
			}
		}
	}
}

// SortedDifference returns the difference of sorted keys.
// Duplicates are matched one-to-one.
//
// Related:
//   - [Difference] if sequences are unsorted
//
// Performance:
//   - time: O(k)
func SortedDifference[K cmp.Ordered, S iter.Seq[K] | []K](keys iter.Seq[K], seq S) iter.Seq[K] {
	return sortedDifferenceFunc(keys, seq, cmp.Compare)
}

func sortedDifferenceFunc[K, V any, S iterable[V]](
	keys iter.Seq[K], values S, compare func(K, V) int,
) iter.Seq[K] {
	return func(yield func(K) bool) {
		next, stop := pull[V](values)
		defer stop()
		value, ok := next()
		for key := range keys {
			for ok && compare(key, value) > 0 {
				value, ok = next()
			}
			if ok && compare(key, value) == 0 {
				value, ok = next()
			} else if !yield(key) {
				return
			}
		}
	}
}

func goChan[V any](ctx context.Context, seq iter.Seq[V], size int) <-chan V {
	ch := make(chan V, size)
	go func() {
		defer close(ch)
		for value := range seq {
			if ctx.Err() != nil {
				return
			}
			select {
			case <-ctx.Done():
				return
			case ch <- value:
			}
		}
	}()
	return ch
}

// GoIter iterates the sequence in a background goroutine and channel.
// An unbuffered channel (size 0) is sufficient for parallelism,
// but channels introduce overhead. As always, benchmark first.
func GoIter[V any](ctx context.Context, seq iter.Seq[V], size int) iter.Seq[V] {
	return func(yield func(V) bool) {
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		for value := range goChan(ctx, seq, size) {
			if !yield(value) {
				return
			}
		}
	}
}
