UPDATE chapter_content
SET
    json_content = @json_content
WHERE  
    chapter_uuid = @chapter_uuid
AND
    user_uuid = @user_uuid
RETURNING
    (json_content);