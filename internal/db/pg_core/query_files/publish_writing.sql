UPDATE writings
SET published = CASE
        WHEN published THEN false
        ELSE true
    END,
    last_published = CASE
        WHEN NOT published_before THEN NOW()
        ELSE last_published
    END,
    published_before = true
WHERE user_id = @user_id AND uuid = @uuid
RETURNING 
    published,
    published_before,
    updated_at,
    id;