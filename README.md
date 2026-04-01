# SQLite Go Benchmark

```
goos: darwin
goarch: arm64
pkg: sqlitebench
cpu: Apple M4 Pro
...
PASS
ok      sqlitebench     102.712s
?       sqlitebench/integrations        [no test files]
?       sqlitebench/integrations/mattnsqlite3   [no test files]
?       sqlitebench/integrations/sqinngo        [no test files]
wrote raw benchmark output to /Users/rsc/Work/sqlitebench/.cache/compare/raw.txt
wrote mattn benchmark input to .mattn.txt
wrote sqinn benchmark input to .sqinn.txt
                                    │  .mattn.txt  │              .sqinn.txt               │
                                    │    sec/op    │    sec/op      vs base                │
Integrations/memory/insert_1000-14    707.3µ ± 10%    373.3µ ±  1%   -47.23% (p=0.002 n=6)
Integrations/memory/point_lookup-14   3.141µ ±  3%   14.379µ ±  3%  +357.84% (p=0.002 n=6)
Integrations/memory/range_query-14    433.4µ ±  1%    291.2µ ±  7%   -32.82% (p=0.002 n=6)
Integrations/disk/insert_1000-14      962.3µ ± 10%    649.8µ ± 17%   -32.47% (p=0.002 n=6)
Integrations/disk/point_lookup-14     7.040µ ±  2%   19.959µ ±  3%  +183.53% (p=0.002 n=6)
Integrations/disk/range_query-14      440.4µ ±  3%    298.9µ ±  2%   -32.12% (p=0.002 n=6)
geomean                               119.2µ          135.0µ         +13.25%

                                    │  .mattn.txt  │              .sqinn.txt              │
                                    │     B/op     │     B/op      vs base                │
Integrations/memory/insert_1000-14    723.0Ki ± 0%   462.9Ki ± 0%   -35.98% (p=0.002 n=6)
Integrations/memory/point_lookup-14    1037.0 ± 0%     934.0 ± 0%    -9.93% (p=0.002 n=6)
Integrations/memory/range_query-14    126.5Ki ± 0%   266.5Ki ± 0%  +110.70% (p=0.002 n=6)
Integrations/disk/insert_1000-14      723.0Ki ± 0%   462.9Ki ± 0%   -35.98% (p=0.002 n=6)
Integrations/disk/point_lookup-14      1037.0 ± 0%     934.0 ± 0%    -9.93% (p=0.002 n=6)
Integrations/disk/range_query-14      126.5Ki ± 0%   266.5Ki ± 0%  +110.70% (p=0.002 n=6)
geomean                               45.24Ki        48.28Ki         +6.70%

                                    │ .mattn.txt  │             .sqinn.txt             │
                                    │  allocs/op  │  allocs/op   vs base               │
Integrations/memory/insert_1000-14    5.497k ± 0%   2.699k ± 0%  -50.90% (p=0.002 n=6)
Integrations/memory/point_lookup-14   41.000 ± 0%    8.000 ± 0%  -80.49% (p=0.002 n=6)
Integrations/memory/range_query-14    5.250k ± 0%   1.718k ± 0%  -67.28% (p=0.002 n=6)
Integrations/disk/insert_1000-14      5.497k ± 0%   2.699k ± 0%  -50.90% (p=0.002 n=6)
Integrations/disk/point_lookup-14     41.000 ± 0%    8.000 ± 0%  -80.49% (p=0.002 n=6)
Integrations/disk/range_query-14      5.250k ± 0%   1.718k ± 0%  -67.28% (p=0.002 n=6)
geomean                               1.058k         333.5       -68.47%
```