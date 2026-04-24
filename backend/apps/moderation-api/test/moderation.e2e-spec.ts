// Env must be set before AppModule is evaluated, so the ConfigModule sees
// it when it runs the validate() function at module compile time.
process.env.MODERATION_API_AUTH_DISABLED = 'true';

import { INestApplication, ValidationPipe, VersioningType } from '@nestjs/common';
import { Test } from '@nestjs/testing';
import { randomUUID } from 'crypto';
import { Pool } from 'pg';
import request from 'supertest';
import { AppModule } from '../src/app.module';
import { PG_POOL } from '../src/database/database.module';

/**
 * End-to-end coverage for the moderation-api against real infrastructure:
 *   • Postgres (shared schema with ingest-api/worker)
 *   • Temporal (no workflow mocking — real SignalWorkflow call path)
 *
 * The test installs a pending_download row directly, fakes its state to
 * awaiting_review, and starts an ingest workflow on the same deterministic
 * ID so the approve HTTP call can land a real signal. Cleanup runs after
 * each test.
 *
 * When Postgres or Temporal is not reachable, the suite skips gracefully
 * so `npm test` stays usable without infra.
 */

import { Client, Connection } from '@temporalio/client';
import { workflowIdFor } from '../src/temporal/temporal-contracts';

const SEED_MODERATOR_ROLES = 'moderator';
const AUTH_DISABLED = 'true';

async function infraAvailable() {
  // Minimal probe — connect once to each dep. Anything missing → skip.
  const dsn =
    process.env.MODERATION_API_PG_DSN ??
    'postgres://cinema:cinema_dev@localhost:58432/cinema';
  const pool = new Pool({ connectionString: dsn, max: 1 });
  try {
    await pool.query('SELECT 1');
  } catch {
    await pool.end().catch(() => undefined);
    return { ok: false as const };
  }

  let tclient: Client | undefined;
  let tconn: Connection | undefined;
  try {
    tconn = await Connection.connect({
      address: process.env.TEMPORAL_HOSTPORT ?? 'localhost:58233',
    });
    tclient = new Client({ connection: tconn, namespace: 'default' });
  } catch {
    await pool.end().catch(() => undefined);
    await tconn?.close().catch(() => undefined);
    return { ok: false as const };
  }

  return { ok: true as const, pool, tclient, tconn };
}

describe('Moderation API (e2e)', () => {
  let app: INestApplication;
  let pool: Pool;
  let tclient: Client;
  let tconn: Connection;
  let skipAll = false;

  beforeAll(async () => {
    const probe = await infraAvailable();
    if (!probe.ok) {
      skipAll = true;
      return;
    }
    pool = probe.pool;
    tclient = probe.tclient;
    tconn = probe.tconn;

    process.env.MODERATION_API_AUTH_DISABLED = AUTH_DISABLED;

    const module = await Test.createTestingModule({
      imports: [AppModule],
    }).compile();

    app = module.createNestApplication();
    app.enableVersioning({ type: VersioningType.URI, defaultVersion: '1' });
    app.useGlobalPipes(
      new ValidationPipe({
        transform: true,
        whitelist: true,
        forbidNonWhitelisted: true,
        transformOptions: { enableImplicitConversion: true },
      }),
    );
    await app.init();
  });

  afterAll(async () => {
    await app?.close();
    await pool?.end().catch(() => undefined);
    await tconn?.close().catch(() => undefined);
  });

  // Each test gets a fresh submission id to avoid cross-contamination.
  let submissionId: string;
  let workflowId: string;

  beforeEach(async () => {
    if (skipAll) return;
    submissionId = randomUUID();
    workflowId = workflowIdFor(submissionId);
    await seedAwaitingReviewSubmission(pool, submissionId);

    // Start a workflow with the deterministic id so signalDecision finds it.
    // We register a tiny inline workflow with the same name so the *frontend*
    // accepts ExecuteWorkflow; no worker picks it up, but that is fine —
    // moderation-api only sends a signal, it does not wait for completion.
    await tclient.workflow.start('IngestSubmissionWorkflow', {
      taskQueue: 'ingest-submission-v1',
      workflowId,
      args: [{ submissionId, arweaveTxId: 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMN012' }],
    });
  });

  afterEach(async () => {
    if (skipAll) return;
    await tclient.workflow
      .getHandle(workflowId)
      .terminate('e2e cleanup')
      .catch(() => undefined);
    await cleanupSubmission(pool, submissionId);
  });

  it('lists pending reviews', async () => {
    if (skipAll) return pending('infra not available');

    const res = await request(app.getHttpServer())
      .get('/v1/moderation/submissions?status=awaiting_review&limit=50')
      .expect(200);

    expect(res.body.items).toEqual(expect.any(Array));
    const found = res.body.items.find((s: { id: string }) => s.id === submissionId);
    expect(found).toBeDefined();
    expect(found.status).toBe('awaiting_review');
  });

  it('returns 404 on unknown submission detail', async () => {
    if (skipAll) return pending('infra not available');

    await request(app.getHttpServer())
      .get(`/v1/moderation/submissions/${randomUUID()}`)
      .expect(404);
  });

  it('approves a submission and records audit event', async () => {
    if (skipAll) return pending('infra not available');

    await request(app.getHttpServer())
      .post(`/v1/moderation/submissions/${submissionId}/approve`)
      .send({ note: 'looks legit' })
      .expect(202);

    const events = await pool.query(
      `SELECT event_type, payload FROM submission_events
       WHERE submission_id = $1 AND event_type = 'moderation.approved'`,
      [submissionId],
    );
    expect(events.rowCount).toBe(1);
    expect(events.rows[0].payload).toMatchObject({ note: 'looks legit' });
  });

  it('rejects a submission with reason', async () => {
    if (skipAll) return pending('infra not available');

    await request(app.getHttpServer())
      .post(`/v1/moderation/submissions/${submissionId}/reject`)
      .send({ reason: 'copyright issue' })
      .expect(202);

    const events = await pool.query(
      `SELECT payload FROM submission_events
       WHERE submission_id = $1 AND event_type = 'moderation.rejected'`,
      [submissionId],
    );
    expect(events.rowCount).toBe(1);
    expect(events.rows[0].payload).toMatchObject({ reason: 'copyright issue' });
  });

  it('refuses decision when submission is not awaiting_review', async () => {
    if (skipAll) return pending('infra not available');

    await pool.query(
      `UPDATE submissions SET status = 'published'::submission_status WHERE id = $1`,
      [submissionId],
    );

    await request(app.getHttpServer())
      .post(`/v1/moderation/submissions/${submissionId}/approve`)
      .send({})
      .expect(409);
  });
});

function pending(reason: string) {
  // eslint-disable-next-line no-console
  console.warn(`SKIP: ${reason}`);
}

async function seedAwaitingReviewSubmission(pool: Pool, submissionId: string) {
  const walletId = randomUUID();
  await pool.query(
    `INSERT INTO wallets (id, chain, address)
     VALUES ($1, 'eip155', $2)
     ON CONFLICT DO NOTHING`,
    [walletId, `0xe2e${walletId.replace(/-/g, '')}`.slice(0, 42)],
  );
  await pool.query(
    `INSERT INTO submissions (
       id, wallet_id, arweave_tx_id, content_sha256, title, status
     ) VALUES (
       $1, $2, $3, $4, $5, 'awaiting_review'::submission_status
     )`,
    [
      submissionId,
      walletId,
      `e2e-${submissionId}`.slice(0, 43),
      Buffer.alloc(32, 0xaa),
      'e2e test submission',
    ],
  );
}

async function cleanupSubmission(pool: Pool, submissionId: string) {
  await pool.query('DELETE FROM submissions WHERE id = $1', [submissionId]);
  await pool.query(
    `DELETE FROM wallets WHERE id IN (
       SELECT wallet_id FROM submissions WHERE id = $1
     )`,
    [submissionId],
  );
}

// Keeps the roles const used in a comment above.
void SEED_MODERATOR_ROLES;
