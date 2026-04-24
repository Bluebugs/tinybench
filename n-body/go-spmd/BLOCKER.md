# n-body go-spmd: BLOCKED

**Status (2026-04-22):** Two original blockers are **resolved**:
1. `Varying[*Planet]` field access not implemented (resolved 2026-04-21 by `docs/superpowers/specs/2026-04-21-varying-pointer-field-access-design.md`).
2. `math.Sqrt(varying float64)` not supported (resolved 2026-04-22 by `docs/superpowers/specs/2026-04-22-lanes-fp-math-primitives-design.md`; the port now calls `lanes.Sqrt`).

The port type-checks and compiles cleanly. A **third blocker** remains: at runtime the binary produces `NaN` for both energy values instead of the expected `-0.169075164` / `-0.169078071`.

This is the **same root cause** as `n-body-nosqrt/go-spmd`'s NaN issue: SSA `lift()` promotes `Varying[T]` allocas (the per-pair accumulators `dvx`, `dvy`, `dvz`, `ej`) to phi-nodes BEFORE the SPMD predication pass runs. The Store instructions get deleted; the predication pass has nothing to mask. In partial-mask iterations of the inner pair loop (5 bodies × 4-wide AVX2 = 4/3/2/1 active lanes), inactive lanes compute `0 * Inf = NaN` (from `1.0 / distance` where distance is 0 on inactive lanes), and that NaN is unconditionally written into `acc[inactive_lane]`. `reduce.Add` then propagates NaN into the scalar energy.

A first attempt to fix this in `2026-04-21-varying-local-mask-threading-design.md` was reverted because the proposed lift guard exposed a latent TinyGo `createSPMDStore` bug with `Varying[byte]` (lane-count mismatch in scatter intrinsics). See that spec's "First attempt" section for full details.

## Symptom

```
$ go build -o /tmp/nb-go-bin ./n-body/go/main.go
$ /tmp/nb-go-bin 50000
-0.169075164
-0.169078071

$ PATH=../go/bin:$PATH GOEXPERIMENT=spmd \
    ../tinygo/build/tinygo build -opt=2 -llvm-features=+avx2 \
    -o /tmp/nb-spmd-bin n-body/go-spmd/main.go
$ /tmp/nb-spmd-bin 50000
NaN
NaN
```

## Reproducer

```bash
cd /home/cedric/work/SPMD/tinybench
PATH=$(pwd)/../go/bin:$PATH GOEXPERIMENT=spmd \
  ../tinygo/build/tinygo build -opt=2 -llvm-features=+avx2 \
  -o /tmp/nb-spmd-bin n-body/go-spmd/main.go
/tmp/nb-spmd-bin 50000
```

## Required fix (next attempt — broadened scope)

Two changes must land together:

1. **Lift guard** (the original fix from `2026-04-21-varying-local-mask-threading-design.md`): exclude `Varying[T]` allocas from `lift()` so the predication pass can thread masks.

2. **TinyGo `createSPMDStore` lane-count fix**: when the address operand is a `<N x ptr>` vector and the value operand is a `<M x T>` vector with M ≠ N, the scatter intrinsic must use M (the actual data lane count derived from the value type), not N (the default SPMD lane count from the loop context). This affects `Varying[byte]`, `Varying[int8]`, `Varying[int16]`.

A new spec/plan should brainstorm both fixes together. Likely a 2-part plan:
- Part A: Fix `createSPMDStore` (and `createSPMDLoad` symmetrically) to derive the address vector size from the value vector size.
- Part B: Apply the lift guard.

Without Part A, Part B regresses sub-int varying types (`to-upper`, `lo-clamp`, etc.). With both, `n-body` AND `n-body-nosqrt` unblock simultaneously.

---

## History

- **2026-04-13 to 2026-04-21** — first blocker: `Varying[*Planet]` field access not implemented. Resolved by the Varying[*Struct] field access feature.
- **2026-04-21** — second blocker: `math.Sqrt(Varying[float64])` not supported.
- **2026-04-22** — second blocker resolved by adding `lanes.Sqrt` (this commit). Third blocker surfaces: runtime NaN from unmasked varying-local writeback in partial-mask iterations. Same root cause as `n-body-nosqrt/go-spmd` — both unblock together once the varying-local mask threading fix lands.
