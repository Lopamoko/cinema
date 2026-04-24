import { Injectable, Logger, UnauthorizedException } from '@nestjs/common';
import { PassportStrategy } from '@nestjs/passport';
import { ExtractJwt, Strategy } from 'passport-jwt';
import { passportJwtSecret } from 'jwks-rsa';
import { AppConfigService } from '../config/app-config.service';
import { ModeratorPrincipal } from './auth.types';

interface KeycloakJwtPayload {
  sub: string;
  preferred_username?: string;
  email?: string;
  realm_access?: { roles?: string[] };
  resource_access?: Record<string, { roles?: string[] }>;
  // Keycloak puts the audience in `aud` sometimes, in `azp` other times, so
  // we leave both typed and let passport-jwt handle the audience check.
  aud?: string | string[];
  azp?: string;
}

/**
 * Validates JWTs minted by Keycloak.
 *
 * Key rotation is transparent — jwks-rsa caches signing keys fetched from
 * the realm's `/protocol/openid-connect/certs` endpoint and refreshes when
 * Keycloak rotates. Issuer and audience are pinned from config so a token
 * from a different realm gets rejected even if the signature somehow
 * verified.
 */
@Injectable()
export class JwtStrategy extends PassportStrategy(Strategy) {
  private readonly log = new Logger(JwtStrategy.name);

  constructor(private readonly config: AppConfigService) {
    super({
      jwtFromRequest: ExtractJwt.fromAuthHeaderAsBearerToken(),
      issuer: config.oidcIssuer,
      audience: config.oidcAudience,
      algorithms: ['RS256'],
      secretOrKeyProvider: passportJwtSecret({
        jwksUri: config.oidcJwksUri,
        cache: true,
        cacheMaxAge: 10 * 60 * 1000,
        rateLimit: true,
        jwksRequestsPerMinute: 10,
      }),
    });
  }

  /**
   * Runs after signature + issuer + audience checks pass. Flattens Keycloak
   * realm/resource roles into a single list for simpler guard checks, and
   * returns the principal the controller layer sees on `req.user`.
   */
  validate(payload: KeycloakJwtPayload): ModeratorPrincipal {
    if (!payload.sub) {
      this.log.warn('token missing sub');
      throw new UnauthorizedException();
    }

    const roles: string[] = [];
    for (const r of payload.realm_access?.roles ?? []) roles.push(r);
    for (const [_client, ra] of Object.entries(payload.resource_access ?? {})) {
      for (const r of ra.roles ?? []) roles.push(r);
    }

    return {
      id: payload.sub,
      username: payload.preferred_username ?? payload.email ?? payload.sub,
      roles: Array.from(new Set(roles)),
    };
  }
}
