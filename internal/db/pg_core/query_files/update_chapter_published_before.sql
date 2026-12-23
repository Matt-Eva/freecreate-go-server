UPDATE chapters
SET published_before = true
WHERE user_id = @user_id AND uuid = @uuid
RETURNING
    published_before,
    writing_id,
    updated_at;