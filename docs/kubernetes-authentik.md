# Logseq в Kubernetes с Authentik

Тенант — отдельный экземпляр Go-шлюза, стандартного sync-сервера Logseq и web-клиента,
с собственными namespace, PVC и HTTPS origin. Например, `personal.notes.example.com`
и `family.notes.example.com`. Один Pod содержит три контейнера; Service публикует
только порт Go-шлюза. Масштабирование — добавление тенантов, а не увеличение числа
реплик: SQLite sync-сервера требует один активный экземпляр на том.

## Что добавлено

- `gateway/`: Go-сервис с OpenAPI, слоями handler/service/repository, OIDC Authorization
  Code + PKCE, проверкой nonce, подписи, issuer и audience.
- `web/`: небольшой TypeScript bootstrap перед запуском Logseq.
- `patches/web-authentik.patch`: адаптация точек входа авторизации в трёх файлах
  Logseq. Схема базы, sync-протокол и права на графы не меняются.
- `images/web-authentik/`: отдельный web-образ; исходный `images/web/` остаётся доступен.
- `deploy/kubernetes/base/`: переносимые ConfigMap, Service и StatefulSet.
  PVC, маршруты и NetworkPolicy приведены отдельно в `examples/`.
- `deploy/authentik/blueprint.example.yaml`: пример провайдера и scope mappings.

## Идентичность и права

В Authentik нужен confidential OAuth2/OIDC provider со scopes
`openid profile email offline_access groups logseq` и точными redirect URI
`https://<tenant-host>/selfhost/callback` для каждого тенанта. Scope `logseq`
добавляет `logseq_user_id = str(request.user.uuid)`; scope `groups` — список имён
групп пользователя. Пример blueprint читает client ID и secret из переменных
`AUTHENTIK_LOGSEQ_CLIENT_ID` и `AUTHENTIK_LOGSEQ_CLIENT_SECRET`.

Для личного тенанта задайте `tenantType: personal` и ровно один UUID в
`allowedUserIds`. Имя пользователя и email не используются для выбора владельца.
Для общего — `tenantType: shared`, пустой `allowedUserIds` и разрешённые группы
в `allowedGroups`. Помимо членства в группе, пользователь должен иметь доступ к
самому приложению Authentik. Пустая или некорректная политика запрещает запуск.

Членство в общем тенанте разрешает вход в его экземпляр. Права на отдельные графы
остаются стандартными: владелец приглашает другого участника через интерфейс
Logseq. Перед приглашением участнику нужно войти в этот общий тенант, чтобы
sync-сервер зарегистрировал его UUID и email. Это особенно важно для обмена
ключами E2EE. Разделение на тенанты само по себе не делает все графы общедоступными.

Go-шлюз хранит refresh token Authentik на сервере, в зашифрованных AES-GCM записях.
Браузер получает случайный HttpOnly, Secure, SameSite=Lax cookie и короткоживущий
внутренний JWT. Этот JWT привязан к issuer, audience и RSA-ключу конкретного
тенанта и сохраняет UUID пользователя. Поля `cognito:*` нужны только для
совместимости со стандартным sync-сервером; обращения к Cognito для входа нет.

Каждый HTTP- и WebSocket-запрос требует действующего сеанса. Шлюз удаляет
переданные клиентом Authorization, cookie и операторские заголовки при обращении
к backend и самостоятельно подписывает действующую личность. URL-параметр `token`
также удаляется. Проверки подписи sync-сервера остаются включёнными.

Свежие OIDC claims запрашиваются не реже раза в пять минут; активные WebSocket
соединения проверяются каждые 30 секунд. Удаление из группы закрывает доступ после
ближайшего обновления claims. Выход из приложения немедленно отзывает сеанс и
закрывает его соединения. Сеанс имеет абсолютный срок восемь часов.

## Развёртывание

1. Создайте отдельный namespace для каждого тенанта. Настройте DNS и TLS.
2. Создайте Authentik provider по примеру и назначьте доступ пользователям.
3. Создайте в namespace обычный Secret `logseq-credentials` с ключами
   `oidc-client-secret` и `session-secret`. Последний — base64 от 32 случайных байт,
   отдельный для каждого тенанта, например `openssl rand -base64 32`.
   Используйте Vault/External Secrets либо создайте Secret локально. Его значения
   не должны попадать в Git, ConfigMap, Docker build args или логи CI.
4. Создайте PVC `logseq-data` по примеру. Для SQLite используйте локальный или
   блочный том с корректными POSIX locking/fsync; NFS для этой базы не выбирайте.
5. Создайте Kustomize overlay над `base/`: задайте namespace, замените
   `logseq-config.data.config.yaml`, issuer/audience/base URL контейнера sync
   и закрепите теги или digest образов. Пример настроек —
   `gateway/config/config.example.yaml`. Секреты в YAML оставьте пустыми:
   шлюз читает их из `OIDC_CLIENT_SECRET` и `SESSION_SECRET`.
6. Примените NetworkPolicy, адаптировав selectors ingress-контроллера, DNS и
   разрешённый выход к Authentik. Порты 8080 и 8787 не должны быть доступны
   соседним Pod или ingress. Сеть должна действительно исполнять NetworkPolicy.
7. Добавьте HTTPS HTTPRoute к Service `logseq:80`. Сохраняйте исходный Host.
   Для внутреннего CA подключите доверенный bundle через `SSL_CERT_FILE`;
   отключать TLS-проверку не требуется.

Публичный base намеренно содержит только демонстрационные адреса и UUID.
Замените их до запуска. Теги `dev` тоже требуют замены: workflow `tenant-stack`
публикует образы `ghcr.io/<owner>/logseq-selfhost-{gateway,web-authentik}:sha-<commit>`.
На форке GitHub может потребоваться однократно включить Actions и сделать
созданные GHCR packages публичными. Sync-образ закреплён по digest исходной сборки.

## Локальная разработка и проверки

Нужны Go 1.27, Node 24, npm, Docker и kubectl для рендера манифестов.

```bash
make test lint generate web manifests
git diff --exit-code -- gateway/internal/handler/rest/web/gen
docker build -f gateway/Dockerfile -t logseq-selfhost-gateway:dev .
docker build -f images/web-authentik/Dockerfile \
  --build-arg LOGSEQ_REF="$(cat images/web/UPSTREAM_LOGSEQ_DB_REF)" \
  -t logseq-selfhost-web-authentik:dev .
```

Интеграционные тесты используют временный HTTPS OIDC provider, настоящие подписи,
файловое хранилище и HTTP/WebSocket-протоколы. Рабочие кластер и IdP им не нужны.
Отдельная команда `make test-sync` запускает закреплённый стандартный sync-образ
в Docker и проверяет создание графа, запрет чужому UUID и выдачу прав участнику.

Тесты проверяют в том числе чужой tenant cookie, неправильные issuer/audience/nonce,
отозванную группу, CSRF, подмену заголовков, шифрование хранилища и выход.

Если download.clojure.org недоступен из Docker, заранее загрузите закреплённый
архив CLI в отдельный каталог под именем `clojure.tar.gz` и добавьте
`--build-context clojure-cache=/absolute/path/to/catalog`. Контрольная сумма
проверяется так же, как при обычной загрузке. Архив не нужно коммитить.

## Обновление и резервные копии

Версию upstream фиксирует `images/web/UPSTREAM_LOGSEQ_DB_REF`. При её обновлении
CI сначала выполняет `git apply --check` минимального патча, затем собирает
web-клиент. Конфликт останавливает сборку; автоматического применения с fuzz и
редактирования скомпилированного JavaScript нет. После сборки проверьте реальный
вход, создание графа, повторное открытие, sync, вложения и приглашение участника.

Перед файловой резервной копией остановите StatefulSet тенанта и дождитесь
удаления Pod. Сохраняйте весь PVC, включая sync SQLite/WAL, файлы и RSA-ключ
шлюза; отдельно сохраняйте Secret или резервную копию Vault. Восстановление
проверяйте в отдельном namespace с отдельным hostname. Изменение session-secret
делает старые сеансы нечитаемыми и требует повторного входа.

Logseq хранит локальные копии графов в браузере. Разные тенанты используют разные
origins. Bootstrap блокирует запуск приложения, если в профиле остались данные
другого UUID; выход очищает локальное хранилище после явного подтверждения.
Несинхронизированные изменения перед выходом нужно экспортировать.

Этот вариант авторизации предназначен для web-клиента. Стандартные desktop/mobile
клиенты с Cognito-входом и API-клиенты без browser cookie требуют отдельной
OIDC-интеграции. Семантический API, PAT/MCP и сервер публикации здесь не открыты.
Существующие образы репозитория сохраняют свой отдельный режим работы.

Переход с Outline выполняйте поэтапно: развернуть Logseq рядом, проверить доступ
и сохранность данных, экспортировать документы Outline, перенести выбранные
данные и проверить вложения. Автоматического преобразования документов и прав
Outline в графы Logseq в этой реализации нет. Удаление Outline и его томов —
отдельный шаг после проверки переноса.
