CREATE TABLE IF NOT EXISTS media_assets(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    minio_bucket VARCHAR(50) NOT NULL,
    minio_path VARCHAR(300) NOT NULL,
    media_type VARCHAR(50) NOT NULL,
    is_processed BOOLEAN NOT NULL DEFAULT FALSE
);
