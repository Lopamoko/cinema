import { Injectable } from '@nestjs/common';
import { ConfigService } from '@nestjs/config';
import { AppConfig } from './config.schema';

/**
 * Typed accessor over the validated env bag. Controllers and services inject
 * this rather than ConfigService directly so the typings stay tight and
 * renames surface at compile time.
 */
@Injectable()
export class AppConfigService {
  constructor(private readonly config: ConfigService<AppConfig, true>) {}

  get nodeEnv() {
    return this.config.get('NODE_ENV');
  }

  get isProduction() {
    return this.nodeEnv === 'production';
  }

  get httpPort() {
    return this.config.get('MODERATION_API_PORT');
  }

  get pgDsn() {
    return this.config.get('MODERATION_API_PG_DSN');
  }

  get pgMaxConns() {
    return this.config.get('MODERATION_API_PG_MAX_CONNS');
  }

  get oidcIssuer() {
    return this.config.get('MODERATION_API_OIDC_ISSUER');
  }

  get oidcAudience() {
    return this.config.get('MODERATION_API_OIDC_AUDIENCE');
  }

  get oidcJwksUri() {
    const explicit = this.config.get('MODERATION_API_OIDC_JWKS_URI');
    if (explicit) return explicit;
    // Keycloak convention: /realms/<realm>/protocol/openid-connect/certs
    return `${this.oidcIssuer.replace(/\/+$/, '')}/protocol/openid-connect/certs`;
  }

  get authDisabled(): boolean {
    // @nestjs/config returns the raw process.env string for boolean-typed
    // fields unless the caller passes generics; normalize here so consumers
    // always see a real boolean.
    const raw = this.config.get('MODERATION_API_AUTH_DISABLED') as unknown;
    if (typeof raw === 'boolean') return raw;
    if (typeof raw === 'string') return raw.toLowerCase() === 'true';
    return false;
  }

  get temporalHostPort() {
    return this.config.get('TEMPORAL_HOSTPORT');
  }

  get temporalNamespace() {
    return this.config.get('TEMPORAL_NAMESPACE');
  }

  get logLevel() {
    return this.config.get('MODERATION_API_LOG_LEVEL');
  }
}
