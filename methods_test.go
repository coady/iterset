//go:build go1.27

package iterset

import (
	"fmt"
	"maps"
	"slices"
	"testing"
)

func Example() {
	data := map[string]int{"a": 0, "b": 1, "c": 2}
	keys := []string{"d", "c", "b"}

	// typical set library: two copies, drops values
	fmt.Println(Collect(maps.Keys(data)).Intersection(Of(keys...)))

	// iterset: no copies, retains values
	fmt.Println(Cast(data).Intersection(slices.Values(keys)))
	// Output:
	// map[b:{} c:{}]
	// map[b:1 c:2]
}

func ExampleMapSet_Difference() {
	s := Of("a", "b")
	k := []string{"b", "c"}
	fmt.Println(s.Difference(slices.Values(k)))
	fmt.Println(s.Difference(Of(k...)))
	fmt.Println(Index(slices.Values(k)).Difference(Set[string]{}))
	// Output:
	// map[a:{}]
	// map[a:{}]
	// map[b:0 c:1]
}

func ExampleMapSet_DifferenceWith() {
	s := Of("a", "b", "c")
	s.DifferenceWith(Seq("c", "d"))
	fmt.Println(s)
	s.DifferenceWith(Of("b", "c"))
	fmt.Println(s)
	s.DifferenceWith(Of("a", "b"))
	fmt.Println(s)
	m := MapSet[string, int]{"a": 0, "b": 1}
	m.DifferenceWith(Of("b", "c"))
	fmt.Println(m)
	// Output:
	// map[a:{} b:{}]
	// map[a:{}]
	// map[]
	// map[a:0]
}

func ExampleMapSet_Equal() {
	k := []string{"b", "a", "b"}
	fmt.Println(Of("a", "b").Equal(slices.Values(k)), Of("a").Equal(k))
	fmt.Println(Of("a").Equal([]string{}), Of("a").Equal(Of("a")))
	fmt.Println(MapSet[string, int]{"a": 0}.Equal(Of("a")))
	// Output:
	// true false
	// false true
	// true
}

func ExampleMapSet_Intersection() {
	m := MapSet[string, int]{"a": 0, "b": 1}
	s := Seq("b", "c", "d", "b")
	fmt.Println(m.Intersection(s))
	fmt.Println(m.Intersection(Count(s)))
	fmt.Println(Count(s).Intersection(m))
	fmt.Println(m.Intersection(Of("b", "c")))
	// Output:
	// map[b:1]
	// map[b:1]
	// map[b:2]
	// map[b:1]
}

func ExampleMapSet_Intersects() {
	k := []string{"b", "a", "b"}
	fmt.Println(Of("c").Intersects(slices.Values(k)), Of("a").Intersects(Of(k...)))
	fmt.Println(MapSet[string, int]{"a": 0, "b": 1, "c": 2}.Intersects(Of("c")))
	// Output:
	// false true
	// true
}

func ExampleMapSet_SymmetricDifference() {
	m := MapSet[string, int]{"a": 0, "b": 1}
	fmt.Println(m.SymmetricDifference(MapSet[string, int]{"b": 2, "c": 3}))
	fmt.Println(m.SymmetricDifference(MapSet[string, int]{"c": 3}))
	fmt.Println(m.SymmetricDifference(maps.All(map[string]int{"c": 4})))
	fmt.Println(m.SymmetricDifference(Seq("c")))
	// Output:
	// map[a:0 c:3]
	// map[a:0 b:1 c:3]
	// map[a:0 b:1 c:4]
	// map[a:0 b:1 c:0]
}

func ExampleMapSet_Union() {
	m := MapSet[string, int]{"a": 0, "b": 1}
	fmt.Println(m.Union(MapSet[string, int]{"b": 2, "c": 3, "d": 4}))
	fmt.Println(m.Union(maps.All(map[string]int{"c": 4})))
	fmt.Println(m.Union(Seq("c")))
	// Output:
	// map[a:0 b:2 c:3 d:4]
	// map[a:0 b:1 c:4]
	// map[a:0 b:1 c:0]
}

func ExampleMapSet_UnionWith() {
	m := MapSet[string, int]{"a": 0, "b": 1}
	m.UnionWith(MapSet[string, int]{"b": 2, "c": 3})
	fmt.Println(m)
	m.UnionWith(maps.All(map[string]int{"c": 4}))
	fmt.Println(m)
	m.UnionWith(Seq("c"))
	fmt.Println(m)
	// Output:
	// map[a:0 b:2 c:3]
	// map[a:0 b:2 c:4]
	// map[a:0 b:2 c:4]
}

func ExampleMapSet_IntersectionCount() {
	s, k := Of("a", "b"), []string{"b", "c", "d"}
	fmt.Println(s.IntersectionCount(slices.Values(k)), s.IntersectionCount(Of(k...)))
	fmt.Println(Count(slices.Values(k)).IntersectionCount(Of("b")))
	// Output:
	// 1 1
	// 1
}

func ExampleMapSet_Overlap() {
	s, k := Of("a", "b", "c"), []string{"b", "c", "d"}
	fmt.Println(s.Overlap(slices.Values(k)))
	fmt.Println(s.Overlap(Of(k...)))
	fmt.Println(Count(slices.Values(k)).Overlap(s))
	// Output:
	// 1 2 1
	// 1 2 1
	// 1 2 1
}

func ExampleMapSet_SubsetOf() {
	k := []string{"b", "a", "b"}
	fmt.Println(Of("a").SubsetOf(slices.Values(k)), Of("a", "c").SubsetOf(k))
	fmt.Println(Of("a").SubsetOf(Of(k...)), Of("a").SubsetOf([]string{}))
	fmt.Println(MapSet[string, int]{"a": 0}.SubsetOf(Of(k...)))
	// Output:
	// true false
	// true false
	// true
}

func TestDifference(t *testing.T) {
	var s Set[string]
	if s.SymmetricDifference(s) == nil {
		t.Error("should not be nil")
	}
}
