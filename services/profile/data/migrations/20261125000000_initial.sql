CREATE SCHEMA "profile";

CREATE TABLE "profile"."profile" (
    "id" uuid NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "deleted_at" timestamptz NULL,
    "username" varchar NOT NULL,
    PRIMARY KEY ("id")
);

CREATE INDEX "profile_updated_at" ON "profile"."profile" ("updated_at");
CREATE INDEX "profile_deleted_at" ON "profile"."profile" ("deleted_at");
