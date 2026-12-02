## Why

The paired MVP 0 test proved HTTP behavior with gRPC TLS but did not prove that a real browser can call REST directly over trusted HTTPS from an allowed origin. The loopback certificate available during review was not trusted by Chromium.

## What Changes

- Add opt-in browser evidence on the existing isolated PostgreSQL and registered producer harness, with REST and a test page on distinct HTTPS loopback origins.
- Verify native browser TLS and CORS, equal list outcomes for different non-admin role identities with equal read grants, Member denial, and a same-bearer denial after committed removal of its final read grant.
- Keep synthetic state, private keys, tokens, browser profile and child process lifetimes inside the test boundary. Report a blocker if native scoped trust cannot be provisioned without changing machine trust.

## Capabilities

No new or modified application capabilities. This change verifies the existing auth-session/CORS policies and the ListUsers behavior from `refactor-permission-based-authorization`; it does not change them.

## Impact

Test-only work in `rest-orc`, coordinated with the existing `grpc-auth` isolated producer runner. No frontend application change, production TLS/CORS changes, credential reuse, dependency installation, browser certificate bypass, system trust changes or deployment. Audit compatibility remains tracked by `grpc-auth` change `fix-iam-seed-audit-compatibility`.
