import { ConflictException, NotFoundException } from '@nestjs/common';
import { Test, TestingModule } from '@nestjs/testing';
import { ModeratorPrincipal, ROLE_MODERATOR } from '../auth/auth.types';
import { TemporalService } from '../temporal/temporal.service';
import { ModerationRepository } from './moderation.repository';
import { ModerationService } from './moderation.service';
import { SubmissionDetail, SubmissionStatus } from './moderation.types';

function fakeDetail(status: SubmissionStatus): SubmissionDetail {
  const now = new Date('2026-04-24T10:00:00Z');
  return {
    id: '11111111-1111-1111-1111-111111111111',
    walletAddress: '0xabc',
    walletChain: 'eip155',
    arweaveTxId: 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMN012',
    title: 'Test film',
    description: '',
    tags: [],
    status,
    errorReason: null,
    probeResult: {},
    createdAt: now,
    updatedAt: now,
    artifacts: [],
    recentEvents: [],
  };
}

function fakeModerator(): ModeratorPrincipal {
  return { id: 'mod-1', username: 'alice', roles: [ROLE_MODERATOR] };
}

describe('ModerationService', () => {
  let service: ModerationService;
  let repo: jest.Mocked<ModerationRepository>;
  let temporal: jest.Mocked<TemporalService>;

  beforeEach(async () => {
    const repoMock: Partial<jest.Mocked<ModerationRepository>> = {
      getById: jest.fn(),
      recordDecisionEvent: jest.fn().mockResolvedValue(undefined),
      listQueue: jest.fn(),
    };
    const temporalMock: Partial<jest.Mocked<TemporalService>> = {
      signalDecision: jest.fn().mockResolvedValue(undefined),
    };

    const module: TestingModule = await Test.createTestingModule({
      providers: [
        ModerationService,
        { provide: ModerationRepository, useValue: repoMock },
        { provide: TemporalService, useValue: temporalMock },
      ],
    }).compile();

    service = module.get(ModerationService);
    repo = module.get(ModerationRepository);
    temporal = module.get(TemporalService);
  });

  describe('approve', () => {
    it('signals Temporal and records an audit event', async () => {
      const detail = fakeDetail('awaiting_review');
      repo.getById.mockResolvedValue(detail);

      await service.approve(detail.id, 'looks good', fakeModerator());

      expect(temporal.signalDecision).toHaveBeenCalledWith(detail.id, {
        approved: true,
        reason: 'looks good',
        moderatorId: 'mod-1',
      });
      expect(repo.recordDecisionEvent).toHaveBeenCalledWith(
        detail.id,
        'moderation.approved',
        expect.objectContaining({ moderator: 'alice', moderatorId: 'mod-1', note: 'looks good' }),
      );
    });

    it('rejects with 409 when status is not awaiting_review', async () => {
      const detail = fakeDetail('published');
      repo.getById.mockResolvedValue(detail);

      await expect(service.approve(detail.id, undefined, fakeModerator())).rejects.toBeInstanceOf(
        ConflictException,
      );
      expect(temporal.signalDecision).not.toHaveBeenCalled();
    });

    it('throws NotFound when submission does not exist', async () => {
      repo.getById.mockResolvedValue(null);
      await expect(service.approve('missing', undefined, fakeModerator())).rejects.toBeInstanceOf(
        NotFoundException,
      );
    });
  });

  describe('reject', () => {
    it('signals Temporal with approved=false and reason', async () => {
      const detail = fakeDetail('awaiting_review');
      repo.getById.mockResolvedValue(detail);

      await service.reject(detail.id, 'copyright violation', fakeModerator());

      expect(temporal.signalDecision).toHaveBeenCalledWith(detail.id, {
        approved: false,
        reason: 'copyright violation',
        moderatorId: 'mod-1',
      });
      expect(repo.recordDecisionEvent).toHaveBeenCalledWith(
        detail.id,
        'moderation.rejected',
        expect.objectContaining({ reason: 'copyright violation' }),
      );
    });

    it('rejects a second decision on already-rejected submission', async () => {
      const detail = fakeDetail('rejected');
      repo.getById.mockResolvedValue(detail);

      await expect(
        service.reject(detail.id, 'double check', fakeModerator()),
      ).rejects.toBeInstanceOf(ConflictException);
      expect(temporal.signalDecision).not.toHaveBeenCalled();
    });
  });

  describe('getDetail', () => {
    it('returns the detail as the repo supplies it', async () => {
      const detail = fakeDetail('awaiting_review');
      repo.getById.mockResolvedValue(detail);
      await expect(service.getDetail(detail.id)).resolves.toBe(detail);
    });

    it('throws NotFound when the submission is unknown', async () => {
      repo.getById.mockResolvedValue(null);
      await expect(service.getDetail('missing')).rejects.toBeInstanceOf(NotFoundException);
    });
  });
});
