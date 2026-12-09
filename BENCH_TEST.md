
# Benchmark Tests

`BenchmarkReadAndParse` reads and parses `weather_stations.csv` from the
repository root.

Run the benchmark with allocation metrics:

```sh
go test -run '^$' -bench BenchmarkReadAndParse -benchmem
```

For exactly one measured parse, useful with a large input file:

```sh
go test -run '^$' -bench BenchmarkReadAndParse -benchmem -benchtime=1x
```
```sh
go test -run '^$' -bench BenchmarkReadAndParse -benchmem -benchtime=1x -cpu=1,2,4,8,10
```

`-run '^$'` skips regular tests. `-benchmem` includes `B/op` and `allocs/op`.

Command to add file content to the same file:
```sh
cp weather_stations1000000000.csv weather_stations1000000000.csv.tmp && cat weather_stations1000000000.csv.tmp >> weather_stations1000000000.csv && rm weather_stations1000000000.csv.tmp
```
Other benchmarks:

```sh

go test -run '^$' -bench BenchmarkReadAndParse \
  -benchmem -cpu=1 -benchtime=5s -count=10 > before.txt

go test -run '^$' -bench BenchmarkReadAndParse \
  -benchmem -cpu=1 -benchtime=5s -count=10 > after.txt


benchstat before.txt after.txt

go test -run '^$' -bench BenchmarkReadAndParse \
  -benchtime=1x -cpuprofile cpu.prof -memprofile mem.prof

go test -run '^$' -bench BenchmarkReadAndParse \
  -benchmem -benchtime=5s -cpu=1 -count=5

go tool pprof -top -cum cpu.prof
go tool pprof -top -cum mem.prof
```
