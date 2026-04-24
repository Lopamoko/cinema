import { SetMetadata } from '@nestjs/common';

export const IS_PUBLIC_META = 'isPublic';

/**
 * @Public() opts a route out of the global JwtAuthGuard. Used for
 * /health endpoints — probes must not carry credentials.
 */
export const Public = () => SetMetadata(IS_PUBLIC_META, true);
