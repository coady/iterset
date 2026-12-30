//go:build go1.27

package iterset

import (
	"iter"
	"maps"
	"slices"
)

// Difference returns a map of key-value pairs which are not present in the keys.
//
// Related:
//   - [MapSet.DifferenceWith] to modify in-place
//   - [MapSet.Absent] to retain sequence order
//   - [Difference] if the receiver was not a map
//
// Performance:
//   - time: O(m+k) if seq
//   - time: O(m) if map
//   - space: O(m)
func (m MapSet[K, V]) Difference[S iter.Seq[K] | MapSet[K, V] | MapSet[K, struct{}]](keys S) (s MapSet[K, V]) {
	switch keys := any(keys).(type) {
	case iter.Seq[K]:
		s = m.clone()
		s.differenceWith(keys)
	case MapSet[K, V]:
		s = m.differenceMap(keys)
	case Set[K]:
		s = m.differenceMap(keys)
	}
	return s
}

func (m MapSet[K, V]) differenceMap[V2 any](keys MapSet[K, V2]) MapSet[K, V] {
	if len(m) >= len(keys)*2 {
		s := m.clone()
		s.differenceWithMap(keys)
		return s
	}
	s := make(MapSet[K, V], len(m))
	for key, value := range m {
		if !keys.Contains(key) {
			s[key] = value
		}
	}
	return s
}

// DifferenceWith removes keys present in keys.
// Use [maps.Keys] on maps with a different value type.
//
// Related:
//   - [MapSet.Difference] to not modify in-place
//
// Performance:
//   - time: O(k) if seq
//   - time: O(min(m, k)) if map
func (m MapSet[K, V]) DifferenceWith[S iter.Seq[K] | MapSet[K, V] | MapSet[K, struct{}]](keys S) {
	switch keys := any(keys).(type) {
	case iter.Seq[K]:
		m.differenceWith(keys)
	case MapSet[K, V]:
		m.differenceWithMap(keys)
	case Set[K]:
		m.differenceWithMap(keys)
	}
}

func (m MapSet[K, V]) differenceWithMap[V2 any](keys MapSet[K, V2]) {
	if len(m) < len(keys) {
		m.DeleteFunc(keys.Contains)
	} else {
		m.differenceWith(maps.Keys(keys))
	}
}

// Equal returns whether the key sets are equivalent.
//
// Related:
//   - [maps.Equal] to compare values
//   - [maps.EqualFunc] for two maps with different value types
//
// Performance:
//   - time: O(k) if seq or slice
//   - time: O(min(m, k)) if map
//   - space: O(min(m, k)) if seq or slice
func (m MapSet[K, V]) Equal[S iter.Seq[K] | []K | MapSet[K, V] | MapSet[K, struct{}]](keys S) bool {
	var it iter.Seq[K]
	switch keys := any(keys).(type) {
	case iter.Seq[K]:
		it = keys
	case []K:
		if len(m) > len(keys) {
			return false
		}
		it = slices.Values(keys)
	case MapSet[K, V]:
		return maps.EqualFunc(m, keys, func(V, V) bool { return true })
	case Set[K]:
		return maps.EqualFunc(m, keys, func(V, struct{}) bool { return true })
	}
	return m.equal(it)
}

// Intersection returns a map of key-value pairs which are present in both.
// Use [maps.Keys] on maps with a different value type.
//
// Related:
//   - [MapSet.IntersectionWith] to modify in-place
//   - [MapSet.Present] to retain sequence order
//
// Performance:
//   - time: O(k) if seq
//   - time: O(min(m, k)) if map
func (m MapSet[K, V]) Intersection[S iter.Seq[K] | MapSet[K, V] | MapSet[K, struct{}]](keys S) MapSet[K, V] {
	var it iter.Seq[K]
	switch keys := any(keys).(type) {
	case iter.Seq[K]:
		it = keys
	case MapSet[K, V]:
		return m.intersectionMap(keys)
	case Set[K]:
		return m.intersectionMap(keys)
	}
	return m.intersection(it)
}

func (m MapSet[K, V]) intersectionMap[V2 any](keys MapSet[K, V2]) MapSet[K, V] {
	if len(m) < len(keys) {
		s := MapSet[K, V]{}
		for key, value := range m {
			if keys.Contains(key) {
				s[key] = value
			}
		}
		return s
	}
	return m.intersection(maps.Keys(keys))
}

// IntersectionWith keeps only the keys present in both.
// Receiver values are retained.
//
// Related:
//   - [MapSet.Intersection] to not modify in-place
//
// Performance:
//   - time: O(m)
func (m MapSet[K, V]) IntersectionWith[V2 any](keys map[K]V2) {
	intersectionWith(m, keys)
}

// Intersects reports whether any key is present.
// Use [maps.Keys] on maps with a different value type.
//
// Performance:
//   - time: O(k) if seq
//   - time: O(min(m, k)) if map
func (m MapSet[K, V]) Intersects[S iter.Seq[K] | MapSet[K, V] | MapSet[K, struct{}]](keys S) bool {
	var it iter.Seq[K]
	switch keys := any(keys).(type) {
	case iter.Seq[K]:
		it = keys
	case MapSet[K, V]:
		return m.intersectsMap(keys)
	case Set[K]:
		return m.intersectsMap(keys)
	}
	return len(m) > 0 && !allFunc(it, m.Missing)
}

func (m MapSet[K, V]) intersectsMap[V2 any](keys MapSet[K, V2]) bool {
	if len(m) < len(keys) {
		return !allFunc(maps.Keys(m), keys.Missing)
	}
	return !allFunc(maps.Keys(keys), m.Missing)
}

// SymmetricDifference returns keys which are not in both.
// Use [maps.Keys] for maps with different value types.
//
// Related:
//   - [MapSet.SymmetricDifferenceWith] to modify in-place
//
// Performance:
//   - time: O(m+k)
//   - space: O(m+k)
func (m MapSet[K, V]) SymmetricDifference[S iter.Seq[K] | iter.Seq2[K, V] | MapSet[K, V]](keys S) (s MapSet[K, V]) {
	switch keys := any(keys).(type) {
	case iter.Seq[K]:
		var value V
		s = CollectDefault(keys, value)
	case iter.Seq2[K, V]:
		s = maps.Collect(keys)
	case MapSet[K, V]:
		if len(m) > len(keys) {
			s, m = m.clone(), keys
		} else {
			s = keys.clone()
		}
	}
	s.SymmetricDifferenceWith(m)
	return s
}

// Union merges keys with inserts.
// Duplicate keys overwrite values.
//
// Related:
//   - [MapSet.UnionWith] to modify in-place
//   - [SortedUnion] for sorted sequences
//
// Performance:
//   - time: Θ(m+k)
//   - space: Ω(max(m, k))..O(m+k)
func (m MapSet[K, V]) Union[S iter.Seq[K] | iter.Seq2[K, V] | MapSet[K, V]](keys S) MapSet[K, V] {
	s, ok := any(keys).(MapSet[K, V])
	if ok && len(m) < len(s) {
		s := s.clone()
		for key, value := range m {
			if !s.Contains(key) {
				s[key] = value
			}
		}
		return s
	}
	m = m.clone()
	m.UnionWith(keys)
	return m
}

// UnionWith merges keys with inserts.
// Duplicate keys overwrite values.
//
// Related:
//   - [MapSet.Union] to not modify in-place
//   - [maps.Insert] for an iter.Seq2
//   - [maps.Copy] for a map
//
// Performance:
//   - time: O(k)
func (m MapSet[K, V]) UnionWith[S iter.Seq[K] | iter.Seq2[K, V] | MapSet[K, V]](keys S) {
	switch keys := any(keys).(type) {
	case iter.Seq[K]:
		for key := range keys {
			m.Insert(key)
		}
	case iter.Seq2[K, V]:
		maps.Insert(m, keys)
	case MapSet[K, V]:
		maps.Copy(m, keys)
	}
}

// IntersectionCount returns the number of keys present in both.
// Use [maps.Keys] on maps with a different value type.
// Sequences count duplicate keys.
//
// Related:
//   - [MapSet.Overlap] for distinct count from a sequence
//
// Performance:
//   - time: O(k) if seq
//   - time: O(min(m, k)) if map
func (m MapSet[K, V]) IntersectionCount[S iter.Seq[K] | MapSet[K, V] | MapSet[K, struct{}]](keys S) int {
	var it iter.Seq[K]
	switch keys := any(keys).(type) {
	case iter.Seq[K]:
		it = keys
	case MapSet[K, V]:
		return m.intersectionCountMap(keys)
	case Set[K]:
		return m.intersectionCountMap(keys)
	}
	return m.intersectionCount(it)
}

func (m MapSet[K, V]) intersectionCountMap[V2 any](keys MapSet[K, V2]) int {
	if len(m) < len(keys) {
		return keys.intersectionCount(maps.Keys(m))
	}
	return m.intersectionCount(maps.Keys(keys))
}

// Overlap returns the sizes of the intersection and differences:
// left only, both, right only.
// Use [maps.Keys] on maps with a different value type.
//
// Similarity measures:
//   - overlap coefficient: both / (min(left, right) + both)
//   - Jaccard index: both / (left + both + right)
//
// Related:
//   - [MapSet.IntersectionCount] for just the intersection size
//
// Performance:
//   - time: Θ(k) if seq
//   - time: O(min(m, k)) if map
//   - space: Θ(k) if seq
func (m MapSet[K, V]) Overlap[S iter.Seq[K] | MapSet[K, V] | MapSet[K, struct{}]](keys S) (left, both, right int) {
	switch keys := any(keys).(type) {
	case iter.Seq[K]:
		_, both, right = m.overlap(keys)
	case MapSet[K, V]:
		both = m.IntersectionCount(keys)
		right = len(keys) - both
	case Set[K]:
		both = m.IntersectionCount(keys)
		right = len(keys) - both
	}
	return len(m) - both, both, right
}

// SubsetOf returns whether every map key is present in keys.
//
// Related:
//   - [MapSet.ContainsAll] for the other polarity (better when the argument is a sequence)
//   - [SubsetOf] if the receiver was not a map
//
// Performance:
//   - time: O(k) if seq or slice
//   - time: O(min(m, k)) if map
//   - space: O(min(m, k)) if seq or slice
func (m MapSet[K, V]) SubsetOf[S iter.Seq[K] | []K | MapSet[K, V] | MapSet[K, struct{}]](keys S) bool {
	var it iter.Seq[K]
	switch keys := any(keys).(type) {
	case iter.Seq[K]:
		it = keys
	case []K:
		if len(m) > len(keys) {
			return false
		}
		it = slices.Values(keys)
	case MapSet[K, V]:
		return len(m) <= len(keys) && keys.ContainsAll(maps.Keys(m))
	case Set[K]:
		return len(m) <= len(keys) && keys.ContainsAll(maps.Keys(m))
	}
	return m.subsetOf(it)
}
