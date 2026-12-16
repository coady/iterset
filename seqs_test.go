package iterset

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
)

func ExampleEqual() {
	k := Seq("b", "a", "b")
	fmt.Println(Equal(k, k), Equal(k, Seq("a")))
	fmt.Println(Equal(k, []string{"a", "b"}), Equal(k, []string{}))
	fmt.Println(Equal(k, []string{"a", "b", "a", "b"}), Equal(k, []string{"a", "b", "c", "c"}))
	// Output:
	// true false
	// true false
	// true false
}

func ExampleEqualCounts() {
	k := Seq("b", "a", "b")
	fmt.Println(EqualCounts(k, k), EqualCounts(k, Seq[string]()))
	fmt.Println(EqualCounts(k, []string{"a", "b", "b"}), EqualCounts(k, []string{"a", "a", "b"}))
	fmt.Println(EqualCounts(k, []string{"a", "b", "b", "a"}), EqualCounts(k, []string{}))
	// Output:
	// true false
	// true false
	// false false
}

func ExampleSubsetOf() {
	s1 := Seq("a")
	s2 := []string{"a", "b"}
	fmt.Println(SubsetOf(s1, s2), SubsetOf(slices.Values(s2), s1))
	fmt.Println(SubsetOf(slices.Values(s2), slices.Collect(s1)))
	// Output:
	// true false
	// false
}

func ExampleIntersects() {
	k := Seq("a")
	s1 := []string{"b"}
	s2 := Seq("b", "a")
	fmt.Println(Intersects(k, s1), Intersects(k, s2), Intersects(s2, s1))
	// Output: false true true
}

func ExampleIntersection() {
	s1 := Seq("a", "b", "d", "b")
	s2 := []string{"a", "a", "b", "b", "c"}
	fmt.Println(slices.Collect(Intersection(s1, slices.Values(s2))))
	fmt.Println(slices.Collect(Intersection(s1, s2)))
	// Output:
	// [a b b]
	// [a b b]
}

func ExampleDifference() {
	s1 := Seq("a", "b")
	s2 := []string{"b", "c"}
	fmt.Println(slices.Collect(Difference(s1, s2)))
	fmt.Println(slices.Collect(Difference(s1, slices.Values(s2))))
	// Output:
	// [a]
	// [a]
}

func ExampleUnique() {
	k := Seq("b", "a", "b")
	fmt.Println(slices.Collect(Unique(k)))
	// Output: [b a]
}

func ExampleUniqueBy() {
	for key, value := range UniqueBy([]string{"B", "a", "b"}, strings.ToLower) {
		fmt.Println(key, value)
	}
	// Output:
	// b B
	// a a
}

func ExampleCompact() {
	k := Seq("b", "b", "a", "a", "b")
	for key, count := range Compact(k) {
		fmt.Println(key, count)
	}
	// Output:
	// b 2
	// a 2
	// b 1
}

func ExampleCompactBy() {
	k := Seq("B", "b", "A", "a", "b")
	for key, values := range CompactBy(k, strings.ToLower) {
		fmt.Println(key, values)
	}
	// Output:
	// b [B b]
	// a [A a]
	// b [b]
}

func ExampleCompareValues() {
	c := CompareValues(Index(Seq("c", "b", "a")))
	fmt.Println(slices.SortedFunc(Seq("a", "b"), c))
	// Output: [b a]
}

func ExampleSorted() {
	fmt.Println(Sorted(Index(Seq("b", "a", "b"))))
	// Output: [b a]
}

func ExampleMin() {
	s := Min(maps.All(map[string]int{"a": 2, "b": 1, "c": 1}))
	slices.Sort(s)
	fmt.Println(s)
	// Output: [b c]
}

func ExampleMax() {
	s := Max(maps.All(map[string]int{"a": 2, "b": 2, "c": 1}))
	slices.Sort(s)
	fmt.Println(s)
	// Output: [a b]
}

func ExampleIsEmpty() {
	s := Seq[int]()
	fmt.Println(IsEmpty(s))
	// Output: true
}

func ExampleSize() {
	s := Seq(0, 0, 0)
	fmt.Println(Size(s))
	// Output: 3
}

func ExampleSeq() {
	fmt.Println(slices.Collect(Seq("b", "a", "b")))
	// Output: [b a b]
}

func ExampleKeys() {
	s := slices.All([]string{"a", "b", "c"})
	fmt.Println(slices.Collect(Keys(s)))
	// Output: [0 1 2]
}

func ExampleSortedUnion() {
	s1, s2 := Seq("b", "c"), Seq("a", "b", "d")
	fmt.Println(slices.Collect(SortedUnion(s1, s2)))
	// Output: [a b b c d]
}

func ExampleSortedIntersection() {
	s1, s2 := Seq("b", "c", "d", "d"), Seq("a", "b", "d")
	fmt.Println(slices.Collect(SortedIntersection(s1, s2)))
	// Output: [b d]
}

func ExampleSortedDifference() {
	s1, s2 := Seq("b", "b", "c"), Seq("a", "b", "d")
	fmt.Println(slices.Collect(SortedDifference(s1, s2)))
	// Output: [b c]
}

func ExampleGoIter() {
	s := Seq("a", "b", "c")
	fmt.Println(slices.Collect(GoIter(context.Background(), s, 0)))
	// Output: [a b c]
}
