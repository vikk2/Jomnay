CREATE TABLE tbl_expenses (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT       NOT NULL REFERENCES tbl_users (id),
    category_id BIGINT       NOT NULL REFERENCES tbl_categories (id),
    amount      BIGINT       NOT NULL CHECK (amount > 0),   -- cents (USD) or riel (KHR)
    currency    CHAR(3)      NOT NULL CHECK (currency IN ('USD', 'KHR')),
    note        VARCHAR(255),
    spent_at    TIMESTAMPTZ  NOT NULL,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

-- the app's main query: "my expenses, newest first, for a month"
CREATE INDEX idx_expenses_user_spent
    ON tbl_expenses (user_id, spent_at DESC, id DESC)
    WHERE deleted_at IS NULL;