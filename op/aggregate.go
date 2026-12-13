package op

import "github.com/amritraj7237/ddflow-go/zset"

// Distinct turns a multiset into a set. Its output changes only when an
// element's accumulated weight crosses from non-positive to positive or back.
type Distinct[T comparable] struct{ acc zset.ZSet[T] }

// NewDistinct creates an empty Distinct operator.
func NewDistinct[T comparable]() *Distinct[T] { return &Distinct[T]{acc: zset.ZSet[T]{}} }

// Step consumes an input delta and returns the output delta.
func (d *Distinct[T]) Step(delta zset.ZSet[T]) zset.ZSet[T] {
	out := zset.ZSet[T]{}
	for x, w := range delta {
		before := d.acc[x]
		d.acc.Add(x, w)
		after := d.acc[x]
		switch {
		case before <= 0 && after > 0:
			out.Add(x, 1)
		case before > 0 && after <= 0:
			out.Add(x, -1)
		}
	}
	return out
}

// KV is one aggregate result row.
type KV[K comparable] struct {
	Key   K
	Value int
}

// GroupSum maintains, per key, the weighted sum of value(x) over the input.
// For each key that changes, it retracts the old row and emits the new one,
// so downstream operators always see a consistent view.
type GroupSum[K, T comparable] struct {
	key   func(T) K
	value func(T) int
	sums  map[K]int
	// counts tracks how many input elements (by weight) contribute to a key,
	// so a key whose sum is 0 but still has members is reported correctly.
	counts map[K]int
}

// NewCountByKey counts input elements per key.
func NewCountByKey[K, T comparable](key func(T) K) *GroupSum[K, T] {
	return NewSumByKey(key, func(T) int { return 1 })
}

// NewSumByKey sums value(x) per key.
func NewSumByKey[K, T comparable](key func(T) K, value func(T) int) *GroupSum[K, T] {
	return &GroupSum[K, T]{key: key, value: value, sums: map[K]int{}, counts: map[K]int{}}
}

// Step consumes an input delta and returns the output delta of (key, sum) rows.
func (g *GroupSum[K, T]) Step(delta zset.ZSet[T]) zset.ZSet[KV[K]] {
	dSum, dCount := map[K]int{}, map[K]int{}
	for x, w := range delta {
		k := g.key(x)
		dSum[k] += w * g.value(x)
		dCount[k] += w
	}
	out := zset.ZSet[KV[K]]{}
	for k := range dCount {
		oldSum, oldCount := g.sums[k], g.counts[k]
		newSum, newCount := oldSum+dSum[k], oldCount+dCount[k]
		if oldCount > 0 {
			out.Add(KV[K]{k, oldSum}, -1)
		}
		if newCount > 0 {
			out.Add(KV[K]{k, newSum}, 1)
			g.sums[k], g.counts[k] = newSum, newCount
		} else {
			delete(g.sums, k)
			delete(g.counts, k)
		}
	}
	return out
}
