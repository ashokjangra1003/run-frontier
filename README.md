# Run Frontier

Find benchmark configurations that trade latency for energy without being dominated.

**Go 1.22+** · Standard library · Pareto frontier

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers two useful tradeoffs. To try your own data, send one JSON object to standard input.

```json
{"runs":[[10,50],[15,30],[20,60],[15,40]]}
```

The result is written to standard output.

```json
[0,1]
```

## How it works

Each pair gives a latency and an energy reading. A run is dominated when another is no worse on either measure and strictly better on at least one. Return zero-based original indices. Keep exact ties. Pairwise checks make the algorithm easy to inspect for small experiments.

Read [the implementation](frontier.go) and [the test cases](frontier_test.go) together. The tests also cover exact ties and a bad measurement. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Sort by latency and track the best energy seen to reduce the search time.
