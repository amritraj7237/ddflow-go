// Package bench compares incremental maintenance with recomputing from
// scratch. Run with:
//
//	go test -run '^$' -bench . -benchmem ./bench
package bench

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/amritraj7237/ddflow-go/op"
	"github.com/amritraj7237/ddflow-go/reach"
	"github.com/amritraj7237/ddflow-go/zset"
)

// randomGraph builds a sparse random graph with average out-degree 0.9, so the
// closure stays a manageable size while still containing long paths.
func randomGraph(nodes int, rng *rand.Rand) map[reach.Edge]bool {
	g := map[reach.Edge]bool{}
	for len(g) < nodes*9/10 {
		g[reach.Edge{From: rng.Intn(nodes), To: rng.Intn(nodes)}] = true
	}
	return g
}

func freshEdge(g map[reach.Edge]bool, nodes int, rng *rand.Rand) reach.Edge {
	for {
		e := reach.Edge{From: rng.Intn(nodes), To: rng.Intn(nodes)}
		if !g[e] {
			return e
		}
	}
}

var sizes = []int{1_000, 10_000, 100_000}

// BenchmarkReachIncremental measures one edge update: insert a new edge, then
// delete it again, keeping the closure up to date after each change.
func BenchmarkReachIncremental(b *testing.B) {
	for _, n := range sizes {
		b.Run(fmt.Sprintf("nodes=%d", n), func(b *testing.B) {
			rng := rand.New(rand.NewSource(42))
			g := randomGraph(n, rng)
			c := reach.New()
			c.Apply(edgesToZSet(g))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				e := freshEdge(g, n, rng)
				c.Apply(zset.Of(e))
				c.Apply(zset.ZSet[reach.Edge]{e: -1})
			}
		})
	}
}

// BenchmarkReachRecompute measures the same update done the simple way:
// rebuild the whole closure after each of the two changes.
func BenchmarkReachRecompute(b *testing.B) {
	for _, n := range sizes {
		b.Run(fmt.Sprintf("nodes=%d", n), func(b *testing.B) {
			rng := rand.New(rand.NewSource(42))
			g := randomGraph(n, rng)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				e := freshEdge(g, n, rng)
				g[e] = true
				reach.Recompute(g)
				delete(g, e)
				reach.Recompute(g)
			}
		})
	}
}

// BenchmarkJoinIncremental joins 100k orders with 10k customers and then
// streams single-order inserts through the join.
func BenchmarkJoinIncremental(b *testing.B) {
	j, orders, customers := setupJoin()
	j.Step(orders, customers)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		j.Step(zset.Of([2]int{1_000_000 + i, i % 10_000}), nil)
	}
}

// BenchmarkJoinRecompute does the same insert but recomputes the full join.
func BenchmarkJoinRecompute(b *testing.B) {
	_, orders, customers := setupJoin()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		orders.Add([2]int{1_000_000 + i, i % 10_000}, 1)
		fresh, _, _ := setupJoin()
		fresh.Step(orders, customers)
	}
}

func setupJoin() (*op.Join[int, [2]int, int], zset.ZSet[[2]int], zset.ZSet[int]) {
	j := op.NewJoin(func(o [2]int) int { return o[1] }, func(c int) int { return c })
	orders, customers := zset.ZSet[[2]int]{}, zset.ZSet[int]{}
	for c := 0; c < 10_000; c++ {
		customers.Add(c, 1)
	}
	for o := 0; o < 100_000; o++ {
		orders.Add([2]int{o, o % 10_000}, 1)
	}
	return j, orders, customers
}

func edgesToZSet(g map[reach.Edge]bool) zset.ZSet[reach.Edge] {
	z := make(zset.ZSet[reach.Edge], len(g))
	for e := range g {
		z[e] = 1
	}
	return z
}
