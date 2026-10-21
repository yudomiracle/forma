-- Администраторы
CREATE TABLE admin_users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email         text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);

-- Товары. Переводимые поля хранятся как JSON: {"ru": "...", "kk": "...", "en": "...", "zh": "..."}
CREATE TABLE products (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name        jsonb NOT NULL,
    description jsonb NOT NULL,
    price       integer NOT NULL CHECK (price >= 0),
    image_url   text NOT NULL,
    is_active   boolean NOT NULL DEFAULT true,
    sort_order  integer NOT NULL DEFAULT 0,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    -- русский перевод обязателен
    CONSTRAINT products_name_ru CHECK (coalesce(name ->> 'ru', '') <> ''),
    CONSTRAINT products_description_ru CHECK (coalesce(description ->> 'ru', '') <> '')
);

CREATE INDEX products_active_sort_idx ON products (is_active, sort_order);

-- Заявки
CREATE TABLE orders (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    -- порядковый номер для Telegram и админки, выдается базой автоматически
    number         integer GENERATED ALWAYS AS IDENTITY UNIQUE,
    -- при удалении товара заявка остается, а ссылка становится пустой
    product_id     uuid REFERENCES products (id) ON DELETE SET NULL,
    -- название и цена товара на момент заказа (для общей заявки пусто)
    product_name   text,
    product_price  integer,
    quantity       integer NOT NULL CHECK (quantity BETWEEN 1 AND 999),
    customer_name  text NOT NULL,
    customer_phone text NOT NULL,
    customer_email text,
    comment        text,
    lang           text NOT NULL CHECK (lang IN ('ru', 'kk', 'en', 'zh')),
    status         text NOT NULL DEFAULT 'new'
                   CHECK (status IN ('new', 'in_progress', 'done', 'cancelled')),
    telegram_sent  boolean NOT NULL DEFAULT false,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX orders_status_idx ON orders (status);
CREATE INDEX orders_created_idx ON orders (created_at DESC);