-- name: CreatePost :one
insert into posts(created_at, updated_at, title, url, description, published_at, feed_id)
values($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetPostsForUser :many
select p.* 
from posts p
    inner join feeds f on f.id = p.feed_id
    inner join feed_follows ff on ff.feed_id = f.id
where
    ff.user_id = $1
order by p.published_at desc
limit $2;