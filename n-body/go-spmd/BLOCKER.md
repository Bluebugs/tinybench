# n-body go-spmd: BLOCKED

**Symptom:** Field access on `Varying[*Planet]` is not implemented — `&bodies[varyingJ]` produces `Varying[*Planet]` and the type checker rejects `.x`, `.vx`, `.mass` etc.

**Pattern:** Varying scatter into struct fields via varying pointer (`&bodies[varyingJ]`). The inner pair loop `j = i+1..nbodies-1` requires a varying index into the bodies slice. Both the accumulation reads (`b2.x`, `b2.mass`) and the symmetric back-write scatter (`b2.vx += ...`) fail because field access through `Varying[*Planet]` is not yet implemented in the type checker or TinyGo backend.

**Reproducer:**

```bash
cd /home/cedric/work/SPMD/tinybench
PATH=$(pwd)/../go/bin:$PATH GOEXPERIMENT=spmd \
  ../tinygo/build/tinygo build -opt=2 -llvm-features=+avx2 \
  -o /tmp/nb-spmd-bin n-body/go-spmd/main.go
```

**Compiler error / wrong output:**

```
n-body/go-spmd/main.go:31:19: b2.x undefined (type lanes.Varying[*Planet] has no field or method x)
n-body/go-spmd/main.go:32:19: b2.y undefined (type lanes.Varying[*Planet] has no field or method y)
n-body/go-spmd/main.go:33:19: b2.z undefined (type lanes.Varying[*Planet] has no field or method z)
n-body/go-spmd/main.go:37:19: b2.mass undefined (type lanes.Varying[*Planet] has no field or method mass)
n-body/go-spmd/main.go:41:7: b2.vx undefined (type lanes.Varying[*Planet] has no field or method vx)
n-body/go-spmd/main.go:42:7: b2.vy undefined (type lanes.Varying[*Planet] has no field or method vy)
n-body/go-spmd/main.go:43:7: b2.vz undefined (type lanes.Varying[*Planet] has no field or method vz)
(and 3 more in energy())
```

**Narrowing done:**

- Original plan used C-style `go for j := i+1; j < nbodies; j++` — rejected outright by the parser ("go for requires range clause"). Reformulated as `go for jRel := range nbodies - i - 1` with `j := i + 1 + jRel`.
- With the range form, the parser accepts the code but `j` is `Varying[int]`, so `&bodies[j]` yields `Varying[*Planet]`.
- The `pointer_varying.go` type test explicitly notes that field access through `Varying[*IntPoint]` is "not yet implemented".
- Works: `go for jRel := range N` with `j := base + jRel` (integer arithmetic on varying int).
- Fails: struct field read/write through `Varying[*Struct]` pointer vector.

**Next steps:** Implement field access through `Varying[*T]` in the type checker (`go/types` `_ext_spmd.go` selector logic) and the TinyGo backend (`compiler/spmd.go` `FieldAddr` Case A/B/C path). Once `b2.x` compiles, the gather side (reads in `energy`) will pass. The scatter side (`b2.vx += ...` in `advance`) additionally requires that per-lane non-overlapping stores to struct fields are emitted as masked scatter stores — the lanes have distinct `j` values so no races occur, but the backend must verify this and emit correct `SPMDStore` instructions.
