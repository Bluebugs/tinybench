# go-spmd Blockers

Benchmarks where the SPMD port is currently disabled because of a compiler
or runtime issue in the SPMD fork. Each entry links to the per-benchmark
`BLOCKER.md` with the reproducer, exact errors/wrong output, narrowing
notes, and required fix. Re-enable a benchmark by deleting its
`BLOCKER.md` once the listed fix lands in the fork.

Summary: **2 of 5** benchmarks are blocked.

After the 2026-04-21 `Varying[*T]` field access fix and the 2026-04-22
`lanes.Sqrt` addition, both remaining blockers now share the same root
cause: the varying-local mask threading bug in SSA `lift()`. Both
benchmarks unblock together once that fix lands (with its required
companion TinyGo `createSPMDStore` lane-count fix).

## n-body

- **First two blockers (resolved)**:
  1. `Varying[*Planet]` field access — fixed 2026-04-21.
  2. `math.Sqrt(Varying[float64])` not supported — fixed 2026-04-22 by
     adding `lanes.Sqrt`; the port now calls `lanes.Sqrt(distanceSquared)`.
- **Current (third blocker)**: same as `n-body-nosqrt` — runtime NaN
  from unmasked varying-local writeback in partial-mask iterations.
  Both benchmarks share this root cause and will unblock together.
- **Required fix**: see `n-body-nosqrt` entry below.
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
