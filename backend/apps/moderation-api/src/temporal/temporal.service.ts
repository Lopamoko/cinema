import {
  Injectable,
  Logger,
  NotFoundException,
  OnApplicationShutdown,
  OnModuleInit,
  ServiceUnavailableException,
} from '@nestjs/common';
import { Client, Connection } from '@temporalio/client';
import { AppConfigService } from '../config/app-config.service';
import {
  MODERATION_DECISION_SIGNAL,
  ModerationDecisionPayload,
  workflowIdFor,
} from './temporal-contracts';

/**
 * Wraps @temporalio/client with just the two operations the moderation
 * flow needs:
 *   - signalDecision  → push moderator verdict into the ingest workflow
 *   - ping            → readiness check
 *
 * Keeping the surface tight makes the service easy to mock in tests and
 * shields the rest of the app from Temporal SDK churn.
 */
@Injectable()
export class TemporalService implements OnModuleInit, OnApplicationShutdown {
  private readonly log = new Logger(TemporalService.name);
  private connection?: Connection;
  private client?: Client;

  constructor(private readonly config: AppConfigService) {}

  async onModuleInit() {
    this.connection = await Connection.connect({
      address: this.config.temporalHostPort,
    });
    this.client = new Client({
      connection: this.connection,
      namespace: this.config.temporalNamespace,
    });
    this.log.log(
      `temporal connected hostport=${this.config.temporalHostPort} ns=${this.config.temporalNamespace}`,
    );
  }

  async onApplicationShutdown() {
    if (this.connection) {
      await this.connection.close();
    }
  }

  /**
   * Sends ModerationDecision to the submission's workflow. Throws a 404-mapped
   * NotFoundException when no live workflow exists — either the submission is
   * stuck in pending_download (reconciler will revive it) or the decision
   * arrived after the workflow already timed out.
   */
  async signalDecision(submissionId: string, payload: ModerationDecisionPayload) {
    if (!this.client) throw new ServiceUnavailableException('temporal not ready');

    const workflowId = workflowIdFor(submissionId);
    const handle = this.client.workflow.getHandle(workflowId);
    try {
      await handle.signal(MODERATION_DECISION_SIGNAL, payload);
    } catch (err) {
      // @temporalio surfaces a NotFoundError for unknown workflow ids.
      const name = (err as Error)?.constructor?.name ?? '';
      if (name.includes('NotFound') || (err as Error)?.message?.includes('not found')) {
        throw new NotFoundException(
          `no active workflow for submission ${submissionId} — check its status`,
        );
      }
      throw err;
    }
  }

  async ping(): Promise<boolean> {
    if (!this.client) return false;
    try {
      // Describing a known-missing workflow is the cheapest reachability
      // probe. NotFound is the *expected* happy path; any other error
      // means Temporal is unhealthy.
      await this.client.workflow.getHandle('health-probe-will-not-exist').describe();
      return true;
    } catch (err) {
      const msg = (err as Error)?.message ?? '';
      const name = (err as Error)?.constructor?.name ?? '';
      if (name.includes('NotFound') || msg.includes('not found')) {
        return true;
      }
      this.log.warn(`temporal ping failed: ${msg}`);
      return false;
    }
  }
}
