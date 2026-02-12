CREATE TABLE IF NOT EXISTS homepage (
    id INTEGER PRIMARY KEY,
    hero_image text NOT NULL,
    hero_image_alt text NOT NULL,
    hero_heading text NOT NULL,
    hero_subheading text NOT NULL
);


CREATE TABLE IF NOT EXISTS products (
    id INTEGER PRIMARY KEY,
    product_image_url text NOT NULL,
    product_image_id text NOT NULL,
    product_name text NOT NULL,
    product_price INTEGER NOT NULL,
    product_description text NOT NULL 
);