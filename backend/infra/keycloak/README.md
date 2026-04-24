# Keycloak dev realm

`cinema-realm.json` is a minimal realm definition for local development:

- Realm `cinema`
- Roles: `moderator`, `admin`
- Client `moderation-api` (confidential, password grant enabled)
- Two seeded users:
  - `alice` / `alice-dev` — moderator only
  - `bob`   / `bob-dev`   — moderator + admin

## Import

From a running Keycloak (started via `make up`):

```bash
# One-off import (idempotent: re-imports update the realm in place)
make keycloak-import-realm
```

Under the hood this runs `kc.sh import` in the Keycloak container against
the JSON above.

## Get a token for curl testing

```bash
curl -X POST \
  'http://localhost:58080/realms/cinema/protocol/openid-connect/token' \
  -d grant_type=password \
  -d client_id=moderation-api \
  -d client_secret=dev-moderation-api-secret \
  -d username=alice \
  -d password=alice-dev
```

The returned `access_token` goes into the `Authorization: Bearer ...`
header on moderation-api requests.

## Rotating the client secret

The seeded `dev-moderation-api-secret` is **dev only**. For real deploys
rotate the secret via the Keycloak admin console or `kc.sh` and feed the
new value into the moderation-api deployment's env.
