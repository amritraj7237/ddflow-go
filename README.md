# ddflow-go

Incremental computation in Go: describe a computation once, then feed it **changes** instead of full data. When a record is inserted or deleted, ddflow-go updates the result with work proportional to the change, not to the size of the dataset.

It follows the Z-set model from DBSP and differential dataflow. Every collection, and every change to a collection, is a set of `(element, weight)` pairs: `+1` inserts, `-1` retracts.

```text
$ go run ./cmd/ddflow-demo reach
== graph reachability ==
add 1->2, 2->3             -> 3 pair change(s), closure size 3
add 3->4                   -> 3 pair change(s), closure size 6
add 4->1 (makes a cycle)   -> 10 pair change(s), closure size 16
delete 2->3                -> 10 pair change(s), closure size 6
1 reaches 4? false   4 reaches 2? true   2 reaches 3? false
```

## What is in the box

| Package | What it does |
|---|---|
| `zset` | `ZSet[T]`: weighted collections with `Add`, `Plus`, `Neg`, `Minus` and `Equal` |
| `op` | Linear operators `Map`, `Filter` and `FlatMap`; stateful operators `Join` (indexed on both sides), `Distinct`, `CountByKey` and `SumByKey` |
| `reach` | Recursive query: incrementally maintained transitive closure with **insertions and deletions** |
| `cmd/ddflow-demo` | Word count, orders joined with customers, and graph reachability, each printing only the changes |
| `bench` | Incremental vs recompute-from-scratch benchmarks |

## How it works

- **Linear operators** need no state: the output change is the operator applied to the input change.
- **Join** keeps both inputs integrated and indexed by key (an *arrangement*). A step computes
  `d(A ⋈ B) = dA ⋈ B + A ⋈ dB + dA ⋈ dB`, where `A` and `B` are the states before the step. Only keys that changed are touched, and the smaller side is iterated while the larger one is probed.
- **Distinct** emits a change only when an element's total weight crosses zero.
- **CountByKey and SumByKey** retract the old `(key, value)` row and emit the new one for every key that changed. Downstream operators therefore always see a consistent view.
- **Reachability** is the recursive rule `reach(a,c) :- reach(a,b), edge(b,c)`.
  - *Insert* uses semi-naive evaluation. The frontier starts with the new edges and the old pairs they extend. Each round extends only the pairs found in the previous round.
  - *Delete* recomputes reachability only for **affected sources**: the tail of each deleted edge and every node that could reach it. These are the only nodes that can lose a path.
  - Every call returns the exact change to the closure as a Z-set.

```go
count := op.NewCountByKey(func(w string) string { return w })
words := func(line string) []string { return strings.Fields(line) }

count.Step(op.FlatMap(zset.Of("the cat sat"), words))
// {{cat 1}:+1, {sat 1}:+1, {the 1}:+1}
count.Step(op.FlatMap(zset.Of("the dog sat"), words))
// {{dog 1}:+1, {sat 1}:-1, {sat 2}:+1, {the 1}:-1, {the 2}:+1}
```

## Correctness: oracle testing

Every stateful operator is tested against a full recompute. Random sequences of inserts and deletes are applied, and after **every** step the incremental result must equal the from-scratch result exactly.

- `op`: incremental `Join`, `Distinct` and `SumByKey` compared with naive recomputation (50 seeds × 60 steps for the join, 1000 steps each for the others). `SumByKey` includes negative values and zero sums.
- `reach`: 400 random graphs × 25 mixed insert/delete batches, including cycles and self-loops. The test also checks that the returned delta equals `closure_after - closure_before`.
- `zset`: algebraic laws (commutativity, associativity, `a + (-a) = ∅`).

```bash
go test ./...
```

## Benchmarks

AMD Ryzen 7 7435HS, Windows, Go 1.27.4, `go test -run '^$' -bench . -benchmem -benchtime 2s ./bench`.

**Graph reachability.** Sparse random graph (average out-degree 0.9). One operation is "insert an edge, then delete it", keeping the closure correct after each change.

| Nodes | Incremental | Recompute from scratch | Speed-up |
|---|---|---|---|
| 1,000 | 0.27 ms | 15.4 ms | ~56× |
| 10,000 | 0.45 ms | 535 ms | ~1,200× |
| 100,000 | 1.6 ms | 6.4 s | ~4,000× |

**Join.** 100,000 orders joined with 10,000 customers. One operation is "insert one order".

| | Time per insert |
|---|---|
| Incremental join | 5.8 µs |
| Recompute full join | 398 ms |

The recompute numbers for 100,000 nodes come from a single iteration, because one recompute takes several seconds.

## Limitations

- Operators are composed by hand: there is no dataflow graph builder or scheduler yet.
- General recursion is shown through the reachability operator. A generic `Iterate` operator for any recursive query is future work.
- Deletions in `reach` recompute the affected sources. This is correct, but costly when one deleted edge sits on paths from many sources. DRed (delete and re-derive) or DBSP nested time would bound the work more tightly.
- Single-threaded and in-memory.

## Related work

- [Differential Dataflow](https://github.com/TimelyDataflow/differential-dataflow) (Rust) and its [mdbook](https://timelydataflow.github.io/differential-dataflow/)
- [Feldera / DBSP](https://github.com/feldera/feldera) (Rust)
- [l7mp/dbsp](https://github.com/l7mp/dbsp): a DBSP framework in Go

## References

- Budiu, Chajed, McSherry, Ryzhyk, Tannen. *DBSP: Automatic Incremental View Maintenance for Rich Query Languages.* VLDB 2023.
- McSherry, Murray, Isaacs, Isard. *Differential Dataflow.* CIDR 2013.
- Murray et al. *Naiad: A Timely Dataflow System.* SOSP 2013.
- Gupta, Mumick, Subrahmanian. *Maintaining Views Incrementally.* SIGMOD 1993.

## License

MIT
