# n-body-nosqrt go-spmd: BLOCKED

**Status (2026-04-22):** First fix attempt (`docs/superpowers/specs/2026-04-21-varying-local-mask-threading-design.md`) was **reverted** because it triggered a latent TinyGo backend bug (see "First attempt" below). The original NaN bug remains unresolved.

The port type-checks cleanly AND compiles to a native AVX2 binary, but produces `NaN` for both energy values instead of the expected `-0.169075164` / `-0.169078071`.

## Root cause (confirmed via probe isolation, 2026-04-21)

Compiler bug — varying-local compound assignments (`acc += expr`) inside partial-mask `go for` iterations don't get masked at writeback. Inactive lanes' `0 * Inf = NaN` values are written unconditionally into `acc[inactive_lane]`, then `reduce.Add(acc)` propagates the NaN.

Specifically: SSA `lift()` (a generic pre-SPMD pass) promotes `Varying[T]` allocas to phi-nodes and deletes the Store instructions. The SPMD predication pass runs AFTER lift and only converts `*ssa.Store` → `*ssa.SPMDStore` with mask. After lift, no Store remains for the predication pass to mask.

## Symptom

```
$ go build -o /tmp/nbns-go-bin ./n-body-nosqrt/go/main.go
$ /tmp/nbns-go-bin 50000
-0.169075164
-0.169078071

$ PATH=../go/bin:$PATH GOEXPERIMENT=spmd \
    ../tinygo/build/tinygo build -opt=2 -llvm-features=+avx2 \
    -o /tmp/nbns-spmd-bin n-body-nosqrt/go-spmd/main.go
$ /tmp/nbns-spmd-bin 50000
NaN
```

(Second print may not reach if Newton iteration in the second pass hangs on NaN inputs.)

## First attempt (2026-04-22, REVERTED)

The natural fix — exclude `Varying[T]` allocas from `lift()` so their stores survive to the predication pass — was implemented (commits `238e6bd`, `68a5c87` in x-tools-spmd; `c7d976a` in tinygo) and the n-body-nosqrt-specific tests passed. But the regression sweep revealed a latent TinyGo bug: `createSPMDStore` for `Varying[byte]` addresses emits `@llvm.masked.scatter.v32i8.v4p0` — value vector has 32 byte lanes (AVX2 byte-width) but the address vector has only 4 pointer lanes (default int-width SPMD lane count). LLVM verifier rejects.

This broke 13 compile tests and 8 run tests (`to-upper`, `lo-clamp`, etc. — all SPMD code using sub-int varying types). Fix was reverted; baseline restored.

**See revert commits:**
- `7b35f48` x-tools-spmd: Revert "fix: prevent lanes.Varying[T] allocas from being lifted to phi-nodes"
- `2d6d235` x-tools-spmd: Revert "test: add failing test for Varying[T] alloca lift bug ..."
- `c4c424c` tinygo: Revert "test: add TDD red baseline for varying-local mask threading ..."

## Required fix (next attempt — broadened scope)

Two changes must land together:

1. **Lift guard** (the original fix from spec `2026-04-21-varying-local-mask-threading-design.md`): exclude varying allocas from lift so the predication pass can thread masks. Per-element-type narrowing won't work because n-body-nosqrt uses Varying[float64] and the to-upper / lo-clamp regressions are byte-width — they need different fixes.

2. **TinyGo `createSPMDStore` lane-count fix**: when the address operand is a `<N x ptr>` vector and the value operand is a `<M x T>` vector with M ≠ N, the scatter intrinsic must use M (the actual data lane count derived from the value type), not N (the default SPMD lane count from the loop context). This affects all sub-int varying types (`Varying[byte]`, `Varying[int8]`, `Varying[int16]`).

Diagnosis of the byte-scatter bug:
- Looking at `tinygo/compiler/spmd.go createSPMDStore`, the lane count likely comes from `b.spmdLoopState` / `loop.LaneCount` (default int-width: 4 on AVX2).
- For a value of type `<32 x i8>`, the address vector should have 32 elements, not 4.
- Either the per-lane GEP construction needs to use the value's element count, or the address must be widened/repeated.

A new spec/plan should brainstorm both fixes together. Likely a 2-part plan:
- Part A: Fix `createSPMDStore` (and `createSPMDLoad` symmetrically) to derive the address vector size from the value vector size.
- Part B: Apply the lift guard.

Without Part A, Part B regresses to-upper et al. With both, n-body-nosqrt unblocks.

## Reproducer

```bash
cd /home/cedric/work/SPMD/tinybench
PATH=$(pwd)/../go/bin:$PATH GOEXPERIMENT=spmd \
  ../tinygo/build/tinygo build -opt=2 -llvm-features=+avx2 \
  -o /tmp/nbns-spmd-bin n-body-nosqrt/go-spmd/main.go
/tmp/nbns-spmd-bin 50000
```

---

## History

- **2026-04-13 to 2026-04-21** — original blocker: type checker rejected `b2.x` etc. on `Varying[*Planet]` receivers. Resolved by `docs/superpowers/specs/2026-04-21-varying-pointer-field-access-design.md`.
- **2026-04-21 forward** — second blocker: NaN runtime output from unmasked varying-local writeback in partial-mask iterations. Diagnosis spec at `docs/superpowers/specs/2026-04-21-varying-local-mask-threading-design.md`.
- **2026-04-22** — first attempt reverted; latent TinyGo `createSPMDStore` lane-count bug surfaced. Next attempt requires both the lift guard AND the createSPMDStore fix.
