import { plainToInstance } from 'class-transformer';
import {
  IsBoolean,
  IsInt,
  IsNotEmpty,
  IsOptional,
  IsString,
  Max,
  Min,
  validateSync,
} from 'class-validator';

/**
 * AppConfig mirrors the env contract. class-validator enforces shape at
 * boot — misconfigured deployments fail immediately rather than crashing
 * at the first bad request.
 */
export class AppConfig {
  @IsString()
  @IsNotEmpty()
  NODE_ENV: string = 'development';

  // -- HTTP -----------------------------------------------------------
  @IsInt()
  @Min(1)
  @Max(65535)
  MODERATION_API_PORT: number = 8100;

  // -- Postgres -------------------------------------------------------
  @IsString()
  @IsNotEmpty()
  MODERATION_API_PG_DSN: string = 'postgres://cinema:cinema_dev@localhost:58432/cinema';

  @IsInt()
  @Min(1)
  MODERATION_API_PG_MAX_CONNS: number = 10;

  // -- Keycloak / OIDC ------------------------------------------------
  /**
   * Issuer URL — the full realm URL the tokens carry in their `iss` claim.
   * Example: http://localhost:58080/realms/cinema
   */
  @IsString()
  @IsNotEmpty()
  MODERATION_API_OIDC_ISSUER: string = 'http://localhost:58080/realms/cinema';

  /**
   * Audience / client_id the tokens are minted for.
   */
  @IsString()
  @IsNotEmpty()
  MODERATION_API_OIDC_AUDIENCE: string = 'moderation-api';

  /**
   * JWKS endpoint. Populated automatically from the issuer at boot if empty;
   * operators can override for reverse-proxied deployments.
   */
  @IsOptional()
  @IsString()
  MODERATION_API_OIDC_JWKS_URI?: string;

  /**
   * In dev we allow disabling the guard entirely so curl-based smoke tests
   * don't need a Keycloak token. **Never** set this to true in prod.
   */
  @IsBoolean()
  MODERATION_API_AUTH_DISABLED: boolean = false;

  // -- Temporal -------------------------------------------------------
  @IsString()
  @IsNotEmpty()
  TEMPORAL_HOSTPORT: string = 'localhost:58233';

  @IsString()
  @IsNotEmpty()
  TEMPORAL_NAMESPACE: string = 'default';

  // -- Logging --------------------------------------------------------
  @IsString()
  @IsNotEmpty()
  MODERATION_API_LOG_LEVEL: string = 'info';
}

const booleanKeys: (keyof AppConfig)[] = ['MODERATION_API_AUTH_DISABLED'];
const numericKeys: (keyof AppConfig)[] = [
  'MODERATION_API_PORT',
  'MODERATION_API_PG_MAX_CONNS',
];

/**
 * validate is plugged into NestJS ConfigModule — it coerces strings to their
 * typed form and errors loudly on invalid env. Returns a plain object so
 * @nestjs/config's lodash-based `get(path)` sees each key as a plain field.
 */
export function validate(raw: Record<string, unknown>): Record<string, unknown> {
  const coerced: Record<string, unknown> = { ...raw };
  for (const key of booleanKeys) {
    const v = coerced[key];
    if (typeof v === 'string') {
      coerced[key] = v.toLowerCase() === 'true';
    }
  }
  for (const key of numericKeys) {
    const v = coerced[key];
    if (typeof v === 'string' && v !== '') {
      coerced[key] = Number.parseInt(v, 10);
    }
  }

  const instance = plainToInstance(AppConfig, coerced, {
    enableImplicitConversion: false,
  });
  const errors = validateSync(instance, { skipMissingProperties: false });
  if (errors.length) {
    const msg = errors
      .map((e) => `${e.property}: ${Object.values(e.constraints ?? {}).join(', ')}`)
      .join('\n');
    throw new Error(`Invalid env configuration:\n${msg}`);
  }
  // Convert the class instance back to a plain object so ConfigService's
  // lodash get() reads each field as a first-class property.
  return { ...instance };
}
