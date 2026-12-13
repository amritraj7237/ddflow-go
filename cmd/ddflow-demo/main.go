// Command ddflow-demo walks through three small incremental computations and
// prints only what changes after each update.
package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/amritraj7237/ddflow-go/op"
	"github.com/amritraj7237/ddflow-go/reach"
	"github.com/amritraj7237/ddflow-go/zset"
)

func main() {
	which := "all"
	if len(os.Args) > 1 {
		which = os.Args[1]
	}
	demos := map[string]func(){"wordcount": wordCount, "join": join, "reach": reachability}
	if which == "all" {
		for _, name := range []string{"wordcount", "join", "reach"} {
			demos[name]()
		}
		return
	}
	d, ok := demos[which]
	if !ok {
		fmt.Fprintln(os.Stderr, "usage: ddflow-demo [all|wordcount|join|reach]")
		os.Exit(2)
	}
	d()
}

func header(title string) { fmt.Printf("\n== %s ==\n", title) }

func wordCount() {
	header("word count")
	words := func(line string) []string { return strings.Fields(strings.ToLower(line)) }
	count := op.NewCountByKey(func(w string) string { return w })
	steps := []struct {
		label string
		delta zset.ZSet[string]
	}{
		{"insert 'the cat sat'", zset.Of("the cat sat")},
		{"insert 'the dog sat'", zset.Of("the dog sat")},
		{"delete 'the cat sat'", zset.ZSet[string]{"the cat sat": -1}},
	}
	for _, s := range steps {
		fmt.Printf("%-24s -> %v\n", s.label, count.Step(op.FlatMap(s.delta, words)))
	}
}

type order struct {
	ID       int
	Customer string
}

type customer struct {
	Name, City string
}

func join() {
	header("orders join customers (by customer)")
	j := op.NewJoin(func(o order) string { return o.Customer }, func(c customer) string { return c.Name })
	show := func(label string, d zset.ZSet[op.Pair[string, order, customer]]) {
		fmt.Printf("%-30s -> %d change(s)\n", label, len(d))
		var lines []string
		for p, w := range d {
			lines = append(lines, fmt.Sprintf("    %+d  order #%d by %s in %s", w, p.Left.ID, p.Key, p.Right.City))
		}
		sort.Strings(lines)
		for _, l := range lines {
			fmt.Println(l)
		}
	}
	show("add customers asha, ravi", j.Step(nil, zset.Of(customer{"asha", "Pune"}, customer{"ravi", "Delhi"})))
	show("add orders 1 (asha), 2 (ravi)", j.Step(zset.Of(order{1, "asha"}, order{2, "ravi"}), nil))
	show("asha moves to Mumbai", j.Step(nil, zset.ZSet[customer]{{"asha", "Pune"}: -1, {"asha", "Mumbai"}: 1}))
	show("cancel order 2", j.Step(zset.ZSet[order]{{2, "ravi"}: -1}, nil))
}

func reachability() {
	header("graph reachability")
	c := reach.New()
	step := func(label string, d zset.ZSet[reach.Edge]) {
		out := c.Apply(d)
		fmt.Printf("%-26s -> %d pair change(s), closure size %d\n", label, len(out), c.Len())
	}
	step("add 1->2, 2->3", zset.Of(reach.Edge{From: 1, To: 2}, reach.Edge{From: 2, To: 3}))
	step("add 3->4", zset.Of(reach.Edge{From: 3, To: 4}))
	step("add 4->1 (makes a cycle)", zset.Of(reach.Edge{From: 4, To: 1}))
	step("delete 2->3", zset.ZSet[reach.Edge]{{From: 2, To: 3}: -1})
	fmt.Printf("1 reaches 4? %v   4 reaches 2? %v   2 reaches 3? %v\n", c.Reaches(1, 4), c.Reaches(4, 2), c.Reaches(2, 3))
}
