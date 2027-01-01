SELECT (title, subtitle, description, writing_type, topics, uuid, creator.name, creator.uuid)
FROM writings
INNER JOIN creators
ON 
    creators.id = writings.creator_id
WHERE
    writings.writing_type IN @writing_types
AND
    @writing_topics IN writings.topics
ORDER BY
    writings.rel_rank
LIMIT
    50;