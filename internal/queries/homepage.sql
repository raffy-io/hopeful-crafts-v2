-- name: GetHomepage :one
SELECT * FROM homepage
where id = 1 LIMIT 1;

-- name: UpsertHomepage :exec
INSERT INTO homepage (id, hero_image,hero_image_alt,hero_heading,hero_subheading) VALUES (?,?,?,?,?)
ON CONFLICT(id) DO UPDATE SET 
    hero_image = excluded.hero_image,
    hero_image_alt = excluded.hero_image_alt,
    hero_heading = excluded.hero_heading,
    hero_subheading = excluded.hero_subheading;