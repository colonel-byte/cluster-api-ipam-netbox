# Disposable NetBox for integration testing

Each `<version>/compose.yaml` starts a real NetBox at that version (plus its PostgreSQL and Valkey backends, shared via [`compose.common.yaml`](compose.common.yaml)), for testing the provider against the versions it claims to support. State is deliberately ephemeral - no volumes - so every `up` starts from a clean database and `down` leaves nothing behind.

```sh
docker compose -f test/netbox/v4.7/compose.yaml up --wait
# ... run tests against http://localhost:8080 ...
docker compose -f test/netbox/v4.7/compose.yaml down
```

`--wait` blocks until the healthcheck passes; first boot runs database migrations and takes a few minutes. The host port defaults to 8080 and is settable with `NETBOX_PORT`, so two versions can run side by side.

## Supported versions

The supported minor lines are the version directories themselves: [`v4.2/`](v4.2/), [`v4.3/`](v4.3/), [`v4.4/`](v4.4/), [`v4.5/`](v4.5/), [`v4.6/`](v4.6/), [`v4.7/`](v4.7/).

Each directory names a supported minor line; the tag inside its `compose.yaml` carries the exact patch version, pinned to a digest, so a given checkout always runs the exact same bytes. The split in ownership: which minor lines exist is a decision about what the provider supports, while staying current within a line is Renovate's job - `.github/renovate.json5` gives each directory a regex versioning scheme that makes tags outside its line invalid, so Renovate moves each file along its own line (`v4.7.6@sha256:...` to `v4.7.7@sha256:...`) and never across lines. The bump procedure: when a new NetBox minor releases, copy the newest version directory, change the tag and digest in its `compose.yaml`, add a matching versioning rule in `.github/renovate.json5`, and add it to the list above and any CI matrix; drop a directory only when support for that version is deliberately ended. The `postgres` and `valkey` images in `compose.common.yaml` are ordinary pins, owned by Renovate's `docker-compose` manager.

## Credentials

The superuser is `admin` / `admin`. The API credential depends on the version, because NetBox 4.5 moved from classic tokens to "v2" tokens (a key + token pair under the `Bearer` scheme):

| Versions         | Authorization header                                               |
| ---------------- | ------------------------------------------------------------------ |
| v4.2, v4.3, v4.4 | `Token 0123456789abcdef0123456789abcdef01234567`                   |
| v4.5 and later   | `Bearer nbt_testtesttest.0123456789abcdef0123456789abcdef01234567` |

The provider's NetBox client supports both - set its `AuthScheme` to `Token` or `Bearer` accordingly. On the v2-token versions, v4.6+ images provision the token from `SUPERUSER_API_TOKEN`/`SUPERUSER_API_KEY`; the v4.5 image ignores the key, so its version file adds the `token-seed` one-shot from `compose.common.yaml` to create the same token deterministically. These are hard-coded, published test credentials for a throwaway local container - never reuse them anywhere real.

## What the compose files do not do

They do not create the `capi_claim_uid` custom field, tags, or test prefixes. Those are the NetBox-side prerequisites an admin stages in production, and tests should stage them the same way - through the API, against the documented procedure - so the tests also prove the procedure.
