UPDATE writings
SET last_published = @last_published
WHERE id = @writing_id AND user_id = @user_id
RETURNING last_published;