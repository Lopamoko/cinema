/**
 * ModeratorPrincipal is the post-authentication identity we expose to
 * controllers. Minimal on purpose — if a handler needs more claims, extend
 * here and adjust the strategy's validate() accordingly.
 */
export interface ModeratorPrincipal {
  /** Keycloak user id (sub claim). */
  id: string;
  /** Preferred username or email — shown in audit logs. */
  username: string;
  /** Realm + resource roles, flattened for guard simplicity. */
  roles: string[];
}

export const ROLE_MODERATOR = 'moderator';
export const ROLE_ADMIN = 'admin';
