-- name: GetPost :one
select * from posts
where id = $1 limit 1;

-- name: ListPosts :many
select * from posts
order by property_id;

-- name: CreatePosts :one
insert into posts (
    property_id,
    social_account_id,
    content_text,
    status,
    platform_post_id,
    scheduled_at ) values (
        $1, $2, $3, $4, $5, $6
    )
    returning *;

-- name: UpdatePost :exec
update posts
   set content_text = $2,
        status = $3,
        platform_post_id = $4,
        scheduled_at = $5
where id = $1
returning *;

-- name: DeletePost :exec
delete from posts
where id = $1;
