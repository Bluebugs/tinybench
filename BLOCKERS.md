# go-spmd Blockers

Benchmarks where the SPMD port is currently disabled because of a compiler
limitation in the SPMD fork. Each entry links to the per-benchmark
`BLOCKER.md` with the reproducer, exact compiler errors, narrowing notes,
and required fix. Re-enable a benchmark by deleting its `BLOCKER.md` once
the listed fix lands in the fork.

Summary: **2 of 5** benchmarks are blocked. Both share the same root
cause: field access through `Varying[*T]` (varying pointers) is not yet
implemented in the SPMD fork's type checker and TinyGo backend. This
is distinct from the already-implemented `*Varying[Struct]` pattern.

## n-body

- **Pattern**: varying scatter into `bodies[varyingJ]` plus symmetric
  back-write to the same slot from the inner pair loop in `advance()`
  and `energy()`.
- **Symptom**: `b2.x undefined (type lanes.Varying[*Planet] has no field
  or method x)` and 9 similar errors for every struct-field access on
  the `&bodies[varyingJ]` varying pointer.
- **Details**: [n-body/go-spmd/BLOCKER.md](n-body/go-spmd/BLOCKER.md)

## n-body-nosqrt

- **Pattern**: identical to n-body. Adds a `sqrtNewtonVarying` helper
  that converges per-lane under a break mask — the helper itself
  compiles cleanly in isolation; the blocker is purely the outer
  `Varying[*Planet]` field access.
- **Symptom**: same 13 `undefined field` errors as n-body.
- **Details**: [n-body-nosqrt/go-spmd/BLOCKER.md](n-body-nosqrt/go-spmd/BLOCKER.md)

## Required fix in the SPMD fork

To unblock both cells with one change:

1. `go/types` selector logic: auto-deref `Varying[*T]` field selectors to
   `Varying[fieldT]`, mirroring the existing `*Varying[T]` handling in
   `_ext_spmd.go`.
2. TinyGo backend: emit per-lane GEP + load/store for field access on
   `Varying[*T]`, plus masked scatter stores for write-back when lanes
   hold distinct pointers (the non-overlap guarantee is implicit in the
   inner-j-strictly-greater-than-i loop structure).

Once both land, `rm n-body/go-spmd/BLOCKER.md n-body-nosqrt/go-spmd/BLOCKER.md`
re-enables the benchmarks automatically; `TestCorrectness` and
`BenchmarkAll` pick them up without harness changes.
