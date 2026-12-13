package op

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/amritraj7237/ddflow-go/zset"
)

// randomDelta inserts new elements and retracts some currently present ones,
// so the integrated input always stays a valid (non-negative) collection.
func randomDelta(rng *rand.Rand, state zset.ZSet[int], universe int) zset.ZSet[int] {
	d := zset.ZSet[int]{}
	for i := 0; i < 1+rng.Intn(5); i++ {
		x := rng.Intn(universe)
		if rng.Intn(3) == 0 && state[x]+d[x] > 0 {
			d.Add(x, -1)
		} else {
			d.Add(x, 1)
		}
	}
	return d
}

func TestLinearOperatorsAreIncremental(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	in, out := zset.ZSet[int]{}, zset.ZSet[int]{}
	f := func(x int) int { return x * x % 7 }
	keep := func(x int) bool { return x%2 == 0 }
	for step := 0; step < 500; step++ {
		d := randomDelta(rng, in, 20)
		in.AddAll(d)
		out.AddAll(Filter(Map(d, f), keep))
		if want := Filter(Map(in, f), keep); !zset.Equal(out, want) {
			t.Fatalf("step %d: got %v want %v", step, out, want)
		}
	}
}

func naiveJoin(a, b zset.ZSet[int], ka, kb func(int) int) zset.ZSet[Pair[int, int, int]] {
	out := zset.ZSet[Pair[int, int, int]]{}
	for x, wx := range a {
		for y, wy := range b {
			if ka(x) == kb(y) {
				out.Add(Pair[int, int, int]{ka(x), x, y}, wx*wy)
			}
		}
	}
	return out
}

func TestJoinMatchesFullRecompute(t *testing.T) {
	ka := func(x int) int { return x % 5 }
	kb := func(y int) int { return y % 5 }
	for seed := int64(0); seed < 50; seed++ {
		rng := rand.New(rand.NewSource(seed))
		j := NewJoin(ka, kb)
		a, b := zset.ZSet[int]{}, zset.ZSet[int]{}
		got := zset.ZSet[Pair[int, int, int]]{}
		for step := 0; step < 60; step++ {
			da := randomDelta(rng, a, 25)
			db := zset.ZSet[int]{}
			if rng.Intn(2) == 0 {
				db = randomDelta(rng, b, 25)
			}
			got.AddAll(j.Step(da, db))
			a.AddAll(da)
			b.AddAll(db)
			if want := naiveJoin(a, b, ka, kb); !zset.Equal(got, want) {
				t.Fatalf("seed %d step %d: incremental join diverged\n got  %v\n want %v", seed, step, got, want)
			}
		}
	}
}

func TestDistinctMatchesFullRecompute(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	d := NewDistinct[int]()
	in, got := zset.ZSet[int]{}, zset.ZSet[int]{}
	for step := 0; step < 1000; step++ {
		delta := randomDelta(rng, in, 10)
		in.AddAll(delta)
		got.AddAll(d.Step(delta))
		want := zset.ZSet[int]{}
		for x, w := range in {
			if w > 0 {
				want.Add(x, 1)
			}
		}
		if !zset.Equal(got, want) {
			t.Fatalf("step %d: got %v want %v", step, got, want)
		}
	}
}

func TestGroupSumMatchesFullRecompute(t *testing.T) {
	rng := rand.New(rand.NewSource(4))
	key := func(x int) int { return x % 4 }
	value := func(x int) int { return x - 10 } // includes negative values and zero sums
	sum := NewSumByKey(key, value)
	in, got := zset.ZSet[int]{}, zset.ZSet[KV[int]]{}
	for step := 0; step < 1000; step++ {
		delta := randomDelta(rng, in, 20)
		in.AddAll(delta)
		got.AddAll(sum.Step(delta))
		sums, counts := map[int]int{}, map[int]int{}
		for x, w := range in {
			sums[key(x)] += w * value(x)
			counts[key(x)] += w
		}
		want := zset.ZSet[KV[int]]{}
		for k, c := range counts {
			if c > 0 {
				want.Add(KV[int]{k, sums[k]}, 1)
			}
		}
		if !zset.Equal(got, want) {
			t.Fatalf("step %d: got %v want %v", step, got, want)
		}
	}
}

func TestWordCountWithRetraction(t *testing.T) {
	words := func(line string) []string { return strings.Fields(line) }
	count := NewCountByKey(func(w string) string { return w })

	first := count.Step(FlatMap(zset.Of("to be or not to be"), words))
	if first[KV[string]{"to", 2}] != 1 || first[KV[string]{"be", 2}] != 1 {
		t.Fatalf("unexpected first delta %v", first)
	}
	// Removing the line retracts every count it contributed.
	second := count.Step(FlatMap(zset.ZSet[string]{"to be or not to be": -1}, words))
	want := zset.ZSet[KV[string]]{
		{"to", 2}: -1, {"be", 2}: -1, {"or", 1}: -1, {"not", 1}: -1,
	}
	if !zset.Equal(second, want) {
		t.Fatalf("got %v want %v", second, want)
	}
}
