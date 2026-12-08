CREATE TABLE tbl_users (
    id               BIGSERIAL PRIMARY KEY,
    name             VARCHAR(100) NOT NULL,
    email            VARCHAR(255) NOT NULL,
    password_hash    TEXT         NOT NULL,
    default_currency CHAR(3)      NOT NULL DEFAULT 'USD'
                     CHECK (default_currency IN ('USD', 'KHR')),
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at       TIMESTAMPTZ
);

-- one account per email (case-insensitive), ignoring deleted users
CREATE UNIQUE INDEX uq_users_email
    ON tbl_users (LOWER(email))
    WHERE deleted_at IS NULL;