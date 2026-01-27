CREATE TABLE IF NOT EXISTS social_accounts(
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    platform TEXT NOT NULL CHECK (platform IN ('facebook', 'tiktok')),
    access_token TEXT,
    page_id TEXT
);
