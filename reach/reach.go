// Package reach maintains the transitive closure of a directed graph
// incrementally: "which nodes can reach which" under edge insertions and
// deletions.
//
// The closure is defined by the recursive rule
//
//	reach(a, b) :- edge(a, b).
//	reach(a, c) :- reach(a, b), edge(b, c).
//
// Insertions use semi-naive evaluation: only pairs that are new in the last
// round are extended in the next one, so the work is proportional to the
// number of new pairs. Deletions recompute reachability only for the sources
// that could have lost a path (every such source reached the tail of a deleted
// edge). Every call returns the exact change to the closure as a Z-set delta.
package reach

import "github.com/amritraj7237/ddflow-go/zset"

// Edge is a directed edge, and also a reachability pair (From can reach To).
type Edge struct{ From, To int }

// Closure is an incrementally maintained transitive closure.
type Closure struct {
	out    map[int]map[int]bool // adjacency: from -> set of to
	reach  map[Edge]bool        // current closure
	byTo   map[int]map[int]bool // reach index: to -> set of sources
	byFrom map[int]map[int]bool // reach index: from -> set of targets
}

// New returns an empty closure.
func New() *Closure {
	return &Closure{
		out:    map[int]map[int]bool{},
		reach:  map[Edge]bool{},
		byTo:   map[int]map[int]bool{},
		byFrom: map[int]map[int]bool{},
	}
}

// Len returns the number of reachable pairs.
func (c *Closure) Len() int { return len(c.reach) }

// Reaches reports whether a can reach b.
func (c *Closure) Reaches(a, b int) bool { return c.reach[Edge{a, b}] }

// Pairs returns the closure as a Z-set (every pair with weight 1).
func (c *Closure) Pairs() zset.ZSet[Edge] {
	z := make(zset.ZSet[Edge], len(c.reach))
	for p := range c.reach {
		z[p] = 1
	}
	return z
}

// HasEdge reports whether the edge is currently in the graph.
func (c *Closure) HasEdge(e Edge) bool { return c.out[e.From][e.To] }

// Apply applies an edge delta (weight > 0 inserts, weight < 0 deletes; the
// graph is a set, so inserting a present edge or deleting an absent one is a
// no-op) and returns the change to the closure.
func (c *Closure) Apply(edges zset.ZSet[Edge]) zset.ZSet[Edge] {
	var ins, del []Edge
	for e, w := range edges {
		switch {
		case w > 0 && !c.HasEdge(e):
			ins = append(ins, e)
		case w < 0 && c.HasEdge(e):
			del = append(del, e)
		}
	}
	out := zset.ZSet[Edge]{}
	if len(del) > 0 {
		out.AddAll(c.Delete(del))
	}
	if len(ins) > 0 {
		out.AddAll(c.Insert(ins))
	}
	return out
}

// Insert adds edges and returns the newly reachable pairs (weight +1 each).
func (c *Closure) Insert(edges []Edge) zset.ZSet[Edge] {
	// Seed the frontier with each new edge and every old pair it extends.
	var frontier []Edge
	for _, e := range edges {
		frontier = append(frontier, e)
		for a := range c.byTo[e.From] {
			frontier = append(frontier, Edge{a, e.To})
		}
	}
	for _, e := range edges {
		c.addEdge(e)
	}
	// Semi-naive: extend only pairs discovered in the previous round.
	added := zset.ZSet[Edge]{}
	for len(frontier) > 0 {
		var next []Edge
		for _, p := range frontier {
			if c.reach[p] {
				continue
			}
			c.addPair(p)
			added.Add(p, 1)
			for to := range c.out[p.To] {
				next = append(next, Edge{p.From, to})
			}
		}
		frontier = next
	}
	return added
}

// Delete removes edges and returns the pairs that are no longer reachable
// (weight -1 each).
func (c *Closure) Delete(edges []Edge) zset.ZSet[Edge] {
	// Only sources that reached the tail of a deleted edge (or are the tail)
	// can lose reachability.
	affected := map[int]bool{}
	for _, e := range edges {
		affected[e.From] = true
		for a := range c.byTo[e.From] {
			affected[a] = true
		}
	}
	for _, e := range edges {
		c.removeEdge(e)
	}
	removed := zset.ZSet[Edge]{}
	for src := range affected {
		now := c.bfs(src)
		for to := range c.byFrom[src] {
			if !now[to] {
				removed.Add(Edge{src, to}, -1)
			}
		}
	}
	for p := range removed {
		c.removePair(p)
	}
	return removed
}

// bfs returns every node reachable from src using at least one edge.
func (c *Closure) bfs(src int) map[int]bool {
	seen := map[int]bool{}
	queue := []int{}
	for to := range c.out[src] {
		queue = append(queue, to)
	}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		if seen[v] {
			continue
		}
		seen[v] = true
		for to := range c.out[v] {
			if !seen[to] {
				queue = append(queue, to)
			}
		}
	}
	return seen
}

func (c *Closure) addEdge(e Edge) {
	if c.out[e.From] == nil {
		c.out[e.From] = map[int]bool{}
	}
	c.out[e.From][e.To] = true
}

func (c *Closure) removeEdge(e Edge) {
	delete(c.out[e.From], e.To)
	if len(c.out[e.From]) == 0 {
		delete(c.out, e.From)
	}
}

func (c *Closure) addPair(p Edge) {
	c.reach[p] = true
	if c.byTo[p.To] == nil {
		c.byTo[p.To] = map[int]bool{}
	}
	c.byTo[p.To][p.From] = true
	if c.byFrom[p.From] == nil {
		c.byFrom[p.From] = map[int]bool{}
	}
	c.byFrom[p.From][p.To] = true
}

func (c *Closure) removePair(p Edge) {
	delete(c.reach, p)
	delete(c.byTo[p.To], p.From)
	if len(c.byTo[p.To]) == 0 {
		delete(c.byTo, p.To)
	}
	delete(c.byFrom[p.From], p.To)
	if len(c.byFrom[p.From]) == 0 {
		delete(c.byFrom, p.From)
	}
}

// Recompute builds the closure of a graph from scratch with one BFS per node.
// It is the reference implementation used by tests and benchmarks.
func Recompute(edges map[Edge]bool) zset.ZSet[Edge] {
	c := New()
	for e := range edges {
		c.addEdge(e)
	}
	out := zset.ZSet[Edge]{}
	for src := range c.out {
		for to := range c.bfs(src) {
			out.Add(Edge{src, to}, 1)
		}
	}
	return out
}
