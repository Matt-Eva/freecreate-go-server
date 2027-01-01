SELECT (writings.id, writings.uuid, writings.title, writings.subtitle, writings.description, writings.topics, writings.tags, creators.uuid, creators.name) 
FROM writings  
INNER JOIN creators 
    ON creators.id = writings.creator_id 
WHERE writings.uuid = @uuid;