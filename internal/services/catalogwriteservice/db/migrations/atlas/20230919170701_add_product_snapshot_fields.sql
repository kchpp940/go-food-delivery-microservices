-- Add snapshot fields to products table
ALTER TABLE "public"."products"
  ADD COLUMN "is_available" boolean DEFAULT true,
  ADD COLUMN "image_url" text NULL,
  ADD COLUMN "shop_id" text NULL,
  ADD COLUMN "shop_name" text NULL;
