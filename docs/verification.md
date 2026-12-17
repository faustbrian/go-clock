# Verification

[Documentation index](README.md)

Run `scripts/check.sh` from the repository root. It runs `go vet`, the tests
with race detection, the glippy lint in `.glippy.toml`, govulncheck and gosec,
with tool versions pinned in `tools/go.mod`. CI runs the same script, repeats
the `./manual` concurrency tests, runs a short fuzz smoke per `./manual` fuzz
target, scans for secrets with gitleaks and checks pull requests for
incompatible API changes. See [CONTRIBUTING.md](../CONTRIBUTING.md).

Race stress uses 32 concurrent lifecycle workers plus a shutdown race spanning
advance, reset, stop, wait, callback, cancellation, jump, and shutdown. Fuzz
smoke covers bounded operation sequences, the complete signed duration domain,
callback panic and reentrancy, cancellation, and resource limits. Leak checks
repeat callback drain and shutdown paths. Benchmark baselines are documented
in [performance.md](performance.md).

Hosted GitHub Actions are the final external verification after local work is
complete; they are not used as a reason to stop local implementation.

The final resource audit added immediate removal of reset/stopped heap entries
and an explicit cap on outstanding advancement waiters. Regression tests prove
both bounds while callbacks are active. Representative downstream verification
is recorded in [integration.md](integration.md).

The resource audit also added direct Go `time` differential checks, JSON
monotonic-loss proof, a timer/ticker/callback synctest composition test,
explicit wall/monotonic jump scenarios, a blocking repeated race-stress target,
and cold/contended benchmark baselines.

## Requirement evidence matrix

| Audit area | Authoritative evidence |
| --- | --- |
| Timer/ticker states and boundary durations | `docs/state-machines.md`; `TestTimerStopResetAndDrainLifecycle`; `TestDurationOverflowAndUnderflowAreRejected`; `TestResetErrorsPreserveLifecycleState` |
| Go standard-library alignment | `TestSystemTimerAndCallbackDifferentialAgainstTime`; system lifecycle and invalid-input tests; `docs/compatibility.md` |
| Ordering and callback reentrancy | `TestAdvanceFiresEventsByTimestampThenRegistration`; nested waiter association tests; `TestCallbackCanStopAndResetAdditionalClockWork`; callback create/wait tests |
| Waiter quiescence and recursion limits | `TestInternalNestedWaiterIncludesLaterSameInstantCallback`; request-relative result tests; work-limit fan-out tests |
| Concurrency, panic, shutdown, and leaks | repeated concurrency and leak tests in CI; race detection; callback panic tests; internal heap-release tests |
| Wall, monotonic, persistence, and synctest | independent jump tests; JSON round-trip test; `clocktest` bubble suites; semantic guide and compatibility matrix |
| Resource and observation budgets | active/waiter/work-limit tests; tag boundary tests; bounded observation type; security scan |
| Release and observation transitions | Close/Shutdown release and concurrency tests; observed sleep, ticker, and callback transition tests |
| Fuzz, compatibility, and performance | CI fuzz smoke; API compatibility check on pull requests; `docs/performance.md` |
| Static analysis | glippy lint in `.glippy.toml`, including nil-flow; gosec; govulncheck |

The test names above are stable executable contracts, not line-coverage
proxies.
