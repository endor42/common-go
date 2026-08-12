# Organisation-Bound Public Resource IDs

## Problem

The API exposes resources using public IDs based on UUIDv7. Internally, resources belong to an organisation through an internal organisation ID:

```text
resource.org_id → organisation.id
```

The organisation also has a public UUID:

```text
organisation.public_id
```

The JWT contains the organisation's public ID:

```text
token.org = organisation.public_id
```

For a request such as:

```text
GET /resources/<resource-public-id>
```

the API would normally need to query MySQL to determine the resource's internal `org_id`, resolve the organisation's public ID, and compare it with `token.org`.

The goal is to avoid this database operation at the initial RBAC/gatekeeper stage.

> Determine whether a resource could belong to the organisation in the JWT using only the JWT and resource public ID, without querying the database.

---

## Proposed Solution

Create an **organisation fingerprint** derived from the organisation's public ID and embed it into the public resource identifier.

Instead of:

```text
<UUIDv7>
```

use a compound identifier:

```text
<organisation-fingerprint>-<UUIDv7>
```

For example:

```text
ABCD123456789012-0198F3A1-7B42-7C91-A81C-123456789ABC
^^^^^^^^^^^^^^^^
organisation fingerprint
```

The fingerprint is generated using:

```text
HMAC-SHA-256(server-secret, organisation.public_id)
```

and the first 64 bits (16 hexadecimal characters) are used.

---

## Why HMAC Instead of a Plain Hash?

A simple approach would be:

```text
SHA256(organisation.public_id)
```

However, because the organisation public ID is known to clients, an attacker could potentially calculate hashes of candidate organisation IDs and determine the relationship between a fingerprint and an organisation.

Instead:

```text
HMAC-SHA256(secret, organisation.public_id)
```

requires knowledge of a server-side secret.

Therefore:

```text
organisation.public_id
        │
        ▼
 HMAC-SHA256(secret)
        │
        ▼
64-bit fingerprint
```

The fingerprint acts as a **keyed pseudonym** rather than a publicly reproducible hash.

---

## Recommended Identifier Layout

Use:

```text
<64-bit HMAC fingerprint>-<UUIDv7>
```

Example:

```text
ABCD123456789012-0198F3A1-7B42-7C91-A81C-123456789ABC
^^^^^^^^^^^^^^^^
     64 bits
```

Where:

| Component | Size | Purpose |
|---|---:|---|
| Organisation fingerprint | 64 bits | Identifies the organisation namespace |
| UUIDv7 | 128 bits | Resource uniqueness and time ordering |
| Total | 192 bits | Public compound identifier |

The UUIDv7 portion remains a **normal, unmodified UUIDv7**.

This is preferable to modifying UUIDv7 itself because existing UUIDv7 libraries can continue to be used.

---

## Request Flow

### 1. Organisation creation

The organisation receives a public UUID:

```text
organisation.id        = 847293
organisation.public_id = 0198F3A1-...
```

The API derives:

```text
HMAC-SHA256(secret, organisation.public_id)
        ↓
ABCD123456789012
```

### 2. Resource creation

The resource internally retains the normal ownership relationship:

```text
resource.id     = UUIDv7
resource.org_id = 847293
```

Its public ID is constructed as:

```text
ABCD123456789012-<UUIDv7>
```

### 3. API request

The JWT contains:

```text
token.org = 0198F3A1-...
```

The API calculates:

```text
HMAC-SHA256(secret, token.org)
        ↓
ABCD123456789012
```

It then extracts the fingerprint from the resource ID:

```text
ABCD123456789012-0198F3A1-...
^^^^^^^^^^^^^^^^
```

The API can now compare the two values entirely in memory.

No MySQL query is required for this initial check.

---

## Gatekeeper Flow

```text
                         HTTP Request
                              │
                              ▼
                     ┌─────────────────┐
                     │ Validate JWT    │
                     └────────┬────────┘
                              │
                              ▼
                    token.org = public ID
                              │
                              ▼
                    HMAC(token.org)
                              │
                              ▼
                     ABCD123456789012
                              │
                              │
            ┌─────────────────┴──────────────────┐
            │                                    │
            ▼                                    ▼
   Resource public ID                    Extract fingerprint
   ABCD123456789012-...                  ABCD123456789012
            │                                    │
            └────────────────┬───────────────────┘
                             ▼
                         Compare
                             │
                    ┌────────┴────────┐
                    │                 │
                 mismatch           match
                    │                 │
                    ▼                 ▼
                   403        Continue to normal
                             RBAC / DB checks
```

---

## Security Model

The fingerprint should be treated as a **cheap tenant/organisation gatekeeper**, not as the sole authorisation mechanism.

Recommended logic:

```text
if resource_fingerprint != jwt_org_fingerprint:
    reject immediately

otherwise:
    continue with normal authorisation
```

The second stage remains authoritative.

This means a fingerprint collision would result in a false positive at the cheap gate, but the authoritative RBAC check would still prevent access.

Do **not** implement the security model as:

```text
fingerprint matches → automatically authorised
```

Instead:

```text
fingerprint mismatch → definitely reject
fingerprint match     → continue checking
```

This distinction is important.

---

## Why 64 Bits?

A 32-bit fingerprint gives only:

```text
2^32 ≈ 4.3 billion
```

possible values.

Although that sounds large, collisions become increasingly relevant as the number of organisations grows due to the birthday paradox.

A 64-bit fingerprint provides:

```text
2^64 ≈ 18.4 quintillion
```

possible values.

This makes accidental collisions extraordinarily unlikely even with millions of organisations.

Therefore:

```text
ABCD123456789012
^^^^^^^^^^^^^^^^
     64 bits
```

is the recommended size.

---

## Database Model

The internal database model does not need to change.

For example:

```text
organisation
┌────────────────────┐
│ id                 │  ← internal ID
│ public_id          │  ← UUIDv7
└─────────┬──────────┘
          │
          │ FK
          ▼
resource
┌────────────────────┐
│ id                 │  ← UUIDv7
│ org_id             │  ← internal FK
│ ...                │
└────────────────────┘
```

The organisation fingerprint is primarily an **API/public identifier concern**.

The database continues to use:

```text
resource.org_id
```

for authoritative ownership.

This preserves normal relational modelling and avoids coupling the database schema to the public identifier scheme.

---

## Advantages

### 1. No database lookup for the initial organisation check

The gatekeeper requires only:

- JWT validation
- HMAC calculation
- fingerprint extraction
- constant-time comparison

This makes the check extremely cheap.

### 2. Protects the database from abusive requests

An attacker repeatedly requesting:

```text
GET /resources/<random-ID>
```

cannot force a database lookup simply to determine whether the resource belongs to the caller's organisation.

Requests with a different fingerprint can be rejected immediately.

### 3. Internal organisation IDs remain private

The public identifier contains no internal organisation ID.

The internal relationship remains:

```text
resource.org_id → organisation.id
```

### 4. The fingerprint does not reveal the organisation ID

Because HMAC uses a server-side secret, the fingerprint cannot be reproduced without that secret.

### 5. UUIDv7 remains unchanged

The actual resource UUID remains a standard UUIDv7.

### 6. Retains UUIDv7 benefits

The UUIDv7 portion continues to provide:

- very large uniqueness space
- timestamp ordering
- good database index locality compared with completely random UUIDs

### 7. Easy to implement

The mechanism can be implemented entirely in the API layer without requiring custom UUID generation.

---

## Secret Management

The HMAC secret must be:

- server-side only
- sufficiently random
- stored in a secure secret-management system
- never included in JWTs
- never exposed to clients

For example:

```text
HMAC_SECRET = <random 256-bit secret>
```

The API calculates:

```text
HMAC-SHA256(HMAC_SECRET, organisation.public_id)
```

Only the required 64 bits need to be encoded into the public ID.

---

## Key Rotation

It is worth designing for secret rotation from the beginning.

For example:

```text
v1-ABCD123456789012-0198F3A1-...
```

The version indicates which HMAC secret was used.

This allows:

```text
v1 → old secret
v2 → new secret
```

without ambiguity.

However, changing the HMAC secret changes the fingerprint, so existing public resource IDs cannot simply be regenerated without breaking existing references.

A practical approach is to retain old secrets for verification while generating new resources with the new secret, if key rotation is required.

Alternatively, the secret can be treated as a long-lived identifier-generation key and rotated only through a deliberate migration.

---

## Important Design Decision

The proposed identifier is technically **not a UUID anymore**.

Instead:

```text
<organisation fingerprint>-<UUIDv7>
```

is a **compound public identifier containing a UUIDv7**.

This is preferable to modifying the UUIDv7 bit layout because:

- standard UUIDv7 libraries can still be used
- UUIDv7 semantics remain intact
- the organisation fingerprint is clearly separated
- parsing is straightforward
- the security/routing metadata has a clearly defined purpose

---

## Recommended API Behaviour

For:

```text
GET /resources/ABCD123456789012-0198F3A1-7B42-7C91-A81C-123456789ABC
```

the API should:

1. Validate the JWT.
2. Extract `token.org`.
3. Calculate the organisation fingerprint using HMAC.
4. Extract the fingerprint from the requested resource ID.
5. Compare the two.
6. Immediately reject with the appropriate authorization failure if they differ.
7. If they match, continue with the normal resource lookup and authoritative RBAC checks.

Conceptually:

```text
JWT.org
   │
   ▼
HMAC(secret, JWT.org)
   │
   ▼
fingerprint A
                  ┌───────────────┐
                  │ constant-time │
                  │   comparison  │
                  └───────────────┘
                         ▲
                         │
resource public ID ──► fingerprint B

A != B ──► reject immediately

A == B ──► normal DB/RBAC processing
```

---

# Final Recommendation

Use:

```text
<64-bit HMAC(org_public_id)>-<UUIDv7>
```

For example:

```text
ABCD123456789012-0198F3A1-7B42-7C91-A81C-123456789ABC
```

Generate the organisation fingerprint with:

```text
HMAC-SHA256(
    server_secret,
    organisation.public_id
)
```

and truncate the result to 64 bits.

Use the fingerprint exclusively as a **fast organisation-bound gatekeeper**:

```text
fingerprint(JWT.org) == fingerprint(resource)
```

while retaining:

```text
resource.org_id → organisation.id
```

as the authoritative ownership relationship.

This provides the desired combination of:

**cheap → no DB lookup → organisation-bound → opaque → UUIDv7-compatible → extremely low collision probability → normal relational ownership model.**
