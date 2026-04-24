import {
  ConflictException,
  Injectable,
  Logger,
  NotFoundException,
} from '@nestjs/common';
import { ModeratorPrincipal } from '../auth/auth.types';
import { TemporalService } from '../temporal/temporal.service';
import { ModerationRepository } from './moderation.repository';
import {
  QueueFilter,
  QueuePage,
  SubmissionDetail,
  SubmissionStatus,
} from './moderation.types';

/**
 * Moderation decisions always map to a Temporal signal. We require the
 * submission to be in `awaiting_review` before sending — a double-approve
 * on a published submission would be confusing and a race against the
 * workflow terminating. 409 Conflict is the honest answer.
 */
const DECIDABLE_STATUSES: SubmissionStatus[] = ['awaiting_review'];

@Injectable()
export class ModerationService {
  private readonly log = new Logger(ModerationService.name);

  constructor(
    private readonly repo: ModerationRepository,
    private readonly temporal: TemporalService,
  ) {}

  listQueue(filter: QueueFilter): Promise<QueuePage> {
    return this.repo.listQueue(filter);
  }

  async getDetail(id: string): Promise<SubmissionDetail> {
    const detail = await this.repo.getById(id);
    if (!detail) {
      throw new NotFoundException(`submission ${id} not found`);
    }
    return detail;
  }

  async approve(id: string, note: string | undefined, moderator: ModeratorPrincipal) {
    const detail = await this.mustBeDecidable(id);
    await this.temporal.signalDecision(id, {
      approved: true,
      reason: note,
      moderatorId: moderator.id,
    });
    await this.repo.recordDecisionEvent(id, 'moderation.approved', {
      moderator: moderator.username,
      moderatorId: moderator.id,
      note: note ?? null,
    });
    this.log.log(
      `approved submission=${id} moderator=${moderator.username} title="${detail.title}"`,
    );
  }

  async reject(id: string, reason: string, moderator: ModeratorPrincipal) {
    const detail = await this.mustBeDecidable(id);
    await this.temporal.signalDecision(id, {
      approved: false,
      reason,
      moderatorId: moderator.id,
    });
    await this.repo.recordDecisionEvent(id, 'moderation.rejected', {
      moderator: moderator.username,
      moderatorId: moderator.id,
      reason,
    });
    this.log.log(
      `rejected submission=${id} moderator=${moderator.username} title="${detail.title}"`,
    );
  }

  private async mustBeDecidable(id: string): Promise<SubmissionDetail> {
    const detail = await this.repo.getById(id);
    if (!detail) throw new NotFoundException(`submission ${id} not found`);
    if (!DECIDABLE_STATUSES.includes(detail.status)) {
      throw new ConflictException(
        `submission is in status "${detail.status}"; expected one of [${DECIDABLE_STATUSES.join(', ')}]`,
      );
    }
    return detail;
  }
}
