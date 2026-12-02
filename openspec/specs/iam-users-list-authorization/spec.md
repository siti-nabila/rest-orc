# IAM Users List Authorization Specification

## Purpose

Define the REST authorization and method handling for the versioned Users collection without relying on numeric roles.

## Requirements

### Requirement: Users collection authorizes by current exact permission
The existing `GET /api/v1/users` and framework-standard HEAD SHALL require one verified, unrestricted bearer principal and exact `iam.user.read=true` from its Me result before ListUsers dispatch. False or missing grants SHALL deny; no role code, role ID, role name, role-only bypass, caller claim, cookie or inferred grant SHALL substitute. The producer's current decision SHALL remain authoritative after the REST check. Existing URLs, query parameters including numeric role filters, cursor behavior, safe response, cache and browser contracts SHALL remain unchanged.

#### Scenario: Equal grants and different roles
- **WHEN** verified unrestricted actors with different role codes have the same exact read grant and equivalent resource conditions
- **THEN** each reaches the existing ListUsers operation without a numeric admin role requirement, with unchanged response semantics.

#### Scenario: Role without read grant or principal unavailable
- **WHEN** an actor with role `2` lacks the exact read grant, an actor is restricted, or verification fails
- **THEN** no ListUsers RPC or private success is returned; authorization, authentication and dependency failures retain their established error classes.

#### Scenario: Authority changes after Me
- **WHEN** Me advertises read access but the producer denies the current ListUsers snapshot
- **THEN** REST returns the denial without retry, fallback or an empty success.

#### Scenario: Coexist with other collection methods
- **WHEN** the frontend issues allowed OPTIONS or invokes public Register/Login, or an actor invokes POST Users with its own create grant
- **THEN** their current preflight/authentication and command policies stay independent of the Users read permission, and the exact GET/HEAD policy does not cover sibling routes.

### Requirement: Unsupported methods do not use a Users authorization gate
When the router matches a registered versioned Users path but not the requested method, REST SHALL return HTTP 405 with the router's `Allow` header and a safe error envelope with code `MNA`, without Me or a business RPC. Unmatched paths SHALL retain 404. Existing CORS preflight and registered route policies SHALL NOT change; this behavior SHALL NOT change method errors outside the Users routes.

#### Scenario: Unsupported method on a registered Users path
- **WHEN** a caller uses an unsupported method on the Users collection or a registered Users subpath, and CORS does not handle the request
- **THEN** REST returns 405 with `Allow`, without bearer verification, a business RPC, or a role check.

#### Scenario: No matching Users path or different feature
- **WHEN** a caller addresses an unregistered Users path or a route outside Users
- **THEN** REST preserves the existing non-Users behavior and returns 404 for an unmatched Users path.
