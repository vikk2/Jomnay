CREATE TABLE tbl_categories (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT      NOT NULL REFERENCES tbl_users (id),
    name       VARCHAR(50) NOT NULL,
    icon       VARCHAR(50),
    color      CHAR(7),                -- e.g. #FF8800
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

-- a user can't have two categories with the same name
CREATE UNIQUE INDEX uq_categories_user_name
    ON tbl_categories (user_id, LOWER(name))
    WHERE deleted_at IS NULL;