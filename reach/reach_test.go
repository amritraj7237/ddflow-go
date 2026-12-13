package reach

import (
	"math/rand"
	"testing"

	"github.com/amritraj7237/ddflow-go/zset"
)

// TestOracle drives random inserts and deletes and checks, after every step,
// that (1) the maintained closure equals a from-scratch recompute and (2) the
// returned delta is exactly the difference between consecutive closures.
func TestOracle(t *testing.T) {
	for seed := int64(0); seed < 400; seed++ {
		rng := rand.New(rand.NewSource(seed))
		nodes := 3 + rng.Intn(8)
		c := New()
		graph := map[Edge]bool{}
		prev := zset.ZSet[Edge]{}
		for step := 0; step < 25; step++ {
			delta := zset.ZSet[Edge]{}
			for i := 0; i < 1+rng.Intn(4); i++ {
				e := Edge{rng.Intn(nodes), rng.Intn(nodes)}
				if graph[e] && rng.Intn(2) == 0 {
					delta[e] = -1
				} else if !graph[e] {
					delta[e] = 1
				}
			}
			for e, w := range delta {
				if w > 0 {
					graph[e] = true
				} else {
					delete(graph, e)
				}
			}
			got := c.Apply(delta)
			want := Recompute(graph)
			if !zset.Equal(c.Pairs(), want) {
				t.Fatalf("seed %d step %d: closure diverged\n got  %v\n want %v", seed, step, c.Pairs(), want)
			}
			if wantDelta := zset.Minus(want, prev); !zset.Equal(got, wantDelta) {
				t.Fatalf("seed %d step %d: wrong delta\n got  %v\n want %v", seed, step, got, wantDelta)
			}
			prev = want
		}
	}
}

func TestCycleSelfReach(t *testing.T) {
	c := New()
	c.Insert([]Edge{{1, 2}, {2, 3}, {3, 1}})
	for _, n := range []int{1, 2, 3} {
		if !c.Reaches(n, n) {
			t.Fatalf("node %d should reach itself through the cycle", n)
		}
	}
	// Breaking the cycle removes self-reachability but keeps the chain.
	removed := c.Delete([]Edge{{3, 1}})
	if c.Reaches(1, 1) || !c.Reaches(1, 3) {
		t.Fatalf("unexpected closure after delete: %v (removed %v)", c.Pairs(), removed)
	}
}

func TestInsertIsIdempotent(t *testing.T) {
	c := New()
	c.Apply(zset.Of(Edge{1, 2}))
	if d := c.Apply(zset.Of(Edge{1, 2})); len(d) != 0 {
		t.Fatalf("re-inserting an edge should change nothing, got %v", d)
	}
	if d := c.Apply(zset.ZSet[Edge]{{5, 6}: -1}); len(d) != 0 {
		t.Fatalf("deleting a missing edge should change nothing, got %v", d)
	}
}
