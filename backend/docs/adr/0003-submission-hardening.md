# ADR-0003 — Submission creation hardening

**Status:** Accepted
**Date:** 2026-04-24

## Context

ADR-0002 sketched the flow. Phase 1 made the details concrete: which checks
run, in what order, and how failure modes map to HTTP status codes.

## Decision

### Order of validation

A submission request is rejected at the earliest possible layer. Order matters
because later steps cost more (I/O, network, DB writes).

1. **Shape.** Sizes, tags, hex encodings, address format. Local, microseconds.
2. **SIWE message parse + signature recover.** Local, one keccak + secp256k1 op.
3. **Timestamp window.** Local, instant.
4. **Wallet binding.** Signer recovered from signature must equal the declared
   `walletAddress`. Local.
5. **Nonce consume.** One Redis GETDEL. Atomic — no other replica can reuse it.
6. **Resource binding.** The SIWE message must list both `arweave:<txId>` and
   `sha256:<hex>` in its Resources. Otherwise a signature for submission X
   could be replayed for submission Y.
7. **Arweave probe.** Hits the gateway, verifies tx exists, confirmed (≥ 3
   confirmations), and carries a `Content-SHA256` tag equal to the declared
   hash.
8. **Persist.** One Postgres transaction: upsert wallet, insert submission,
   insert `submission.created` event. Unique constraint on
   `(wallet_id, arweave_tx_id)` makes duplicates a first-class signal.

### HTTP error mapping

| Condition                            | Status | Error code              |
| ------------------------------------ | ------ | ----------------------- |
| Malformed JSON or fields             | 400    | `invalid_json`, `invalid_input` |
| Signature invalid / signer mismatch  | 401    | `invalid_signature`     |
| Nonce missing, reused, or wallet-mismatched | 401 | `invalid_nonce`       |
| Resources in signed message do not match payload | 400 | `resource_mismatch` |
| Arweave Content-SHA256 tag mismatch  | 400    | `hash_mismatch`         |
| Arweave tx not found                 | 404    | `arweave_tx_not_found`  |
| Arweave tx not yet confirmed         | 409    | `arweave_unconfirmed` with `Retry-After: 15` |
| Arweave gateway error                | 502    | `arweave_error`         |
| Duplicate `(wallet, tx)` submission  | 201    | (idempotent: returns existing) |
| DB/infra failure                     | 500    | `internal`              |

Idempotent behavior on duplicate is deliberate: a client retrying after a
flaky network response must not see a scary error; they get the same
submission id back.

### Nonce lifetime

- 5 minutes default, configurable via `INGEST_API_NONCE_TTL`.
- Single-use: consumption runs as `GETDEL` — the value is returned and deleted
  in one atomic step.
- Multiple outstanding nonces per wallet are allowed. Stale ones expire; a
  user opening two tabs does not get blocked.
- Wallet-bound: the value stored under the nonce key is the wallet address.
  Mismatch returns `ErrMismatch` and still deletes the nonce (fail closed —
  no "try again" for the attacker).

### What Phase 1 explicitly does NOT do yet

- Kick off Temporal workflow on `submission.created`. Worker lives in Phase 2.
- Pull master from Arweave gateway to MinIO. Phase 2.
- ffprobe / preview generation. Phase 2.
- Moderation UI. Phase 3.
- Transcode + Theta push. Phase 4.
- Reward payout. Phase 5.

State machine supports these transitions (enum values already present), but
no code path drives them yet. `status` stays at `pending_download` until the
worker lands.

## Consequences

- We can accept, validate, and persist submissions today, safely and
  idempotently, without any downstream worker.
- When Phase 2 lands, the only change on this path is: "also signal the
  Temporal workflow after the DB commit." No refactoring of validation
  required.
- Test coverage in Phase 1: SIWE roundtrip (unit), nonce semantics
  (integration), full HTTP create + replay + hash-mismatch (e2e). Arweave
  client error paths are still lightly covered — add them when transcoder
  worker is built.
