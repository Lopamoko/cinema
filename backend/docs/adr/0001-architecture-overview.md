# ADR-0001 — Architecture overview for content-ingest

**Status:** Accepted
**Date:** 2026-04-24

## Context

We are building a next-gen decentralized cinema. The first feature is user-submitted
video content: users upload videos to a crypto storage network, admins moderate
what appears in the public catalog, viewers stream approved content.

Design goals, in priority order:

1. **Quality.** No half-finished flows, no broken corner cases.
2. **Minimalism.** Only necessary, only functional.
3. **Permanence for masters.** Source-of-truth videos never disappear.
4. **Legal containment.** Our backend is not a distribution channel for raw bytes.
5. **Low delivery latency.** Streaming must feel instant.

## Decision

### Storage split (Option Y)

- **Arweave** stores the user-uploaded **master** file (original resolution).
  Paid for by the user at upload time using their own wallet via Irys.
  This establishes permanence + provenance and keeps cost off our balance sheet.
- **Theta EdgeStore** stores the HLS renditions we produce after moderation
  approves the master. Renditions are streaming-optimized artifacts that can be
  regenerated from the Arweave master if lost — they are not source-of-truth.
  Paid for by us because rendering them is our product value-add.
- **MinIO (staging)** temporarily stores a copy of the master we pull from
  Arweave for moderation preview and transcoding. Ephemeral; wiped after publish.

### Ingest flow

1. User wallet + Irys client write master directly to Arweave. Bytes never touch
   our backend.
2. Client POSTs `{txId, title, description, walletAddress, signature}` to
   `ingest-api`. Signature is verified (SIWE) to prove wallet ownership.
3. `ingest-api` persists a `Submission(status=pending)` row and starts a
   Temporal workflow.
4. Workflow: download from Arweave gateway → ffprobe validate → generate
   low-res watermarked preview → notify moderation queue.
5. Moderator approves or rejects. On reject the file still exists on Arweave
   (we cannot delete it) but we never publish it.
6. On approve: transcode workflow produces HLS ladder (360/720/1080/4K) +
   thumbnails + sprite sheet + subtitle extraction, uploads renditions to Theta
   EdgeStore, indexes in Meilisearch, pays reward to user wallet.

### Moderation model

Post-Arweave human moderation only. No pre-upload automated filtering. Rationale:

- Users write to Arweave with their own wallet, we are not the uploader.
- Our backend never hosts raw unmoderated bytes publicly.
- Liability sits with the uploader, not us. We decide only what appears in
  our catalog.

This is a deliberate choice; re-evaluate if legal advice changes.

### Delivery

- `content-gateway` issues short-lived signed HLS URLs.
- Playback via Theta EdgeCDN (primary), Cloudflare as geo fallback.
- Paid/private content: envelope encryption (AES-256-GCM per-video key).
  Master keys in Vault/KMS. Arweave master is encrypted when content is paid;
  public content is clear.

### Language & runtime choices

- **Go** for high-throughput / long-running paths: ingest-api, transcoder-worker,
  content-gateway. Concurrency and OS-level I/O control matter here.
- **NestJS (TypeScript)** for moderation-api — admin CRUD and review UI back-end
  benefit from velocity and rich ORM tooling.
- **Temporal** for every multi-step durable workflow (ingest probe, transcode,
  Arweave retries, Theta push). Non-negotiable for a pipeline of this shape.

### Infra baseline

| Concern        | Choice                                        |
| -------------- | --------------------------------------------- |
| Relational DB  | PostgreSQL 16                                 |
| Cache / queue  | Redis 7                                       |
| Staging blobs  | MinIO (S3-compatible)                         |
| Workflow       | Temporal                                      |
| Search         | Meilisearch                                   |
| AuthN/Z        | Keycloak (OIDC) + SIWE for wallet login       |
| Secrets        | Vault (prod), docker secrets/env (dev)        |
| Observability  | OpenTelemetry → Jaeger/Prometheus/Grafana/Loki |
| Orchestration  | Kubernetes (prod), docker-compose (dev)       |

## Consequences

- We pay Theta for rendition storage and delivery. Budget this.
- A rejected submission still sits on Arweave forever. We must be transparent
  about that in the uploader UI.
- Regenerating renditions from the Arweave master is slower than from MinIO;
  acceptable because it is a rare recovery path, not the hot path.
- We need to compensate users for Arweave cost on approve. Reward model is
  tracked in a separate ADR once treasury/tokenomics design is firm.
