-- Контент сайта: одна строка с опубликованным документом {ru: {...}, kk: {...}, en: {...}, zh: {...}}.
-- published_at = NULL значит «ещё ни разу не публиковали».
CREATE TABLE site_content (
    id           boolean PRIMARY KEY DEFAULT true CHECK (id),
    content      jsonb NOT NULL DEFAULT '{}'::jsonb,
    published_at timestamptz
);

INSERT INTO site_content (id) VALUES (true);

-- Профиль администратора
ALTER TABLE admin_users
    ADD COLUMN first_name         text    NOT NULL DEFAULT '',
    ADD COLUMN last_name          text    NOT NULL DEFAULT '',
    ADD COLUMN phone              text    NOT NULL DEFAULT '',
    ADD COLUMN avatar_url         text    NOT NULL DEFAULT '',
    ADD COLUMN time_zone          text    NOT NULL DEFAULT 'Asia/Almaty',
    ADD COLUMN notify_orders      boolean NOT NULL DEFAULT true,
    ADD COLUMN notify_catalog     boolean NOT NULL DEFAULT false,
    ADD COLUMN notify_weekly      boolean NOT NULL DEFAULT false,
    ADD COLUMN two_factor_enabled boolean NOT NULL DEFAULT false;

-- Сеансы входа. Идентификатор сеанса лежит в токене (поле jti), поэтому
-- сеанс можно отозвать на сервере: токен перестанет работать сразу.
CREATE TABLE admin_sessions (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    admin_id     uuid NOT NULL REFERENCES admin_users (id) ON DELETE CASCADE,
    device       text NOT NULL DEFAULT '',
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    expires_at   timestamptz NOT NULL,
    revoked_at   timestamptz
);

CREATE INDEX admin_sessions_admin_idx ON admin_sessions (admin_id);
