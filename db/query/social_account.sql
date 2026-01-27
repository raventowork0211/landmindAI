-- name: GetSocialAccount :one
select * from social_accounts
where id = $1 limit 1;

-- name: ListSocialAccounts :many
select * from social_accounts
order by user_id;

-- name: CreateSocialAccount :one
insert into social_accounts (
    user_id,
    platform,
    access_token,
    page_id ) values (
        $1, $2, $3, $4
    )
    returning *;

-- name: UpdateSocialAccount :exec
update social_accounts
   set platform = $2,
        access_token = $3,
        page_id = $4
    where id = $1
    returning *;

-- name: DeleteSocialAccount :exec
delete from social_accounts
where id = $1;
