CREATE TABLE IF NOT EXISTS properties(
    id serial PRIMARY KEY,
    CONSTRAINT user_id FOREIGN KEY(id) REFERENCES users(id),
    address VARCHAR NOT NULL,
    specs JSONB,
    status VARCHAR(10) NOT NULL,
);
