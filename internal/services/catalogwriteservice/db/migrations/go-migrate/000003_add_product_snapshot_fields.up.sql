ALTER TABLE products
ADD COLUMN is_available boolean DEFAULT true,
ADD COLUMN image_url text,
ADD COLUMN shop_id text,
ADD COLUMN shop_name text;
