/**
 * TypeScript mirror of the Go-side contracts in
 * backend/packages/contracts/ingest.go. Kept as string literals and a
 * payload interface — no runtime dep on a Go package.
 *
 * When the canonical Go contract changes, update here in the same PR.
 */

export const MODERATION_DECISION_SIGNAL = 'moderation.decision';

export interface ModerationDecisionPayload {
  approved: boolean;
  reason?: string;
  moderatorId?: string;
}

export function workflowIdFor(submissionId: string): string {
  return `ingest-submission-${submissionId}`;
}
