# BLOCKER: n-body-nosqrt go-spmd

## Symptom

Compiler rejects field access on `Varying[*Planet]`: `b2.x undefined (type lanes.Varying[*Planet] has no field or method x)`.

## Pattern

Same as `n-body/go-spmd` (Task 8). Inside `go for jRel := range nbodies - i - 1`, `j` is varying, so `&bodies[j]` yields `Varying[*Planet]`. Field access on `Varying[*T]` (auto-deref through a varying pointer) is not implemented in the SPMD fork's type checker or TinyGo backend. This blocks all symmetric pair-loop patterns.

Additionally, `sqrtNewtonVarying` adds a second concern — an inner `for` loop containing `reduce.All(...)` as its break condition, exercising the break-mask predication path for a varying-bool convergence check.

## Reproducer

```bash
cd /home/cedric/work/SPMD/tinybench
PATH=$(pwd)/../go/bin:$PATH GOEXPERIMENT=spmd \
  ../tinygo/build/tinygo build -opt=2 -llvm-features=+avx2 \
  -o /tmp/nbns-spmd-bin n-body-nosqrt/go-spmd/main.go
```

## Compiler Errors

```
n-body-nosqrt/go-spmd/main.go:48:19: b2.x undefined (type lanes.Varying[*Planet] has no field or method x)
n-body-nosqrt/go-spmd/main.go:49:19: b2.y undefined (type lanes.Varying[*Planet] has no field or method y)
n-body-nosqrt/go-spmd/main.go:50:19: b2.z undefined (type lanes.Varying[*Planet] has no field or method z)
n-body-nosqrt/go-spmd/main.go:54:19: b2.mass undefined (type lanes.Varying[*Planet] has no field or method mass)
n-body-nosqrt/go-spmd/main.go:55:19: b2.mass undefined (type lanes.Varying[*Planet] has no field or method mass)
n-body-nosqrt/go-spmd/main.go:56:19: b2.mass undefined (type lanes.Varying[*Planet] has no field or method mass)
n-body-nosqrt/go-spmd/main.go:58:7: b2.vx undefined (type lanes.Varying[*Planet] has no field or method vx)
n-body-nosqrt/go-spmd/main.go:59:7: b2.vy undefined (type lanes.Varying[*Planet] has no field or method vy)
n-body-nosqrt/go-spmd/main.go:60:7: b2.vz undefined (type lanes.Varying[*Planet] has no field or method vz)
n-body-nosqrt/go-spmd/main.go:83:19: b2.x undefined (type lanes.Varying[*Planet] has no field or method x)
n-body-nosqrt/go-spmd/main.go:84:19: b2.y undefined (type lanes.Varying[*Planet] has no field or method y)
n-body-nosqrt/go-spmd/main.go:85:19: b2.z undefined (type lanes.Varying[*Planet] has no field or method z)
n-body-nosqrt/go-spmd/main.go:88:23: b2.mass undefined (type lanes.Varying[*Planet] has no field or method mass)
```

## Narrowing Done

- **Varying[*T] field access (primary blocker)**: Confirmed. `&bodies[j]` where `j` is `Varying[int]` → `Varying[*Planet]` → `.x` rejected by go/types and TinyGo. Identical to n-body Task 8 blocker.
- **`sqrtNewtonVarying` helper (secondary concern)**: COMPILES CLEANLY in isolation. A minimal file with the Newton loop (`reduce.All(delta*delta <= tolSq)` as the break condition) produced only a linker error (no `main.main`) — no type errors. `reduce.All` on a `Varying[bool]` is supported. `lanes.Abs` is absent in the fork; the `delta*delta <= tol*tol` fallback is viable and type-checks correctly.
- **`go for` nested inside a plain `for` (outer convergence loop)**: The `sqrtNewtonVarying` helper does NOT use `go for` inside its plain `for` — it relies on scalar control flow with a `reduce.All` break. This is valid SPMD style and compiles cleanly.

## Next Steps

The SPMD fork needs:
1. **`Varying[*T]` field auto-deref** in go/types (`*_ext_spmd.go`) and TinyGo backend (per-lane GEP + load for each field access). This is the load-bearing fix for both `n-body` and `n-body-nosqrt`.
2. Once (1) lands, the write-back scatter (`b2.vx += ...`) also needs per-lane masked stores, which is architecturally harder than reads.
3. `sqrtNewtonVarying` needs no additional fork changes — it is ready to use once the outer loop compiles.
