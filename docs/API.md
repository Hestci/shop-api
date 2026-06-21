# Shop API — документация REST API

Stateless HTTP-сервис каталога товаров для практики Kubernetes. Данные хранятся **в памяти** pod — при рестарте сбрасываются к начальному набору из 5 товаров.

## Базовые параметры

| Параметр | Значение |
|----------|----------|
| Протокол | HTTP |
| Порт контейнера | **8080** |
| Content-Type ответов | `application/json` |
| Header версии | `X-App-Version` — значение из env `APP_VERSION` |

## Переменные окружения

| Переменная | Обязательна | По умолчанию | Описание |
|------------|-------------|--------------|----------|
| `PORT` | нет | `8080` | Порт HTTP-сервера |
| `APP_VERSION` | **да** | `v1` | Версия приложения (blue/green, header, JSON) |
| `HOSTNAME` | нет | `local` | Имя pod — рекомендуется Downward API `metadata.name` |
| `STARTUP_DELAY` | нет | `0` | Секунды, в течение которых `/ready` → 503 |

## Endpoints

### GET /health

**Назначение:** liveness probe — процесс жив.

**Ответ 200:**

```json
{"status":"ok"}
```

**Пример:**

```shell
curl -s http://localhost:8080/health
```

---

### GET /ready

**Назначение:** readiness probe — сервис готов принимать трафик.

**Ответ 200** (готов):

```json
{"status":"ready"}
```

**Ответ 503** (ещё не готов, например `STARTUP_DELAY=30`):

```json
{"status":"not_ready","reason":"startup delay in progress"}
```

**Пример:**

```shell
curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/ready
```

---

### GET /api/v1/info

**Назначение:** идентификация экземпляра — для проверки балансировки Service и blue/green.

**Ответ 200:**

```json
{
  "version": "v1",
  "hostname": "shop-api-7d4f9b8-xk2lm",
  "pod": "shop-api-7d4f9b8-xk2lm",
  "timestamp": "2026-06-22T12:00:00Z"
}
```

**Пример из кластера:**

```shell
curl -s http://shop-api:8080/api/v1/info | jq
```

Повтори несколько раз — при нескольких replicas `hostname`/`pod` будут различаться.

---

### GET /api/v1/products

**Назначение:** список всех товаров (smoke-тест, CronJob health-report).

**Ответ 200:**

```json
{
  "version": "v1",
  "count": 5,
  "products": [
    {
      "id": "1",
      "name": "Kubernetes Mug",
      "description": "Ceramic mug for cluster admins",
      "price": 19.99,
      "currency": "USD"
    }
  ]
}
```

**Пример:**

```shell
curl -s http://shop-api:8080/api/v1/products
```

---

### GET /api/v1/products/{id}

**Назначение:** один товар по ID.

**Ответ 200:**

```json
{
  "id": "1",
  "name": "Kubernetes Mug",
  "description": "Ceramic mug for cluster admins",
  "price": 19.99,
  "currency": "USD"
}
```

**Ответ 404:**

```json
{"error":"product not found"}
```

**Пример:**

```shell
curl -s http://shop-api:8080/api/v1/products/1
curl -s http://shop-api:8080/api/v1/products/999
```

---

### POST /api/v1/products

**Назначение:** создать товар (опционально, для Job/batch-сценариев).

**Тело запроса:**

```json
{
  "id": "100",
  "name": "Custom Sticker",
  "description": "Added via API",
  "price": 2.99,
  "currency": "USD"
}
```

**Ответ 201:** созданный объект.

**Ответ 409:** товар с таким `id` уже есть.

**Ответ 400:** невалидный JSON или пустой `id`.

**Пример:**

```shell
curl -s -X POST http://shop-api:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{"id":"100","name":"Test","description":"demo","price":1.0}'
```

## Локальный запуск (до Kubernetes)

```shell
cd live-lab/shop-api
make build
PORT=8080 APP_VERSION=v1 HOSTNAME=dev make run
```

Или через Docker:

```shell
make docker-build TAG=shop-api:v1
docker run --rm -p 8080:8080 -e APP_VERSION=v1 shop-api:v1
curl http://localhost:8080/api/v1/products
```

## Проверка из кластера (debug-pod)

```shell
kubectl run curl-test --rm -it --image=curlimages/curl -n live-lab -- sh
```

```shell
curl -sf http://shop-api:8080/health
curl -sf http://shop-api:8080/api/v1/info
curl -sf http://shop-api:8080/api/v1/products
```

## Чеклист перед написанием манифестов

- [ ] Образ `shop-api:v1` собран и загружен на **обе worker-ноды**
- [ ] Локально или в docker: `/health` → 200, `/api/v1/products` → JSON с 5 товарами
- [ ] Знаешь значения: `containerPort=8080`, probe paths, env `APP_VERSION`

## Связанные документы

- [MANIFEST-GUIDE.md](MANIFEST-GUIDE.md) — как поля API превращаются в Deployment / Service
- [openapi.yaml](openapi.yaml) — OpenAPI 3.0
- [Сценарий 1: Магазин](../../01-shop-two-tier.md) — практика
