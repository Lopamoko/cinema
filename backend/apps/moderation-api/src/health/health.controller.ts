import { Controller, Get, Inject, VERSION_NEUTRAL } from '@nestjs/common';
import {
  HealthCheck,
  HealthCheckResult,
  HealthCheckService,
  HealthIndicatorResult,
} from '@nestjs/terminus';
import { Pool } from 'pg';
import { Public } from '../auth/public.decorator';
import { PG_POOL } from '../database/database.module';
import { TemporalService } from '../temporal/temporal.service';

/**
 * Health probes live outside the versioned /v1 namespace so k8s / LB
 * probes keep working across API version bumps.
 */
@Public()
@Controller({ version: VERSION_NEUTRAL })
export class HealthController {
  constructor(
    private readonly health: HealthCheckService,
    @Inject(PG_POOL) private readonly pool: Pool,
    private readonly temporal: TemporalService,
  ) {}

  /** Liveness — process is up and responding. Cheap on purpose. */
  @Get('healthz')
  liveness() {
    return { status: 'ok', time: new Date().toISOString() };
  }

  /** Readiness — downstream deps (Postgres, Temporal) reachable. */
  @Get('readyz')
  @HealthCheck()
  async readiness(): Promise<HealthCheckResult> {
    return this.health.check([() => this.checkPg(), () => this.checkTemporal()]);
  }

  private async checkPg(): Promise<HealthIndicatorResult> {
    try {
      await this.pool.query('SELECT 1');
      return { postgres: { status: 'up' } };
    } catch (err) {
      return {
        postgres: { status: 'down', message: (err as Error).message },
      };
    }
  }

  private async checkTemporal(): Promise<HealthIndicatorResult> {
    const ok = await this.temporal.ping();
    return {
      temporal: { status: ok ? 'up' : 'down' },
    };
  }
}
