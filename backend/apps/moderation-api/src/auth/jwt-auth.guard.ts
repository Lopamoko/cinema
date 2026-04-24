import { ExecutionContext, ForbiddenException, Injectable, Logger } from '@nestjs/common';
import { Reflector } from '@nestjs/core';
import { AuthGuard } from '@nestjs/passport';
import { AppConfigService } from '../config/app-config.service';
import { ModeratorPrincipal, ROLE_ADMIN, ROLE_MODERATOR } from './auth.types';
import { IS_PUBLIC_META } from './public.decorator';
import { ROLES_META } from './roles.decorator';

/**
 * Global guard:
 *  1. In dev (MODERATION_API_AUTH_DISABLED=true) attaches a stub principal
 *     and short-circuits. Never used in prod — the config schema allows it
 *     but the deploy pipeline should set it to false.
 *  2. Otherwise runs the passport-jwt strategy (issuer/audience/signature
 *     checks) then enforces the role list carried by @Roles().
 */
@Injectable()
export class JwtAuthGuard extends AuthGuard('jwt') {
  private readonly log = new Logger(JwtAuthGuard.name);

  constructor(
    private readonly reflector: Reflector,
    private readonly config: AppConfigService,
  ) {
    super();
  }

  async canActivate(context: ExecutionContext): Promise<boolean> {
    const isPublic = this.reflector.getAllAndOverride<boolean>(IS_PUBLIC_META, [
      context.getHandler(),
      context.getClass(),
    ]);
    if (isPublic) return true;

    if (this.config.authDisabled) {
      // Attach a realistic-looking principal so downstream decorators work.
      const req = context.switchToHttp().getRequest<{ user?: ModeratorPrincipal }>();
      if (!req.user) {
        req.user = {
          id: 'dev-moderator',
          username: 'dev-moderator',
          roles: [ROLE_MODERATOR, ROLE_ADMIN],
        };
      }
      return this.enforceRoles(context, req.user);
    }

    const base = await super.canActivate(context);
    if (!base) return false;

    const req = context.switchToHttp().getRequest<{ user?: ModeratorPrincipal }>();
    if (!req.user) {
      this.log.warn('passport populated no user');
      return false;
    }
    return this.enforceRoles(context, req.user);
  }

  private enforceRoles(ctx: ExecutionContext, user: ModeratorPrincipal): boolean {
    const required = this.reflector.getAllAndOverride<string[]>(ROLES_META, [
      ctx.getHandler(),
      ctx.getClass(),
    ]);
    if (!required || required.length === 0) return true;

    const ok = required.some((r) => user.roles.includes(r));
    if (!ok) {
      throw new ForbiddenException(
        `requires one of [${required.join(', ')}]; principal has [${user.roles.join(', ')}]`,
      );
    }
    return true;
  }
}
