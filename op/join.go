package op

import "github.com/amritraj7237/ddflow-go/zset"

// Pair is one output row of a Join.
type Pair[K, A, B comparable] struct {
	Key   K
	Left  A
	Right B
}

// Join is an incremental equi-join. It keeps both inputs integrated and
// indexed by key (an "arrangement"), so a change only touches the matching
// keys on the other side:
//
//	d(A join B) = dA join B + A join dB + dA join dB
//
// where A and B are the states before this step.
type Join[K, A, B comparable] struct {
	left  map[K]zset.ZSet[A]
	right map[K]zset.ZSet[B]
	keyA  func(A) K
	keyB  func(B) K
}

// NewJoin creates a join on keyA(a) == keyB(b).
func NewJoin[K, A, B comparable](keyA func(A) K, keyB func(B) K) *Join[K, A, B] {
	return &Join[K, A, B]{
		left:  map[K]zset.ZSet[A]{},
		right: map[K]zset.ZSet[B]{},
		keyA:  keyA,
		keyB:  keyB,
	}
}

// Step consumes the input deltas and returns the output delta.
func (j *Join[K, A, B]) Step(dA zset.ZSet[A], dB zset.ZSet[B]) zset.ZSet[Pair[K, A, B]] {
	da, db := index(dA, j.keyA), index(dB, j.keyB)
	out := zset.ZSet[Pair[K, A, B]]{}
	joinInto(da, j.right, out)
	joinInto(j.left, db, out)
	joinInto(da, db, out)
	merge(j.left, da)
	merge(j.right, db)
	return out
}

// LeftSize and RightSize report how many distinct keys each arrangement holds.
func (j *Join[K, A, B]) LeftSize() int  { return len(j.left) }
func (j *Join[K, A, B]) RightSize() int { return len(j.right) }

func index[K, V comparable](z zset.ZSet[V], key func(V) K) map[K]zset.ZSet[V] {
	idx := map[K]zset.ZSet[V]{}
	for v, w := range z {
		k := key(v)
		if idx[k] == nil {
			idx[k] = zset.ZSet[V]{}
		}
		idx[k].Add(v, w)
	}
	return idx
}

func joinInto[K, A, B comparable](l map[K]zset.ZSet[A], r map[K]zset.ZSet[B], out zset.ZSet[Pair[K, A, B]]) {
	// Iterate over the smaller side and probe the larger one.
	if len(l) <= len(r) {
		for k, as := range l {
			if bs, ok := r[k]; ok {
				cross(k, as, bs, out)
			}
		}
		return
	}
	for k, bs := range r {
		if as, ok := l[k]; ok {
			cross(k, as, bs, out)
		}
	}
}

func cross[K, A, B comparable](k K, as zset.ZSet[A], bs zset.ZSet[B], out zset.ZSet[Pair[K, A, B]]) {
	for a, wa := range as {
		for b, wb := range bs {
			out.Add(Pair[K, A, B]{Key: k, Left: a, Right: b}, wa*wb)
		}
	}
}

func merge[K, V comparable](state, delta map[K]zset.ZSet[V]) {
	for k, z := range delta {
		s := state[k]
		if s == nil {
			s = zset.ZSet[V]{}
			state[k] = s
		}
		s.AddAll(z)
		if len(s) == 0 {
			delete(state, k)
		}
	}
}
