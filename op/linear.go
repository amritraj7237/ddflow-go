// Package op contains incremental operators over Z-sets.
//
// Linear operators (Map, Filter, FlatMap) are stateless: the output delta is the
// operator applied to the input delta. Non-linear operators (Join, Distinct,
// CountByKey, SumByKey) keep just enough state to turn an input delta into the
// exact output delta.
package op

import "github.com/amritraj7237/ddflow-go/zset"

// Map applies f to every element; weights are carried over and merged.
func Map[A, B comparable](in zset.ZSet[A], f func(A) B) zset.ZSet[B] {
	out := zset.ZSet[B]{}
	for x, w := range in {
		out.Add(f(x), w)
	}
	return out
}

// Filter keeps the elements for which keep returns true.
func Filter[A comparable](in zset.ZSet[A], keep func(A) bool) zset.ZSet[A] {
	out := zset.ZSet[A]{}
	for x, w := range in {
		if keep(x) {
			out.Add(x, w)
		}
	}
	return out
}

// FlatMap maps every element to zero or more elements, each inheriting the
// weight of its source.
func FlatMap[A, B comparable](in zset.ZSet[A], f func(A) []B) zset.ZSet[B] {
	out := zset.ZSet[B]{}
	for x, w := range in {
		for _, y := range f(x) {
			out.Add(y, w)
		}
	}
	return out
}
