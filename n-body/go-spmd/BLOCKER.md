# n-body go-spmd: BLOCKED

**Status (2026-04-21):** Original blocker (`Varying[*Planet]` field access not implemented) is **resolved** by the fork change documented at `docs/superpowers/specs/2026-04-21-varying-pointer-field-access-design.md`. The port now type-checks cleanly — `b2.x`, `b2.mass`, `b2.vx += ...` all compile.

A **different blocker** surfaced after the fix: `math.Sqrt(varying float64)` is not supported. `lanes.Sqrt` is not yet provided by the fork's `lanes` package, and `math.Sqrt` only accepts `uniform float64`.

**Symptom:**

```
n-body/go-spmd/main.go:35:26: cannot use distanceSquared (variable of type lanes.Varying[float64]) as float64 value in argument to math.Sqrt: cannot assign varying expression to uniform variable
n-body/go-spmd/main.go:69:26: cannot use dx * dx + dy * dy + dz * dz (value of type lanes.Varying[float64]) as float64 value in argument to math.Sqrt: cannot assign varying expression to uniform variable
```

**Pattern:** `math.Sqrt` called with a varying argument inside the inner SPMD pair loop — in `advance()` (line 35) and `energy()` (line 69).

**Reproducer:**

```bash
cd /home/cedric/work/SPMD/tinybench
PATH=$(pwd)/../go/bin:$PATH GOEXPERIMENT=spmd \
  ../tinygo/build/tinygo build -opt=2 -llvm-features=+avx2 \
  -o /tmp/nb-spmd-bin n-body/go-spmd/main.go
```

**Next steps:**

Either:

1. **Add `lanes.Sqrt(Varying[float64]) Varying[float64]`** to the fork's `lanes` package, with TinyGo backend lowering to the appropriate SIMD sqrt instruction (`@llvm.sqrt.vNf64` or `vsqrtpd` on x86 / `f64x2.sqrt` / `f32x4.sqrt` on WASM). Then change the port to call `lanes.Sqrt` instead of `math.Sqrt`. The `n-body-nosqrt` port's `sqrtNewtonVarying` demonstrates a user-space alternative, but a native intrinsic is faster and cleaner.

2. **Port to Newton iteration inline** (mirroring `n-body-nosqrt/go-spmd/main.go`). Correct output is available in the `go` (scalar) variant for reference: `-0.169075164` / `-0.169078071` for args=50000. But this would make n-body redundant with n-body-nosqrt — prefer option 1.

Option 1 is tracked as follow-up work. Delete this `BLOCKER.md` once `lanes.Sqrt` lands and the port is updated.

---

## History

- **2026-04-13 to 2026-04-21** — original blocker: type checker rejected `b2.x` etc. on `Varying[*Planet]` receivers. Resolved by `docs/superpowers/specs/2026-04-21-varying-pointer-field-access-design.md`.
- **2026-04-21 forward** — new blocker: missing `lanes.Sqrt`.
