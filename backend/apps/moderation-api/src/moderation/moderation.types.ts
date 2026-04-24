/**
 * The subset of submission columns the moderation flow reads. Kept separate
 * from the Go-side domain model — the moderation-api is a READ projection;
 * writes live in ingest-api + workflow.
 */
export interface SubmissionRow {
  id: string;
  walletAddress: string;
  walletChain: string;
  arweaveTxId: string;
  title: string;
  description: string;
  tags: string[];
  status: SubmissionStatus;
  errorReason: string | null;
  /** Raw ffprobe JSON saved by the probe activity. null until probe runs. */
  probeResult: unknown;
  createdAt: Date;
  updatedAt: Date;
}

export type SubmissionStatus =
  | 'pending_download'
  | 'downloading'
  | 'probing'
  | 'invalid_media'
  | 'awaiting_review'
  | 'rejected'
  | 'approved'
  | 'publishing'
  | 'published'
  | 'failed';

export interface ArtifactRow {
  id: string;
  type: string;
  storageBackend: string;
  storageKey: string;
  bytes: number | null;
  contentType: string | null;
  metadata: Record<string, unknown>;
  createdAt: Date;
}

export interface SubmissionEventRow {
  id: number;
  eventType: string;
  payload: Record<string, unknown>;
  createdAt: Date;
}

/** Full detail shape returned to the moderator UI. */
export interface SubmissionDetail extends SubmissionRow {
  artifacts: ArtifactRow[];
  recentEvents: SubmissionEventRow[];
}

export interface QueueFilter {
  status: SubmissionStatus;
  limit: number;
  /** Cursor is the submission's created_at (ISO) of the last item in the prior page. */
  cursor?: string;
}

export interface QueuePage {
  items: SubmissionRow[];
  nextCursor: string | null;
}
