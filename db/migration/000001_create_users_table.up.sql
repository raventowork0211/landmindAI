CREATE TABLE IF NOT EXISTS users(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    fullname VARCHAR (50) NOT NULL,
    username VARCHAR (50) UNIQUE NOT NULL,
    password VARCHAR (300) NOT NULL,
    email VARCHAR (300) UNIQUE NOT NULL,
    role VARCHAR (10) NOT NULL,
    avatar VARCHAR NOT NULL,
    otp_secret VARCHAR NOT NULL,
    access_token VARCHAR NOT NULL,
    refresh_token VARCHAR NOT NULL,
    create_at date,
    update_at date,
    last_login_at date,
    active bool
);
