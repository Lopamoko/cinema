import {
  Body,
  Controller,
  Get,
  HttpCode,
  HttpStatus,
  Logger,
  Param,
  ParseUUIDPipe,
  Post,
  Query,
} from '@nestjs/common';
import { ModeratorPrincipal, ROLE_ADMIN, ROLE_MODERATOR } from '../auth/auth.types';
import { Principal } from '../auth/principal.decorator';
import { Roles } from '../auth/roles.decorator';
import { ApproveDto, RejectDto } from './dto/decision.dto';
import { QueueQueryDto } from './dto/queue-query.dto';
import {
  QueueResponse,
  SubmissionDetailResponse,
  toDetailResponse,
  toQueueResponse,
} from './dto/response.dto';
import { ModerationService } from './moderation.service';

@Roles(ROLE_MODERATOR, ROLE_ADMIN)
@Controller({ path: 'moderation/submissions', version: '1' })
export class ModerationController {
  private readonly log = new Logger(ModerationController.name);

  constructor(private readonly service: ModerationService) {}

  @Get()
  async list(@Query() q: QueueQueryDto): Promise<QueueResponse> {
    const page = await this.service.listQueue({
      status: q.status,
      limit: q.limit,
      cursor: q.cursor,
    });
    return toQueueResponse(page);
  }

  @Get(':id')
  async detail(
    @Param('id', new ParseUUIDPipe({ version: '4' })) id: string,
  ): Promise<SubmissionDetailResponse> {
    const detail = await this.service.getDetail(id);
    return toDetailResponse(detail);
  }

  @Post(':id/approve')
  @HttpCode(HttpStatus.ACCEPTED)
  async approve(
    @Param('id', new ParseUUIDPipe({ version: '4' })) id: string,
    @Body() body: ApproveDto,
    @Principal() user: ModeratorPrincipal,
  ): Promise<void> {
    await this.service.approve(id, body.note, user);
  }

  @Post(':id/reject')
  @HttpCode(HttpStatus.ACCEPTED)
  async reject(
    @Param('id', new ParseUUIDPipe({ version: '4' })) id: string,
    @Body() body: RejectDto,
    @Principal() user: ModeratorPrincipal,
  ): Promise<void> {
    await this.service.reject(id, body.reason, user);
  }
}
