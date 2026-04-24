import { Module } from '@nestjs/common';
import { APP_GUARD } from '@nestjs/core';
import { PassportModule } from '@nestjs/passport';
import { JwtAuthGuard } from './jwt-auth.guard';
import { JwtStrategy } from './jwt.strategy';

/**
 * Registers the passport-jwt strategy and installs JwtAuthGuard globally via
 * APP_GUARD so every route is authenticated by default. Individual routes
 * can opt out with @Public() once we introduce one — Phase 3 has no
 * anonymous endpoints besides /health, which uses its own module-level
 * config.
 */
@Module({
  imports: [PassportModule.register({ defaultStrategy: 'jwt' })],
  providers: [JwtStrategy, { provide: APP_GUARD, useClass: JwtAuthGuard }],
  exports: [PassportModule],
})
export class AuthModule {}
