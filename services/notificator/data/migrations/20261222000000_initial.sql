-- Create notificator schema
CREATE SCHEMA IF NOT EXISTS "notificator";

-- Create notificator_status enum type
CREATE TYPE "notificator"."notificator_status" AS ENUM (
  'NOTIFICATOR_STATUS_ACTIVE',
  'NOTIFICATOR_STATUS_INACTIVE',
  'NOTIFICATOR_STATUS_DELETED'
);

-- Create notificators table
CREATE TABLE "notificator"."notificators" (
  "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  "name" TEXT NOT NULL,
  "channel" TEXT,
  "template" TEXT,
  "subject" TEXT,
  "status" "notificator"."notificator_status" DEFAULT 'NOTIFICATOR_STATUS_ACTIVE',
  "created_at" TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  "updated_at" TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT notificators_pkey PRIMARY KEY ("id")
);

-- Create indexes
CREATE INDEX IF NOT EXISTS "notificators_created_at_idx" ON "notificator"."notificators" ("created_at");
CREATE INDEX IF NOT EXISTS "notificators_status_idx" ON "notificator"."notificators" ("status");
CREATE INDEX IF NOT EXISTS "notificators_name_idx" ON "notificator"."notificators" ("name");

-- Create outbox tables for event delivery
CREATE TABLE "notificator"."outbox" (
  "event_id" UUID PRIMARY KEY,
  "event_data" BYTEA NOT NULL,
  "forwarded_at" TIMESTAMPTZ
);

CREATE TABLE "notificator"."outbox_offsets" (
  "topic" TEXT NOT NULL,
  "offset" BIGINT NOT NULL,
  PRIMARY KEY ("topic")
);
