## Public Id update plan

### Summary
PublicId was originally intended to be uuidv7 in order to:
- be sortable
- be unique
- not expose sequential internal IDs
- be able to be used as a primary key in the database

However, over the time the implementation shifted so that database is using integers as a primary key and public id is just to:
- Don't expose sequential internal IDs
- Make enumeration impractical
- Allow the API to identify the resource
- In the proposed design, cheaply establish that the resource belongs to the organisation in the JWT
It doesn't need to provide distributed uniqueness, because the database integer already does that there for using compound public id in the form of `<org-fingerprint>-<uuidv7>` is an overkill.

### Considered approaches
Lets consider simpler approaches:
`<organisation fingerprint>-<opaque resource ID>`
with something like:
`5Rk9qMz3bXp-X7fK92LmQa`
where:
```
5Rk9qMz3bXp
    │
    └── HMAC-derived organisation fingerprint

X7fK92LmQa
    │
    └── cryptographically random resource identifier
```
The database remains:
```
resource
┌─────────────┬───────────────┐
│ id          │ org_id        │
│ 927361      │ 1842          │
└─────────────┴───────────────┘
```
and the API-facing identifier is simply an opaque capability-like routing hint, not another database identity.

That seems much closer to the actual problem you're solving.
One caveat

If your API IDs are deliberately opaque, I'd avoid making the organisation fingerprint too obviously identifiable as a category. HMAC is still appropriate:

`HMAC(server_secret, organisation.public_id)`

rather than:

`hash(organisation.public_id)`

And I would keep the fingerprint long enough that collisions are negligible.

revised recommendation

I agree with your criticism of the previous design.

I would not introduce UUIDv7 merely because UUIDv7 is a good general-purpose ID. Your database already has the real primary key, and you're not trying to solve distributed ID generation.

I'd design the public ID around the actual API requirements:
`<opaque HMAC-derived organisation fingerprint>-<cryptographically random resource component>`
For example:
`5Rk9qMz3bXp-X7fK92LmQa`
rather than:
`5Rk9qMz3bXp-0198f3a1-7b42-7c91-a81c-123456789abc`

The former is simpler, shorter, and more explicitly aligned with the purpose of the identifier.

One thing I'd investigate before settling on the exact bit allocation is whether you can make the entire public ID a single Base62 value while still allowing the API to extract the organisation fingerprint without a lookup. That could give you something like 5Rk9qMz3bXp7Hk2Lm9Qa with no visible delimiter and still retain the cheap organisation gate.

Single Base62 value is probably the cleanest design for your use case:
The trick is to stop thinking of the public ID as:

`<org prefix>-<resource ID>`

and instead treat it as a bit-packed integer:
```
┌──────────────────────┬───────────────────────────────┐
│ Organisation         │ Resource randomness           │
│ fingerprint          │                               │
│ 40–64 bits            │ 64–80 bits                   │
└──────────────────────┴───────────────────────────────┘
                         │
                         ▼
                   one big integer
                         │
                         ▼
                    Base62 encode
```
For example:
```
5Rk9qMz3bXp7Hk2Lm9Qa
```
The API can decode the Base62 value back into bits and extract the organisation fingerprint without any database access.

My preferred layout

I'd probably use 128 bits total, because that's a nice natural boundary:
```
┌──────────────────────────┬──────────────────────────────────────┐
│ Organisation fingerprint │ Resource randomness                  │
│          48 bits         │             80 bits                  │
└──────────────────────────┴──────────────────────────────────────┘
```
Then:
```
HMAC-SHA256(server_secret, organisation.public_id)
                    │
                    ▼
               first 48 bits
                    │
                    ├─────────────────────┐
                    │                     │
                    ▼                     ▼
             org fingerprint       80-bit random
                    │                     │
                    └──────────┬──────────┘
                               ▼
                         128-bit value
                               │
                               ▼
                           Base62
                               │
                               ▼
                  21–22 character ID
```
So you might get:
`5Rk9qMz3bXp7Hk2Lm9QaZ`
No UUID. No hyphen. No visible organisation prefix.

Why 48 bits for the organisation?

This is where I think your use case gives us a lot of flexibility.

A 48-bit fingerprint gives:

`2^48 = 281 trillion`

possible organisation fingerprints.

That's already an enormous space.

More importantly, the probability of two organisations getting the same fingerprint remains extremely small at realistic organisation counts.
For example, even at 1 million organisations, the approximate birthday-bound collision probability is around:

`1.8 × 10^-3`

or roughly 0.18%.

That's actually higher than I'd be comfortable with if the fingerprint is used as a security gate.
So I'd probably go to 64 bits instead.


You can make the layout:
```
┌────────────────────────────┬────────────────────────────┐
│ Organisation fingerprint   │ Resource randomness        │
│          64 bits           │         64 bits            │
└────────────────────────────┴────────────────────────────┘
```

Then:
```
fingerprint = first 64 bits of:

HMAC-SHA256(
    secret,
    organisation.public_id
)
```
and:

`resource_random = cryptographically secure 64-bit random value`

Combine them:

`value = (org_fingerprint << 64) | resource_random`

Then Base62 encode value.

The result is a single ~22-character Base62 string.

For example:

`5Rk9qMz3bXp7Hk2Lm9QaZ1`

Internally you can conceptually decode:
```
5Rk9qMz3bXp7Hk2Lm9QaZ1
             │
             ▼
      128-bit integer
             │
       ┌─────┴─────┐
       ▼           ▼
   64-bit org    64-bit
   fingerprint   random
```

Base62 length

A 128-bit value encoded in Base62 requires at most:
```
ceil(log_62(2^128))
≈ 22 characters
```
So your public ID is approximately:

5Rk9qMz3bXp7Hk2Lm9QaZ1

That's actually pretty reasonable for an API.

Compare:

UUIDv7:
`0198f3a1-7b42-7c91-a81c-123456789abc`

versus:

Base62:
`5Rk9qMz3bXp7Hk2Lm9QaZ1`

The latter is shorter, URL-friendly and doesn't visually expose the UUID structure.

The API check becomes extremely cheap

This is the part I particularly like about this architecture.

Suppose:

`token.org = 0198f3a1-...`

and:

`resource_id = 5Rk9qMz3bXp7Hk2Lm9QaZ1`

The API does:
```
token.org
   │
   ▼
HMAC-SHA256(secret, token.org)
   │
   ▼
64-bit fingerprint
   │
   │
   │             resource_id
   │                  │
   │                  ▼
   │             Base62 decode
   │                  │
   │                  ▼
   │             128-bit value
   │                  │
   │                  ▼
   │             top 64 bits
   │
   └─────────────── compare
```
That's essentially:
```
decode
+
bit shift
+
64-bit comparison
```
after the HMAC operation.

No MySQL.

No Redis.

No organisation lookup.

No resource lookup.

### Final Design
```
                    128 bits
┌────────────────────────────────┬────────────────────────────────┐
│       Organisation             │        Resource                │
│       fingerprint              │        randomness              │
│          64 bits               │           64 bits               │
└────────────────────────────────┴────────────────────────────────┘
                  │
                  ▼
             Base62 encode
                  │
                  ▼
       5Rk9qMz3bXp7Hk2Lm9QaZ1
```
Generation:
```
org_fingerprint =
    first_64_bits(
        HMAC-SHA256(
            server_secret,
            organisation.public_id
        )
    )

resource_random =
    cryptographically_secure_random_64_bits()

value =
    (org_fingerprint << 64) | resource_random

public_id =
    Base62(value)
```
And validation:
```
public_id
    │
    ▼
Base62 decode
    │
    ▼
128 bits
    │
    ├── first 64 bits ──► organisation fingerprint
    │
    └── last 64 bits ───► resource component
```
Then:
```
HMAC(server_secret, JWT.org)[0:64]
                  ==
decoded_public_id[127:64]
```
That's a very small and fast gatekeeper operation, while the actual database remains completely conventional.
