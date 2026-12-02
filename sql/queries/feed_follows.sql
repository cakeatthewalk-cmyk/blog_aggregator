-- name: CreateFeedFollow :one
with inserted_feed_follow as (
    INSERT INTO feed_follows (id, created_at, updated_at, user_id, feed_id)
    VALUES ($1, $2, $3, $4, $5)
    RETURNING *
)
select iff.* , feeds.name as feed_name, users.name as user_name
from inserted_feed_follow iff 
    inner join feeds on iff.feed_id = feeds.id
    inner join users on iff.user_id = users.id ;

-- name: GetFeedFollowsForUser :many
SELECT 
    ff.*,
    u.name as user_name,
    f.name as feed_name
FROM feed_follows ff
    inner join users u on u.id = ff.user_id
    inner join feeds f on f.id = ff.feed_id
WHERE
    ff.user_id = $1;

-- name: DeleteFeedFollow :exec
delete from feed_follows where user_id = $1 and feed_id = $2;