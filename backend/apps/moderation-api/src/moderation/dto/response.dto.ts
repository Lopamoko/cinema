import { ArtifactRow, QueuePage, SubmissionDetail, SubmissionRow } from '../moderation.types';

/**
 * HTTP representations of the internal rows. Separating them gives us a
 * stable JSON contract even when the DB schema evolves (e.g. a new column
 * should not leak to consumers unless we explicitly opt in).
 */
export interface SubmissionResponse {
  id: string;
  walletAddress: string;
  walletChain: string;
  arweaveTxId: string;
  title: string;
  description: string;
  tags: string[];
  status: string;
  errorReason: string | null;
  createdAt: string;
  updatedAt: string;
}

export interface QueueResponse {
  items: SubmissionResponse[];
  nextCursor: string | null;
}

export interface ArtifactResponse {
  type: string;
  storageBackend: string;
  storageKey: string;
  bytes: number | null;
  contentType: string | null;
  metadata: Record<string, unknown>;
}

export interface SubmissionDetailResponse extends SubmissionResponse {
  probeResult: unknown;
  artifacts: ArtifactResponse[];
  recentEvents: Array<{ type: string; payload: Record<string, unknown>; createdAt: string }>;
  /** Playback URL for the moderator preview — null until the preview activity finishes. */
  previewUrl: string | null;
}

export function toSubmissionResponse(r: SubmissionRow): SubmissionResponse {
  return {
    id: r.id,
    walletAddress: r.walletAddress,
    walletChain: r.walletChain,
    arweaveTxId: r.arweaveTxId,
    title: r.title,
    description: r.description,
    tags: r.tags,
    status: r.status,
    errorReason: r.errorReason,
    createdAt: r.createdAt.toISOString(),
    updatedAt: r.updatedAt.toISOString(),
  };
}

export function toQueueResponse(p: QueuePage): QueueResponse {
  return {
    items: p.items.map(toSubmissionResponse),
    nextCursor: p.nextCursor,
  };
}

export function toDetailResponse(d: SubmissionDetail): SubmissionDetailResponse {
  const previewArtifact = d.artifacts.find((a) => a.type === 'preview');
  const previewUrl = (previewArtifact?.metadata?.public_url as string) ?? null;

  return {
    ...toSubmissionResponse(d),
    probeResult: d.probeResult,
    artifacts: d.artifacts.map(toArtifactResponse),
    recentEvents: d.recentEvents.map((e) => ({
      type: e.eventType,
      payload: e.payload,
      createdAt: e.createdAt.toISOString(),
    })),
    previewUrl,
  };
}

function toArtifactResponse(a: ArtifactRow): ArtifactResponse {
  return {
    type: a.type,
    storageBackend: a.storageBackend,
    storageKey: a.storageKey,
    bytes: a.bytes,
    contentType: a.contentType,
    metadata: a.metadata,
  };
}
