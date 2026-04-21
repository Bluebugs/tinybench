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
- **Current**: port compiles cleanly AND produces a working native AVX2
  binary, but at runtime produces `NaN` for both energy values (expected
  `-0.169075164` / `-0.169078071`). Root cause likely a tail-mask NaN
  leak, a `sqrtNewtonVarying` divergence, or a scatter-store mask gap.
- **Fix**: diagnose whether the NaN originates in the varying Newton
  iteration, the partial-mask reductions on the 5-body / 4-wide loop,
  or the symmetric scatter-store back-write. A minimal isolation test
  (varying sqrt alone, or pair-loop alone with simpler arithmetic)
  would narrow it.
- **Details**: [n-body-nosqrt/go-spmd/BLOCKER.md](n-body-nosqrt/go-spmd/BLOCKER.md)
