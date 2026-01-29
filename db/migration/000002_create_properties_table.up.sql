CREATE TABLE IF NOT EXISTS properties(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title text NOT NULL, 
    address VARCHAR NOT NULL,
    city VARCHAR NOT NULL,
    district VARCHAR NOT NULL,
    price INTEGER NOT NULL,
    price_unit VARCHAR NOT NULL CHECK (price_unit IN ('billion', 'million')),
    type VARCHAR NOT NULL CHECK (type IN ('sell', 'rent')),
    specs JSONB NOT NULL DEFAULT '{}'::jsonb,
    features TEXT[] NOT NULL DEFAULT '{}',
    vibe VARCHAR NOT NULL,
    status VARCHAR(10) NOT NULL
);
