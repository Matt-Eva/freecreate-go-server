UPDATE chapters
SET
    title = @title,
    chapter_number = @chapter_number
WHERE
    uuid = @uuid
AND
    user_id = @user_id
RETURNING
    (title, chapter_number);