# go-spmd Blockers

Benchmarks where the SPMD port is currently disabled because of a compiler
or runtime issue in the SPMD fork. Each entry links to the per-benchmark
`BLOCKER.md` with the reproducer, exact errors/wrong output, narrowing
notes, and required fix. Re-enable a benchmark by deleting its
`BLOCKER.md` once the listed fix lands in the fork.

Summary: **2 of 5** benchmarks are blocked.

The original shared blocker (`Varying[*T]` field access not implemented)
was resolved by the 2026-04-21 fork change, but each benchmark surfaced
a different follow-on issue. The two remaining blockers now have
unrelated root causes.

## n-body

- **Original (resolved)**: `Varying[*Planet]` field access not implemented
  — fixed by `docs/superpowers/specs/2026-04-21-varying-pointer-field-access-design.md`.
- **Current**: `math.Sqrt(Varying[float64])` not supported. `lanes.Sqrt`
  does not exist in the fork's `lanes` package; `math.Sqrt` only accepts
  uniform `float64`.
- **Fix**: add `lanes.Sqrt` to the fork (lowering to native SIMD sqrt
  via `@llvm.sqrt.vN...`), then update the port to call `lanes.Sqrt`
  instead of `math.Sqrt`.
- **Details**: [n-body/go-spmd/BLOCKER.md](n-body/go-spmd/BLOCKER.md)

## n-body-nosqrt

- **Original (resolved)**: same as n-body — `Varying[*Planet]` field access.
- **Diagnosis (2026-04-21)**: SSA `lift()` (a generic pre-SPMD pass)
  promotes `Varying[T]` allocas to phi-nodes BEFORE the SPMD predication
  pass runs, deleting Store instructions. The predication pass then has
  nothing to mask, and partial-mask `go for` iterations write inactive
  lanes' NaN/Inf values unconditionally into the accumulator. Confirmed
  via probe isolation in
  `docs/superpowers/specs/2026-04-21-varying-local-mask-threading-design.md`.
- **First fix attempt (2026-04-22, REVERTED)**: a one-line lift guard
  (skip varying allocas) unblocked n-body-nosqrt but exposed a latent
  TinyGo bug in `createSPMDStore` for `Varying[byte]` addresses
  (`@llvm.masked.scatter.v32i8.v4p0` — value lane count vs address
  lane count mismatch). Broke 13 compile + 8 run tests
  (`to-upper`, `lo-clamp`, etc.). Reverted.
- **Required fix (next attempt)**: two changes must land together —
  (a) the lift guard, AND (b) `createSPMDStore` lane-count derivation
  from the value vector type (not the loop's default int-width).
  Without (b), (a) regresses sub-int varying types.
- **Details**: [n-body-nosqrt/go-spmd/BLOCKER.md](n-body-nosqrt/go-spmd/BLOCKER.md)
