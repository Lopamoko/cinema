# ADR-0002 — Arweave submission flow with wallet-signed uploads

**Status:** Accepted
**Date:** 2026-04-24

## Context

Users upload masters directly to Arweave via their own wallet through Irys (L2
bundler). Our backend must not handle the file bytes, but must be able to prove
that a given Arweave TX belongs to the submitting user and ingest its metadata
for moderation.

## Decision

### Submission payload

```
POST /v1/submissions
{
  "txId":           "<arweave tx id>",
  "walletAddress":  "<ethereum or arweave address>",
  "signature":      "<SIWE signature>",
  "nonce":          "<server-issued nonce>",
  "title":          "...",
  "description":    "...",
  "tags":           ["..."],
  "contentHash":    "<sha256 of master, hex>"
}
```

Server flow:

1. **Nonce handshake.** Client calls `POST /v1/submissions/nonce` first.
   Server returns a single-use nonce with 5-min TTL, scoped to the wallet.
2. **Signature verification.** The message signed follows the
   [EIP-4361 (SIWE)](https://eips.ethereum.org/EIPS/eip-4361) scheme, including
   domain, statement, nonce, and the Arweave TX ID in the resource list.
   Server recovers the signer and asserts it matches `walletAddress`.
3. **TX existence probe.** Server fetches `GET {ARWEAVE_GATEWAY}/tx/{txId}`
   and verifies the transaction is confirmed (≥ N confirmations) and its
   `owner` matches the submitter's Arweave key, or, for cross-chain wallets
   (ETH paying via Irys), that Irys tags link the TX to the declared wallet.
4. **Hash binding.** `contentHash` must match the `Content-SHA256` tag on the
   Arweave TX. This prevents a user from submitting a TX they don't own by
   front-running — our system pins the exact bytes.
5. **Persist.** Insert `Submission(status=pending_download)` with idempotency
   key `(walletAddress, txId)` to prevent duplicate submissions.
6. **Kick off Temporal workflow** `IngestSubmissionWorkflow(submissionId)`.

### Rejections at submission time (synchronous)

- Unknown wallet / invalid signature → 401.
- Nonce expired or reused → 401.
- TX not found or unconfirmed → 409 with retry-after.
- Hash mismatch between payload and Arweave tag → 400.
- Duplicate `(walletAddress, txId)` → 200 returning the existing submission id.

### IngestSubmissionWorkflow (Temporal)

1. Download master from Arweave gateway to MinIO staging with retries and
   exponential backoff. Streaming download, not in-memory.
2. `ffprobe` to validate container, codec, duration, resolution, audio tracks.
   If invalid → transition submission to `invalid_media`, notify uploader.
3. Generate a 360p watermarked preview (short proxy for moderator convenience).
4. Store preview in MinIO, publish a `SubmissionReadyForReview` event.
5. Wait for `moderation.decision` signal.
6. On `approved`: spawn `TranscodeWorkflow`. On `rejected`: mark status, stop.

Workflow is idempotent, each step keyed by submission id. Activities have
explicit timeouts and retry policies.

### Reward payout

Triggered on `approved` state:

- Calculate reward = base_approval_reward + cost_compensation(tx_size).
- Enqueue a `PayoutWorkflow` that writes a treasury transfer to the user
  wallet. Uses idempotency key = submission id so double-approve cannot
  double-pay.

Treasury details (token, exact formula) are out of scope for this ADR and will
be captured separately.

## Consequences

- We never proxy raw uploads, which eliminates us as a custodian of
  unmoderated bytes.
- We depend on Arweave gateway availability to pull masters. Mitigation: use
  multiple gateways (arweave.net, ar-io.net, arweave.dev) with failover.
- A malicious client could spam `/submissions` with valid-looking TXs they
  scraped from Arweave. Mitigation: signature requirement + hash binding +
  rate limit per wallet.
- Arweave confirmation latency means we cannot always process a submission
  immediately. UI must show "awaiting Arweave confirmation" state.
