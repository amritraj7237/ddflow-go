// Package zset implements Z-sets: collections in which every element carries
// an integer weight. A positive weight means the element is present that many
// times, a negative weight means it is being retracted. A change to a
// collection (a delta) is itself a Z-set, so the same type describes both data
// and updates to that data.
package zset

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// ZSet maps an element to its weight. Elements with weight 0 are never stored.
type ZSet[T comparable] map[T]int

// Of builds a Z-set in which every given element has weight +1 per occurrence.
func Of[T comparable](xs ...T) ZSet[T] {
	z := make(ZSet[T], len(xs))
	for _, x := range xs {
		z.Add(x, 1)
	}
	return z
}

// Add changes the weight of x by w and drops x once its weight reaches 0.
func (z ZSet[T]) Add(x T, w int) {
	if w == 0 {
		return
	}
	if n := z[x] + w; n == 0 {
		delete(z, x)
	} else {
		z[x] = n
	}
}

// AddAll adds every weighted element of d into z (z += d).
func (z ZSet[T]) AddAll(d ZSet[T]) {
	for x, w := range d {
		z.Add(x, w)
	}
}

// Clone returns an independent copy of z.
func (z ZSet[T]) Clone() ZSet[T] {
	out := make(ZSet[T], len(z))
	for x, w := range z {
		out[x] = w
	}
	return out
}

// Plus returns a + b without modifying either argument.
func Plus[T comparable](a, b ZSet[T]) ZSet[T] {
	out := make(ZSet[T], len(a)+len(b))
	out.AddAll(a)
	out.AddAll(b)
	return out
}

// Neg returns -a: every weight is negated.
func Neg[T comparable](a ZSet[T]) ZSet[T] {
	out := make(ZSet[T], len(a))
	for x, w := range a {
		out[x] = -w
	}
	return out
}

// Minus returns a - b.
func Minus[T comparable](a, b ZSet[T]) ZSet[T] { return Plus(a, Neg(b)) }

// Equal reports whether a and b hold the same elements with the same weights.
func Equal[T comparable](a, b ZSet[T]) bool {
	if len(a) != len(b) {
		return false
	}
	for x, w := range a {
		if b[x] != w {
			return false
		}
	}
	return true
}

// IsSet reports whether every weight is exactly 1, i.e. z is an ordinary set.
func (z ZSet[T]) IsSet() bool {
	for _, w := range z {
		if w != 1 {
			return false
		}
	}
	return true
}

// Sorted returns the elements of z ordered by key, for deterministic output.
func Sorted[T cmp.Ordered](z ZSet[T]) []T {
	keys := make([]T, 0, len(z))
	for x := range z {
		keys = append(keys, x)
	}
	slices.Sort(keys)
	return keys
}

// String renders z deterministically as {x:+w, ...}.
func (z ZSet[T]) String() string {
	parts := make([]string, 0, len(z))
	for x, w := range z {
		parts = append(parts, fmt.Sprintf("%v:%+d", x, w))
	}
	slices.Sort(parts)
	return "{" + strings.Join(parts, ", ") + "}"
}
