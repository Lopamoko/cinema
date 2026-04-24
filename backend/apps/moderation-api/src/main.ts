import { Logger, ValidationPipe, VersioningType } from '@nestjs/common';
import { NestFactory } from '@nestjs/core';
import { NestExpressApplication } from '@nestjs/platform-express';
import { DocumentBuilder, SwaggerModule } from '@nestjs/swagger';
import { Logger as PinoLogger } from 'nestjs-pino';
import { AppModule } from './app.module';
import { AppConfigService } from './config/app-config.service';

async function bootstrap() {
  const app = await NestFactory.create<NestExpressApplication>(AppModule, {
    bufferLogs: true,
  });
  app.useLogger(app.get(PinoLogger));

  app.enableVersioning({ type: VersioningType.URI, defaultVersion: '1' });
  app.enableShutdownHooks();

  // Strip unknown fields, coerce numeric query params, reject bad shapes at
  // the HTTP edge so controllers always see validated DTOs.
  app.useGlobalPipes(
    new ValidationPipe({
      transform: true,
      whitelist: true,
      forbidNonWhitelisted: true,
      transformOptions: { enableImplicitConversion: true },
    }),
  );

  const config = app.get(AppConfigService);

  // OpenAPI docs — handy for the admin UI team and for quick curl discovery.
  const swagger = new DocumentBuilder()
    .setTitle('Cinema Moderation API')
    .setDescription('Admin review queue + Temporal decision signals')
    .setVersion('0.1')
    .addBearerAuth({ type: 'http', scheme: 'bearer', bearerFormat: 'JWT' })
    .build();
  SwaggerModule.setup('docs', app, SwaggerModule.createDocument(app, swagger));

  await app.listen(config.httpPort);
  new Logger('bootstrap').log(
    `moderation-api listening on :${config.httpPort} (auth disabled: ${config.authDisabled})`,
  );
}

bootstrap().catch((err) => {
  // If the composition root itself blows up we have nothing better than console.
  // eslint-disable-next-line no-console
  console.error('fatal bootstrap error', err);
  process.exit(1);
});
