import { SetMetadata } from '@nestjs/common';

export const ROLES_META = 'roles';

/**
 * @Roles('moderator') on a route requires the caller's JWT to carry that
 * role. Stackable — multiple roles means any-of.
 */
export const Roles = (...roles: string[]) => SetMetadata(ROLES_META, roles);
