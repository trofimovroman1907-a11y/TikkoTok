# TikkoTok

**Форк полноценного TikTok-клона с новым дизайном и сервером, который умеет
ходить в настоящий TikTok API.**

TikkoTok — это `CodingFervor/douyin-clone` (upstream-коммит
`3abf51f3a0c490ae628f03c7db5af902ba6a0f31`), взятый целиком: Go + Gin + SQLite
бэкенд, Vue 3 + Vite клиент, рекомендательная лента, лайки, комментарии,
подписки, избранное, уведомления, загрузка видео. Форк не переписывает
приложение с нуля — он переделывает уже готовый TikTok-клон: новый дизайн,
русский интерфейс, локальные медиа и мост к реальному API.

```
tikkotok/
├── backend/            Go 1.22 + Gin + SQLite (upstream, один драйвер заменён)
│   ├── cmd/server/     точка входа
│   ├── internal/       config, db, handlers, repositories, seed
│   └── data/           SQLite + сгенерированные видео, обложки, аватары
├── frontend/           Vue 3 + Vite + Vant (upstream + новый слой темы)
├── assets/             AI-кадры, из которых собраны видео ленты
└── scripts/            сборка медиа, локализация, зависимости Go
```

Демо-аккаунт: **admin / admin123**. Остальные сид-аккаунты
(`nova.rae`, `chef.bao`, `kenji.wears`, `ollie.k`, `mochi.cat`, `pixel.pat`,
`aurora.fields`, `fitwithlena`, `lofi.room`, `tiny.desk`) — пароль `tiktok123`.

## Что изменено относительно upstream

**Дизайн (основное).** Старая плоская тёмная тема заменена на систему
TikkoTok: чернильный фон `#07070b`, неоновый градиент cyan → pink, стеклянные
поверхности, скругления 18–24 px, собственный таб-бар с центральной кнопкой
«Создать», переработанная лента (шапка с табами, рейл действий, подпись,
прогресс-бар, шторка комментариев), профиль, поиск, инбокс и экран входа.
На десктопе приложение живёт в «телефоне» с подсветкой, на мобильном —
во весь экран (`frontend/src/style.css` + слои в компонентах).

**Меньше визуального шума.** Из ленты убраны экспериментальные оверлеи
upstream (переключатели качества/скорости/цикла, режим обоев и подборки,
скриншот-кнопка, дуэт, лишние кнопки в шапке). Логика осталась в коде —
убраны только элементы интерфейса. Отдельно спрятаны лишние контролы в
комментариях (перевод, реакции, голосование).

**Русский интерфейс.** `scripts/localize.py` — идемпотентный проход по
`frontend/src`: словарь ~350 строк переводит навигацию, ленту, комментарии,
профиль, поиск, инбокс, загрузку и вход. Контент сидов тоже переписан на
русском (см. `backend/internal/seed/seed.go`).

**Свои медиа вместо внешних CDN.** Upstream тянул видео с
`commondatastorage.googleapis.com`, обложки — с `picsum.photos`, аватары — с
`dicebear.com`. В песочнице этих хостов нет, и лента была бы пустой. Здесь
10 вертикальных кадров сгенерированы локально, `scripts/build-seed-media.py`
превращает их в 7-секундные mp4 (Ken Burns), обложки 720×1280 и аватары,
всё лежит в `backend/data/` и раздаётся самим сервером.

**Мост к настоящему TikTok.** `backend/internal/handler/bridge.go`:

- `GET /api/v1/bridge/status` — может ли этот хост достать `tiktok.com`
  (кэш 45 с, честный отчёт с кодом и текстом ошибки);
- `GET /api/v1/bridge/tiktok/trending?region=RU` — проксирует реальный
  `api/recommend/item_list` TikTok и маппит `itemList` в формат ленты.

Мост не выдумывает данные: если апстрим недоступен или требует подпись
(`msToken`/`X-Bogus`), эндпоинт возвращает `502` с причиной, а клиент
продолжает играть локальную ленту. В этой песочнице `tiktok.com`
недоступен, поэтому чип «TikTok API» в профиле показывает «нет доступа» —
это ожидаемое поведение, а не заглушка. На хосте с доступом к TikTok тот же
код начнёт отдавать реальные видео.

**Сборка под песочницу.** Go здесь не может ходить на `proxy.golang.org` и
ванити-хосты (`golang.org/x/*`, `google.golang.org`, `gopkg.in`,
`modernc.org`). `scripts/setup-go-deps.sh` клонирует их GitHub-исходники и
прописывает `replace` в `go.mod`; драйвер SQLite заменён на
`mattn/go-sqlite3` (CGO, `-tags sqlite_fts5`).

## Запуск

```bash
# 1. зависимости Go (один раз)
./scripts/setup-go-deps.sh

# 2. бэкенд
cd backend
GOPROXY=off CGO_ENABLED=1 go build -tags sqlite_fts5 -o bin/tikkotok-server ./cmd/server
DB_PATH=data/app.db PORT=8080 ./bin/tikkotok-server

# 3. клиент (в другом терминале)
cd frontend
npm install
npm run dev        # http://localhost:5173, /api и медиа проксируются на :8080
```

Прод-сборка — `npm run build` в `frontend/`, раздача статики любым сервером
рядом с API. Docker Compose из upstream оставлен как есть.

## API

Полный набор upstream-эндпоинтов сохранён (`/api/v1/videos/feed`,
`/videos/recommend`, `/videos/:id/like`, `/comments`, `/users/:id/follow`,
`/notifications`, `/dm`, `/admin/videos` и т.д. — см.
`backend/internal/server/router.go`), плюс два эндпоинта моста выше.

## Лицензия и благодарности

Код — MIT, © Coding Fervor (см. `LICENSE`). Оригинальный README —
`README.upstream.md`. TikkoTok — независимый форк, не связанный с TikTok или
ByteDance; проект использует только публичные веб-эндпоинты и собственный
демо-контент.
