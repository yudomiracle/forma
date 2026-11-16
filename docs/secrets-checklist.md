# Секреты и тестовый Telegram: что сделать перед сдачей

## 1. Отозвать то, что уже засветилось

В `backend/env.sh` лежали рабочие значения: токен основного Telegram-бота, chat id, пароль админа и `JWT_SECRET`. Считайте их скомпрометированными.

- [ ] @BotFather → `/mybots` → основной бот → API Token → **Revoke current token**. Новый токен только в локальный `.env`.
- [ ] Новые `JWT_SECRET`, `ADMIN_PASSWORD`, `POSTGRES_PASSWORD`: `./scripts/gen-env.sh`.
- [ ] Для проверяющих: новый бот в @BotFather (`/newbot`), отдельный чат или группа, их токен и chat id в `.env` на стенде проверяющих. Токен основного бота им не передавать.

## 2. Проверить историю Git

В корне репозитория:

```bash
git log --all --oneline -- '*env.sh' '*.env'               # когда-либо коммитились?
git log --all -p -G'[0-9]{8,10}:AA[A-Za-z0-9_-]{30,}' | head   # похожее на токен бота
git ls-files | grep -E 'env\.sh|\.env$|\.DS_Store|backend/forma$|uploads/'   # лишнее в индексе сейчас
```

Если первая или вторая команда что-то нашла:

```bash
pip install git-filter-repo
git filter-repo --path backend/env.sh --invert-paths     # выкинуть файл из всей истории
git push --force --all                                    # если есть удалённый репозиторий
```

Перепись истории вторична: после отзыва токена старое значение уже бесполезно. Но пароль админа и `JWT_SECRET` из старого файла тоже не должны остаться в рабочем окружении.

Если в индексе нашлись `.DS_Store`, бинарник `backend/forma` или `backend/uploads/`: `git rm -r --cached <путь>` и коммит (правила уже есть в `.gitignore`).

## 3. Итоговая проверка

- [ ] `git ls-files | xargs grep -lE 'AA[A-Za-z0-9_-]{30,}|MySecret'` ничего не находит.
- [ ] В репозитории есть `.env.example`, самого `.env` нет.
- [ ] На стенде проверяющих свой `.env` с тестовым ботом.
