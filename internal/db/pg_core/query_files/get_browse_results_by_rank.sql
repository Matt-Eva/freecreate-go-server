SELECT (writings.title, writings.subtitle, writings.description, writings.writing_type, writings.topics, writings.uuid, creators.name, creators.uuid)
FROM writings
INNER JOIN creators
ON 
    creators.id = writings.creator_id
WHERE
    writings.writing_type = @writing_type
ORDER BY
    writings.rank
LIMIT
    50;