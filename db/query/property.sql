-- name: GetProperty :one
select * from properties
where id = $1 limit 1;

-- name: ListProperties :many
select * from properties;

-- name: CreateProperty :one
insert into properties (
    user_id,
    title, 
    address,
    district,
    city,
    price,
    price_unit,
    type,
    specs,
    features,
    vibe,
    status ) values (
        $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
    )
    returning *;

-- name: UpdateProperty :exec
update properties
   set address = $2,
        specs = $3,
        title = $4,
        district = $5,
        city = $6,
        price = $7,
        price_unit = $8,
        type = $9,
        features = $10,
        vibe = $11,
        status = $12
where id = $1
returning *;

-- name: DeleteProperty :exec
delete from properties
where id = $1;
