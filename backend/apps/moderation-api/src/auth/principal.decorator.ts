import { ExecutionContext, createParamDecorator } from '@nestjs/common';
import { ModeratorPrincipal } from './auth.types';

/**
 * Injects the authenticated ModeratorPrincipal into a controller handler.
 *   handler(@Principal() user: ModeratorPrincipal) { ... }
 *
 * When auth is disabled (MODERATION_API_AUTH_DISABLED=true) the JwtAuthGuard
 * attaches a stub principal so controllers do not have to branch.
 */
export const Principal = createParamDecorator(
  (_: unknown, ctx: ExecutionContext): ModeratorPrincipal => {
    const req = ctx.switchToHttp().getRequest<{ user?: ModeratorPrincipal }>();
    if (!req.user) {
      throw new Error('Principal() used on a route without JwtAuthGuard');
    }
    return req.user;
  },
);
