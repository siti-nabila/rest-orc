# IAM contract version alignment

Verified **13 November 2026, Asia/Jakarta**. Both consumers now pin
[`api-contracts v1.0.0-iam`](https://github.com/siti-nabila/api-contracts/tree/v1.0.0-iam),
commit `4ee137cb3ff164e9c3e48a9c5969296d5e68b44d`.
The `-iam` suffix identifies a pre-release version; Go resolves the explicit tag.

| Consumer | Previous pin | Current pin |
| --- | --- | --- |
| [grpc-auth](../../grpc-auth/go.mod) | v0.0.0-20261018073250-b4ad807ad5fa | v1.0.0-iam |
| [rest-orc](../go.mod) | v0.0.0-20261023084653-d32fd5c1bab4 | v1.0.0-iam |

The downloaded tag's VCS origin matches the GitHub tag commit. Its `pb/` and
`pkg/` directories are byte-identical to the previous REST pin; the workspace
contract checkout remains at `d32fd5c1bab47d898ef63c01816b521ce7480b3c`.
Both sources provide `profilev1.Profile.CountryCode`. grpc-auth's previous pin
did not, which caused its standalone build failure. No generated contract or
application source was changed for this alignment.

`go get` and `go mod tidy` updated each consumer's go.mod/go.sum. Tidy removed
obsolete checksums and unused requirements and normalized direct/indirect
classification; other dependency versions were not upgraded. Neither parent
workspace configuration nor private runtime configuration was edited.

## Verification

Go **1.26.2**, cache `/tmp/rest-orc-go-cache`. Standalone commands used
`GOWORK=off`; workspace commands explicitly selected the existing parent
`/Users/bleki/Desktop/mini-projects/go.work`.

| Check | grpc-auth | rest-orc |
| --- | --- | --- |
| Focused standalone suites | 663 tests / 19 packages PASS | 1,705 tests / 10 packages PASS |
| Full standalone suite | 3,673 tests / 115 packages PASS | 5,975 tests / 174 packages PASS |
| Full workspace suite | 3,673 tests / 115 packages PASS on uncached rerun | 5,975 tests / 174 packages PASS |
| go build ./..., both modes | PASS | PASS |
| go vet ./..., both modes | PASS | PASS |
| make build, both modes | PASS | PASS |
| Standalone go list -m api-contracts | v1.0.0-iam | v1.0.0-iam |
| Standalone go mod verify | PASS | PASS |

Makefile builds used temporary BIN_DIR overrides under
`/tmp/iam-contract-release-build`; servers were not launched or restarted.
No PostgreSQL opt-in suite, live database operation, Docker, migration or new
Postman acceptance run was performed. The [91/91 live acceptance evidence](iam-live-acceptance-evidence.md)
remains the dated observation of its original version set, not a newly executed
result for this tag.

The first REST standalone test attempt was blocked by the sandbox's loopback
listener restriction in httptest. It passed after granting the test process
local-listener access. The initial backend workspace suite had an intermittent
`snapshot lease leaked` failure in the effective-permissions cancellation case.
The focused TestEffectivePermissions suite then passed 20 repetitions, and a
full workspace rerun with `-count=1` passed. No cleanup code or assertion was
changed to hide that result; the intermittent failure remains a separate
verification concern if it recurs.
