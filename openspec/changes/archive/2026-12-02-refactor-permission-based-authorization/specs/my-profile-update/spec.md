# my-profile-update Delta

## MODIFIED Requirements

### Requirement: Preserve secure transport and existing REST contracts

UpdateProfile SHALL reuse the configured authenticated connection and preserve user bearer, one environment-owned service credential, verified TLS, locale, existing metadata, earlier parent deadline, and cancellation. It SHALL follow the existing http-error-mapping contract without application retries, credential leakage, new identity claims, or per-request connections. Existing public auth, GET Me, and ListUsers URL, response and browser behavior SHALL remain unchanged. ListUsers authorization SHALL follow `iam-users-list-authorization`.

#### Scenario: Secure ordered calls over one connection

- **WHEN** a valid update traverses the configured transport
- **THEN** one Me precedes one UpdateProfile on the reused connection with the correct full method, original user metadata, one configured service token, and verified TLS

#### Scenario: Downstream failure and cancellation

- **WHEN** Me or UpdateProfile returns a structured field error with explicit status, authorization denial, dependency failure, timeout, or cancellation
- **THEN** existing safe status/code/locale/retry-guidance mapping is preserved, including explicit non-400 field errors
- **AND** no retry, fallback identity/profile, or later mutation follows a failed authentication

#### Scenario: Regression and concurrent isolation

- **WHEN** existing Register/Login/GET Me/ListUsers requests or concurrent profile requests execute after route registration
- **THEN** their route shapes, public/admin policies, RPC counts, context propagation, and request-data isolation remain intact
- **AND** neither duplicate authentication nor a new unversioned/profile route alias is introduced
