ALTER TABLE admin_users
    ADD COLUMN can_manage_accounts boolean NOT NULL DEFAULT false,
    ADD COLUMN telegram_chat_id bigint;

UPDATE admin_users SET can_manage_accounts = true
WHERE id = (SELECT id FROM admin_users ORDER BY created_at, id LIMIT 1);

CREATE UNIQUE INDEX admin_users_single_owner ON admin_users (can_manage_accounts) WHERE can_manage_accounts;
CREATE UNIQUE INDEX admin_users_telegram_chat ON admin_users (telegram_chat_id) WHERE telegram_chat_id IS NOT NULL;

CREATE TABLE admin_telegram_links (
    admin_id uuid PRIMARY KEY REFERENCES admin_users (id) ON DELETE CASCADE,
    token_hash bytea NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL
);
