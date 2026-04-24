import { Global, Inject, Module, OnApplicationShutdown } from '@nestjs/common';
import { Pool } from 'pg';
import { AppConfigService } from '../config/app-config.service';

export const PG_POOL = 'PG_POOL';

/**
 * Builds and owns the pg.Pool. Shared across modules as a provider token so
 * repositories can accept it through DI without importing pg globally.
 *
 * The moderation-api is a READ-DOMINANT consumer of a schema owned by
 * ingest-api + ingest-worker. We open our own pool with conservative sizing
 * and never write to tables outside `submission_events` (audit trail).
 */
@Global()
@Module({
  providers: [
    {
      provide: PG_POOL,
      useFactory: (config: AppConfigService) =>
        new Pool({
          connectionString: config.pgDsn,
          max: config.pgMaxConns,
          // Short statement timeout keeps a misbehaving query from hogging
          // a connection while the admin UI waits forever.
          statement_timeout: 10_000,
        }),
      inject: [AppConfigService],
    },
  ],
  exports: [PG_POOL],
})
export class DatabaseModule implements OnApplicationShutdown {
  constructor(@Inject(PG_POOL) private readonly pool: Pool) {}

  async onApplicationShutdown() {
    await this.pool.end();
  }
}
