-- name: GetMediaAsset :one
SELECT * FROM media_assets
WHERE id = $1 LIMIT 1;

-- name: ListMediaAssets :many
SELECT * FROM media_assets
ORDER BY minio_path;

-- name: CreateMediaAsset :one
INSERT INTO media_assets (
    property_id,
    minio_bucket,
    minio_path,
    media_type,
    is_processed ) VALUES (
        $1, $2, $3, $4, $5
    )
    RETURNING *;

-- name: UpdateMediaAsset :exec
UPDATE media_assets
   set minio_path = $2,
        media_type = $3,
        is_processed = $4,
        minio_bucket = $5
WHERE property_id = $1
RETURNING *;

-- name: DeleteMediaAsset :exec
DELETE FROM media_assets
WHERE id = $1;
