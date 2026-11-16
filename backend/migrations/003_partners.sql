-- Партнёры. Название не переводится, ссылка на сайт необязательна.
-- logo_url это путь вида /uploads/<uuid>.png, полученный от /api/admin/uploads.
CREATE TABLE partners (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name        text NOT NULL CHECK (char_length(btrim(name)) BETWEEN 1 AND 100),
    logo_url    text NOT NULL,
    website_url text,
    is_active   boolean NOT NULL DEFAULT true,
    sort_order  integer NOT NULL DEFAULT 0,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX partners_active_sort_idx ON partners (is_active, sort_order);
