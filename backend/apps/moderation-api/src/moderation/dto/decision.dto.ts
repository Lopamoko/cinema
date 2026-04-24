import { IsOptional, IsString, MaxLength, MinLength } from 'class-validator';

export class ApproveDto {
  /** Free-form moderator note, optional. Surfaced in the audit event. */
  @IsOptional()
  @IsString()
  @MaxLength(500)
  note?: string;
}

export class RejectDto {
  /**
   * Required. This text is surfaced to the uploader explaining why their
   * submission was rejected — be precise and policy-grounded.
   */
  @IsString()
  @MinLength(3)
  @MaxLength(500)
  reason!: string;
}
