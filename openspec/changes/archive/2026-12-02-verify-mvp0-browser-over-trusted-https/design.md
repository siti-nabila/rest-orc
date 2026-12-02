# Design

## Context

`test/integration/mvp0/runner_test.go` assembles REST with production routing and uses a loopback HTTP listener for its Go client. It dials the registered producer with a test CA and gRPC `auth.test` verification. This proves neither browser trust of the REST endpoint nor native browser CORS. The existing browser-origin policy requires an exact HTTPS origin.

## Goals / Non-Goals

- Prove direct Chromium HTTPS requests from an allowed test page to the REST origin, on synthetic accounts and a disposable verified PostgreSQL schema.
- Do not change application behavior, trust outside the test, frontend routes, deployment configuration or captured user data.

## Decisions

1. **Reuse the paired test path.** Start REST with the existing assembled app and synthetic config. Add opt-in, ephemeral HTTPS listeners on loopback for the app and a minimal page at a distinct origin. Allow exactly the page's HTTPS origin before app startup. The page executes ordinary credentialed API-origin requests with `Authorization: Bearer …` for reads; no same-origin proxy, network interception or CORS overrides. The existing Go test can prepare credentials and commit the role change; the browser, not the Go client, must perform acceptance reads.
2. **Native, scoped certificate validation.** Use a temporary test CA and short-lived leaf certificates with matching loopback SANs, private files scoped to the fixture, and a disposable browser environment that natively trusts that CA only within its own trust scope (or an already-trusted approved loopback certificate). Confirm that both connections pass ordinary HTTPS hostname/chain checks before running the scenario. `ignoreHTTPSErrors`, `--ignore-certificate-errors`, SPKI exemptions, global trust modifications and dependency installs are not alternatives. If installed Chromium/platform tools offer no scoped trust mechanism, stop as blocked and request a suitable isolated browser environment.
3. **Assert authorization and CORS separately.** Verify two non-2 identities with equal read grants get equivalent list results; Member without read gets visible HTTP 403; final grant removal denies GET on a previously successful bearer while `Me` still succeeds. A different unlisted HTTPS origin must not be allowed to read the protected response. Confirm real browser preflight and direct REST destination; distinguish network/TLS/CORS rejection from a readable HTTP authorization response.
4. **Bound the fixture.** Pass only synthetic connection settings to the browser test; no application config or DSN. Keep tokens out of URLs, process arguments and persisted logs/traces. Close owned sockets/children, remove private test material and record sanitized statuses and browser/version. Existing production proxy, TLS and CORS options are unchanged.

## Risks / Trade-offs

- Playwright contexts alone do not necessarily scope native certificate trust. Verify the platform mechanism rather than infer it from a disposable profile. Browser absence or trust failure is a blocker, not a pass from Go HTTP fixtures.
- Loopback validation is not deployment evidence for production DNS, origins, real accounts or rollout compatibility.
