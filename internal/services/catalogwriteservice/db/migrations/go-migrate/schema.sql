-- Add new schema named "public"
CREATE SCHEMA IF NOT EXISTS "public";
-- Set comment to schema: "public"
COMMENT ON SCHEMA "public" IS 'standard public schema';
-- Create "products" table
CREATE TABLE "public"."products" (
  "id" uuid NOT NULL DEFAULT uuid_generate_v4(),
  "name" text NULL,
  "description" text NULL,
  "price" numeric NULL,
  "is_available" boolean NULL,
  "image_url" text NULL,
  "shop_id" text NULL,
  "shop_name" text NULL,
  "created_at" timestamptz NULL,
  "updated_at" timestamptz NULL,
  "deleted_at" timestamptz NULL,
  PRIMARY KEY ("id")
);
