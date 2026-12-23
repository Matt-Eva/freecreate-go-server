UPDATE chapters
SET published = CASE
        WHEN published THEN FALSE
        ELSE TRUE
    END
WHERE user_id = @user_id AND uuid = @uuid
RETURNING
    published,
    published_before;
