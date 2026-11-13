-- Категории товаров. Название хранится на четырех языках: {"ru": "...", "kk": "...", "en": "...", "zh": "..."}
CREATE TABLE categories (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    -- короткое имя для адреса: office-chairs
    slug       text NOT NULL UNIQUE,
    name       jsonb NOT NULL,
    is_active  boolean NOT NULL DEFAULT true,
    sort_order integer NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT categories_slug_format
        CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND char_length(slug) BETWEEN 2 AND 60),
    -- русское название обязательно
    CONSTRAINT categories_name_ru CHECK (coalesce(name ->> 'ru', '') <> '')
);

CREATE INDEX categories_active_sort_idx ON categories (is_active, sort_order);

-- Категория товара необязательна. При удалении категории товары остаются без категории.
ALTER TABLE products
    ADD COLUMN category_id uuid REFERENCES categories (id) ON DELETE SET NULL;

CREATE INDEX products_category_idx ON products (category_id);