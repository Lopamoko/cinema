import { Inject, Injectable } from '@nestjs/common';
import { Pool } from 'pg';
import { PG_POOL } from '../database/database.module';
import {
  ArtifactRow,
  QueueFilter,
  QueuePage,
  SubmissionDetail,
  SubmissionEventRow,
  SubmissionRow,
} from './moderation.types';

/**
 * All SQL lives in this file; the service above it stays free of persistence
 * details. We use parameterized queries throughout — even status values
 * flow through $N to kill any risk of injection from a mis-typed DTO.
 */
@Injectable()
export class ModerationRepository {
  constructor(@Inject(PG_POOL) private readonly pool: Pool) {}

  /**
   * Paginated queue. Sort descending by created_at so the newest submission
   * surfaces first — moderators typically catch up on recent activity.
   * Cursor is the created_at of the last row returned; we fetch `<` cursor.
   */
  async listQueue(filter: QueueFilter): Promise<QueuePage> {
    const params: unknown[] = [filter.status];
    let cursorClause = '';
    if (filter.cursor) {
      params.push(filter.cursor);
      cursorClause = `AND s.created_at < $${params.length}`;
    }
    params.push(filter.limit + 1);

    const sql = `
      SELECT ${this.submissionColumns}
      FROM submissions s
      JOIN wallets w ON w.id = s.wallet_id
      WHERE s.status = $1::submission_status
      ${cursorClause}
      ORDER BY s.created_at DESC
      LIMIT $${params.length}
    `;
    const res = await this.pool.query(sql, params);
    const rows = res.rows.map(toSubmissionRow);

    // +1 row = there's a next page; drop the sentinel.
    let nextCursor: string | null = null;
    if (rows.length > filter.limit) {
      const last = rows[filter.limit - 1];
      nextCursor = last.createdAt.toISOString();
      rows.length = filter.limit;
    }
    return { items: rows, nextCursor };
  }

  async getById(id: string): Promise<SubmissionDetail | null> {
    const submissionRes = await this.pool.query(
      `SELECT ${this.submissionColumns}
       FROM submissions s JOIN wallets w ON w.id = s.wallet_id
       WHERE s.id = $1`,
      [id],
    );
    if (submissionRes.rowCount === 0) return null;
    const submission = toSubmissionRow(submissionRes.rows[0]);

    const artifactsRes = await this.pool.query(
      `SELECT id, type, storage_backend, storage_key, bytes, content_type, metadata, created_at
       FROM submission_artifacts
       WHERE submission_id = $1
       ORDER BY created_at ASC`,
      [id],
    );
    const artifacts: ArtifactRow[] = artifactsRes.rows.map((r) => ({
      id: r.id,
      type: r.type,
      storageBackend: r.storage_backend,
      storageKey: r.storage_key,
      bytes: r.bytes === null ? null : Number(r.bytes),
      contentType: r.content_type,
      metadata: r.metadata ?? {},
      createdAt: r.created_at,
    }));

    // Cap event tail so the detail payload stays bounded for busy submissions.
    const eventsRes = await this.pool.query(
      `SELECT id, event_type, payload, created_at
       FROM submission_events
       WHERE submission_id = $1
       ORDER BY id DESC
       LIMIT 50`,
      [id],
    );
    const recentEvents: SubmissionEventRow[] = eventsRes.rows.map((r) => ({
      id: Number(r.id),
      eventType: r.event_type,
      payload: r.payload ?? {},
      createdAt: r.created_at,
    }));

    return { ...submission, artifacts, recentEvents };
  }

  /**
   * Append-only audit event written when a moderator makes a decision. This
   * is the ONE place moderation-api writes to the domain schema — it is
   * safe because submission_events is append-only by design (ADR-0002).
   */
  async recordDecisionEvent(
    submissionId: string,
    eventType: 'moderation.approved' | 'moderation.rejected',
    payload: Record<string, unknown>,
  ): Promise<void> {
    await this.pool.query(
      `INSERT INTO submission_events (submission_id, event_type, payload)
       VALUES ($1, $2, $3)`,
      [submissionId, eventType, payload],
    );
  }

  // SELECT list kept in one spec so all queries project the same columns.
  private readonly submissionColumns = `
    s.id, w.address AS wallet_address, w.chain AS wallet_chain,
    s.arweave_tx_id, s.title, s.description, s.tags, s.status,
    s.error_reason, s.probe_result, s.created_at, s.updated_at
  `;
}

function toSubmissionRow(r: Record<string, unknown>): SubmissionRow {
  return {
    id: r.id as string,
    walletAddress: r.wallet_address as string,
    walletChain: r.wallet_chain as string,
    arweaveTxId: r.arweave_tx_id as string,
    title: r.title as string,
    description: (r.description as string) ?? '',
    tags: (r.tags as string[]) ?? [],
    status: r.status as SubmissionRow['status'],
    errorReason: (r.error_reason as string) ?? null,
    probeResult: r.probe_result ?? null,
    createdAt: r.created_at as Date,
    updatedAt: r.updated_at as Date,
  };
}
