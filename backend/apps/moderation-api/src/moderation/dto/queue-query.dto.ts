import { IsIn, IsInt, IsISO8601, IsOptional, Max, Min } from 'class-validator';
import { Type } from 'class-transformer';
import { SubmissionStatus } from '../moderation.types';

const QUEUEABLE_STATUSES: SubmissionStatus[] = [
  'awaiting_review',
  'approved',
  'rejected',
  'invalid_media',
  'published',
  'failed',
];

export class QueueQueryDto {
  @IsOptional()
  @IsIn(QUEUEABLE_STATUSES)
  status: SubmissionStatus = 'awaiting_review';

  @IsOptional()
  @Type(() => Number)
  @IsInt()
  @Min(1)
  @Max(100)
  limit: number = 20;

  /** ISO8601 created_at of the last item on the previous page. */
  @IsOptional()
  @IsISO8601()
  cursor?: string;
}
