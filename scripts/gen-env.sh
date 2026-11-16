#!/usr/bin/env bash
# Создаёт .env из .env.example со случайными секретами. Существующий .env не трогает.
set -euo pipefail
cd "$(dirname "$0")/.."

if [ -e .env ]; then
  echo ".env уже есть, ничего не меняю. Удалите его, если нужен новый." >&2
  exit 1
fi
command -v openssl >/dev/null || { echo "нужен openssl" >&2; exit 1; }

pg=$(openssl rand -hex 16)
jwt=$(openssl rand -hex 32)
adm=$(openssl rand -base64 24 | tr -d '/+=\n' | cut -c1-16)

sed -e "s/^POSTGRES_PASSWORD=.*/POSTGRES_PASSWORD=$pg/" \
    -e "s/^JWT_SECRET=.*/JWT_SECRET=$jwt/" \
    -e "s/^ADMIN_PASSWORD=.*/ADMIN_PASSWORD=$adm/" \
    .env.example > .env
chmod 600 .env

echo ".env создан."
echo "Вход в админку: $(grep '^ADMIN_EMAIL=' .env | cut -d= -f2) / $adm"
echo "Telegram-токен и chat id впишите в .env сами (тестовый бот)."
