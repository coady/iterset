package iterset

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Update a slice by removing common adapted keys.
func Example_difference() {
	values := []string{"A", "B", "C"}
	keys := []string{"d", "c", "b"}

	// With no sets.
	m := map[string]bool{}
	for _, value := range values {
		m[strings.ToLower(value)] = true
	}
	keys = slices.DeleteFunc(keys, func(key string) bool { return m[key] })
	fmt.Println(keys)

	// A typical `mapset` would have minimal impact on readability.
	s := Set[string]{}
	for _, value := range values {
		s.Insert(strings.ToLower(value))
	}
	keys = slices.DeleteFunc(keys, s.Contains)
	fmt.Println(keys)

	// Whereas `iterset` can in-line the set construction.
	v := IndexBy(values, strings.ToLower)
	keys = slices.DeleteFunc(keys, v.Contains)
	fmt.Println(keys)
	// Output:
	// [d]
	// [d]
	// [d]
}

// Intersection of a map with a slice of keys, retaining original order.
func Example_intersection() {
	data := map[string]int{"a": 0, "b": 1, "c": 2}
	keys := []string{"d", "c", "b"}

	// With no sets.
	for _, key := range keys {
		value, ok := data[key]
		if ok {
			fmt.Println(key, value)
		}
	}

	// A typical `mapset` would copy `data`, and have no impact on readability.
	s := Collect(maps.Keys(data))
	for _, key := range keys {
		if s.Contains(key) {
			fmt.Println(key, data[key])
		}
	}

	// Using an intersect method would also copy `keys`, and lose ordering.
	// Whereas `iterset` methods have in-lined logic with zero copying and lazy iteration.
	for key := range Cast(data).Present(slices.Values(keys)) {
		fmt.Println(key, data[key])
	}
	// Output:
	// c 2
	// b 1
	// c 2
	// b 1
	// c 2
	// b 1
}

// Does one slice contain all elements of another?
func Example_superset() {
	left, right := []string{"a", "b", "c"}, []string{"b", "c", "d"}

	// With no sets.
	m := map[string]bool{}
	for _, c := range left {
		m[c] = true
	}
	containsAll := true
	for _, c := range right {
		if !m[c] {
			containsAll = false
			break
		}
	}
	fmt.Println(containsAll)
	// Or in functional style.
	fmt.Println(!slices.ContainsFunc(right, func(c string) bool { return !m[c] }))

	// A typical `mapset` would copy both slices, which makes early exits irrelevant.
	// Or it only solves half the problem.
	s := Of(left...)
	fmt.Println(!slices.ContainsFunc(right, func(c string) bool { return !s.Contains(c) }))

	// Whereas `iterset` methods have in-lined logic with minimal copying and early exits.
	fmt.Println(Of(left...).ContainsAll(slices.Values(right)))
	// Output:
	// false
	// false
	// false
	// false
}

// Remove duplicates, retaining original order.
func Example_unique() {
	values := []string{"a", "b", "a"}

	// With no sets.
	m := map[string]bool{}
	keys := []string{}
	for _, c := range values {
		if !m[c] {
			keys = append(keys, c)
		}
		m[c] = true
	}
	fmt.Println(keys)

	// A typical `mapset` would either have no impact on readability, or lose ordering.
	s := Set[string]{}
	keys = []string{}
	for _, c := range values {
		if !s.Contains(c) {
			keys = append(keys, c)
		}
		s.Insert(c)
	}
	fmt.Println(keys)

	// Whereas `iterset` has this built-in with lazy iteration.
	for c := range Unique(slices.Values(values)) {
		fmt.Println(c)
	}

	// What if a `set` is still needed, in addition to ordering.
	idx := Index(slices.Values(values))
	fmt.Println(idx)
	fmt.Println(Sorted(idx)) // keys sorted by value
	// Output:
	// [a b]
	// [a b]
	// a
	// b
	// map[a:0 b:1]
	// [a b]
}

func ExampleCollect() {
	k := Seq("b", "a", "b")
	fmt.Println(Collect(k))
	// Output: map[a:{} b:{}]
}

func ExampleOf() {
	fmt.Println(Of("b", "a", "b"))
	// Output: map[a:{} b:{}]
}

func ExampleMapSet_Clone() {
	var s Set[string]
	s = s.Clone()
	fmt.Println(s, s == nil)
	// Output: map[] false
}

func ExampleMapSet_Contains() {
	s := Of("b", "a", "b")
	fmt.Println(s.Contains("a"), s.Contains("c"))
	// Output: true false
}

func ExampleMapSet_Delete() {
	s := Of("a", "b")
	fmt.Println(s.Delete("b"), s.Delete("c"), len(s))
	// Output: true false 1
}

func ExampleMapSet_DeleteFunc() {
	s := Of("a", "b", "c")
	fmt.Println(s.DeleteFunc(func(k string) bool { return k > "a" }), len(s))
	// Output: true 1
}

func ExampleMapSet_Insert() {
	s := Of("a", "b")
	fmt.Println(s.Insert("b"), s.Insert("c"), len(s))
	// Output: false true 3
}

func ExampleMapSet_IntersectionWith() {
	s := Of("a", "b", "c")
	s.IntersectionWith(Of("b", "c", "d"))
	fmt.Println(s)
	s.IntersectionWith(Set[string]{})
	fmt.Println(s)
	// Output:
	// map[b:{} c:{}]
	// map[]
}

func ExampleMapSet_Missing() {
	s := Of("b", "a", "b")
	fmt.Println(slices.DeleteFunc([]string{"a", "c"}, s.Missing))
	// Output: [a]
}

func ExampleMapSet_SymmetricDifferenceWith() {
	m := MapSet[string, int]{"a": 0, "b": 1}
	m.SymmetricDifferenceWith(MapSet[string, int]{"b": 2, "c": 3})
	fmt.Println(m)
	// Output: map[a:0 c:3]
}

func ExampleCast() {
	m := map[string]bool{}
	Cast(m).Insert("a")
	fmt.Println(m)
	// equivalent to
	type aSet = MapSet[string, bool]
	aSet(m).Insert("a")
	aSet.Insert(m, "a'")
	// Output: map[a:false]
}

func ExampleCollectDefault() {
	k := Seq("b", "a", "b")
	fmt.Println(CollectDefault(k, true))
	// Output: map[a:true b:true]
}

func ExampleCount() {
	fmt.Println(Count(Seq("b", "a", "b")))
	// Output: map[a:1 b:2]
}

func ExampleGroup() {
	seq := func(yield func(string, int) bool) {
		_ = yield("a", 1) && yield("b", 2) && yield("a", 3)
	}
	fmt.Println(Group(seq))
	// Output: map[a:[1 3] b:[2]]
}

func ExampleGroupBy() {
	fmt.Println(GroupBy([]string{"B", "a", "b"}, strings.ToLower))
	// Output: map[a:[a] b:[B b]]
}

func ExampleIndex() {
	fmt.Println(Index(Seq("b", "a", "b")))
	// Output: map[a:1 b:0]
}

func ExampleIndexBy() {
	fmt.Println(IndexBy([]string{"B", "a", "b"}, strings.ToLower))
	// Output: map[a:a b:b]
}

func ExampleMemoize() {
	fmt.Println(Memoize([]string{"b", "a", "b"}, strings.ToUpper))
	// Output: map[a:A b:B]
}

func ExampleReduce() {
	seq := func(yield func(string, int) bool) {
		_ = yield("a", 1) && yield("b", 2) && yield("a", 3)
	}
	fmt.Println(Reduce(seq, func(i, j int) int { return i + j }))
	// Output: map[a:4 b:2]
}

func ExampleMapSet_Absent() {
	k := Seq("b", "c")
	fmt.Println(slices.Collect(Of("a", "b").Absent(k)))
	// Output: [c]
}

func ExampleMapSet_ContainsAll() {
	k := Seq("b", "a", "b")
	fmt.Println(Of("a", "b").ContainsAll(k), Of("a").ContainsAll(k))
	// Output: true false
}

func ExampleMapSet_Present() {
	k := Seq("b", "c")
	fmt.Println(slices.Collect(Of("a", "b").Present(k)))
	// Output: [b]
}

func ExampleMapSet_Toggle() {
	s := Of("a", "b")
	s.Toggle(Seq("b", "b"), struct{}{})
	fmt.Println(s)
	// Output: map[a:{} b:{}]
}
