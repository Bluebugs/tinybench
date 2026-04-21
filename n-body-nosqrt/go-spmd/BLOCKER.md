# n-body-nosqrt go-spmd: BLOCKED

**Status (2026-04-21):** Original blocker (`Varying[*Planet]` field access not implemented) is **resolved** by the fork change documented at `docs/superpowers/specs/2026-04-21-varying-pointer-field-access-design.md`. The port now type-checks cleanly AND compiles to a native AVX2 binary.

A **different blocker** surfaced after the fix: the compiled binary runs but produces `NaN` for both energy values instead of the expected `-0.169075164` / `-0.169078071`.

**Symptom:**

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
NaN
```

**Pattern:** The SPMD port compiles cleanly — `&bodies[j].x`, `.mass`, `.vx += ...` all type-check and lower to per-lane GEPs + gather/scatter through the new Case D. The runtime produces NaN, meaning somewhere in the vectorized execution:

- a divide-by-zero happens on some lane (e.g., distance = 0 for inactive lanes where `j >= nbodies` in the tail iteration), AND
- the NaN propagates through `reduce.Add` into the scalar energy.

With N=5 bodies on a 4-wide AVX2 f64 register, the inner loop has 4/3/2/1 iterations — the last three are partial-mask. Possible root causes:

1. **Tail-mask NaN leak**: inactive lanes compute `distance = 0`, then `1.0/distance = inf`, `inf * 0 = NaN`, which `reduce.Add` propagates. A properly-masked path would zero out inactive lanes before the reduction.
2. **Varying Newton iteration divergence**: `sqrtNewtonVarying` may not converge correctly when some lanes have `delta * delta <= tolSq` early. The `reduce.All` convergence check might be wrong, OR the break-mask handling might emit values from diverged lanes.
3. **Scatter-store to `bodies[j]` for inactive lanes**: if the scatter mask isn't properly propagated, inactive lanes might write to arbitrary `bodies[j]` entries (buffer overflow or wrong data).

**Narrowing done so far:**

- `n-body-nosqrt/go-spmd/main.go` compiles cleanly with the Task 1-8 fork changes. No type-checker or LLVM verifier errors.
- `/tmp/nbns-spmd-bin` runs to completion (no crash); just produces wrong output.
- The scalar `go/main.go` reference output is `-0.169075164` / `-0.169078071` — finite, not NaN.

**Reproducer:**

```bash
cd /home/cedric/work/SPMD/tinybench
PATH=$(pwd)/../go/bin:$PATH GOEXPERIMENT=spmd \
  ../tinygo/build/tinygo build -opt=2 -llvm-features=+avx2 \
  -o /tmp/nbns-spmd-bin n-body-nosqrt/go-spmd/main.go
/tmp/nbns-spmd-bin 50000
```

**Next steps:** Isolate whether the NaN originates in:

1. `sqrtNewtonVarying` (simplest — add a debug `lanes.Count[float64]`-wide reduction to check if it returns finite values on a synthetic `Varying[float64]` input).
2. The tail-iteration mask (a 5-body loop with lane-count 4 means the last inner iteration has only 1 active lane; if mask threading at `reduce.Add` treats inactive lanes as contributing `NaN`/`Inf`, the total is NaN).
3. The scatter-store back-write.

A minimal reproducer (varying sqrt in isolation, no scatter) would isolate root cause. Once the specific component is fixed in the fork, delete this `BLOCKER.md`.

---

## History

- **2026-04-13 to 2026-04-21** — original blocker: type checker rejected `b2.x` etc. on `Varying[*Planet]` receivers. Resolved by `docs/superpowers/specs/2026-04-21-varying-pointer-field-access-design.md`.
- **2026-04-21 forward** — new blocker: port compiles but produces NaN at runtime. Root cause TBD (tail-mask NaN leak, sqrtNewtonVarying divergence, or scatter-store mask issue).
