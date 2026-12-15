//go:build go1.27

package iterset

import (
	"fmt"
	"maps"
	"slices"
	"testing"
)

func ExampleMapSet_Equal() {
	k := []string{"b", "a", "b"}
	fmt.Println(Of("a", "b").Equal(slices.Values(k)), Of("a").Equal(k))
	fmt.Println(Of("a").Equal([]string{}), Of("a").Equal(Of("a")))
	// Output:
	// true false
	// false true
}

func ExampleMapSet_SubsetOf() {
	k := []string{"b", "a", "b"}
	fmt.Println(Of("a").SubsetOf(slices.Values(k)), Of("a", "c").SubsetOf(k))
	fmt.Println(Of("a").SubsetOf(Of(k...)), Of("a").SubsetOf([]string{}))
	// Output:
	// true false
	// true false
}

func ExampleMapSet_Intersects() {
	k := []string{"b", "a", "b"}
	fmt.Println(Of("c").Intersects(slices.Values(k)), Of("a").Intersects(Of(k...)))
	// Output: false true
}

func ExampleMapSet_IntersectionWith() {
	s := Of("a", "b", "c")
	s.IntersectionWith(slices.Values([]string{"b", "c", "d"}))
	fmt.Println(s)
	s.IntersectionWith(Of("a"))
	fmt.Println(s)
	// Output:
	// map[b:{} c:{}]
	// map[]
}

func ExampleMapSet_Intersection() {
	m := MapSet[string, int]{"a": 0, "b": 1}
	s := slices.Values([]string{"b", "c", "d"})
	for key, value := range m.Intersection(s) {
		fmt.Println(key, value)
	}
	fmt.Println(maps.Collect(m.Intersection(Count(s))))
	fmt.Println(maps.Collect(Count(s).Intersection(m)))
	// Output:
	// b 1
	// map[b:1]
	// map[b:1]
}

func ExampleMapSet_IntersectionCount() {
	s, k := Of("a", "b"), []string{"b", "c", "d"}
	fmt.Println(s.IntersectionCount(slices.Values(k)), s.IntersectionCount(Of(k...)))
	// Output: 1 1
}

func ExampleMapSet_Difference() {
	s := Of("a", "b")
	k := []string{"b", "c"}
	fmt.Println(maps.Collect(s.Difference(slices.Values(k))))
	fmt.Println(maps.Collect(s.Difference(Of(k...))), maps.Collect(s.Difference(Set[string]{})))
	// Output:
	// map[a:{}]
	// map[a:{}] map[a:{} b:{}]
}

func ExampleMapSet_DifferenceWith() {
	s := Of("a", "b", "c")
	s.DifferenceWith(slices.Values([]string{"c", "d"}))
	fmt.Println(s)
	s.DifferenceWith(Of("b", "c"))
	fmt.Println(s)
	s.DifferenceWith(Of("a", "b"))
	fmt.Println(s)
	// Output:
	// map[a:{} b:{}]
	// map[a:{}]
	// map[]
}

func ExampleMapSet_SymmetricDifference() {
	m := MapSet[string, int]{"a": 0, "b": 1}
	fmt.Println(m.SymmetricDifference(MapSet[string, int]{"b": 2, "c": 3}))
	fmt.Println(m.SymmetricDifference(maps.All(map[string]int{"c": 4})))
	fmt.Println(m.SymmetricDifference(slices.Values([]string{"c"})))
	// Output:
	// map[a:0 c:3]
	// map[a:0 b:1 c:4]
	// map[a:0 b:1 c:0]
}

func ExampleMapSet_Union() {
	m := MapSet[string, int]{"a": 0, "b": 1}
	fmt.Println(m.Union(MapSet[string, int]{"b": 2, "c": 3}))
	fmt.Println(m.Union(maps.All(map[string]int{"c": 4})))
	fmt.Println(m.Union(slices.Values([]string{"c"})))
	// Output:
	// map[a:0 b:2 c:3]
	// map[a:0 b:1 c:4]
	// map[a:0 b:1 c:0]
}

func ExampleMapSet_UnionWith() {
	m := MapSet[string, int]{"a": 0, "b": 1}
	m.UnionWith(MapSet[string, int]{"b": 2, "c": 3})
	fmt.Println(m)
	m.UnionWith(maps.All(map[string]int{"c": 4}))
	fmt.Println(m)
	m.UnionWith(slices.Values([]string{"c"}))
	fmt.Println(m)
	// Output:
	// map[a:0 b:2 c:3]
	// map[a:0 b:2 c:4]
	// map[a:0 b:2 c:4]
}

func TestDifference(t *testing.T) {
	s := Of("a", "b")
	if s.SymmetricDifference(Set[string](nil)) == nil {
		t.Error("should not be nil")
	}
}

func ExampleMapSet_Overlap() {
	s, k := Of("a", "b", "c"), []string{"b", "c", "d"}
	fmt.Println(s.Overlap(slices.Values(k)))
	fmt.Println(s.Overlap(Of(k...)))
	// Output:
	// 1 2 1
	// 1 2 1
}
