# Shop API

Stateless REST API каталога товаров для практики Kubernetes (Live Lab).

## Документация

- [docs/API.md](docs/API.md) — REST API
- [docs/MANIFEST-GUIDE.md](docs/MANIFEST-GUIDE.md) — как написать K8s манифесты
- [docs/openapi.yaml](docs/openapi.yaml) — OpenAPI 3.0

## Сборка

```shell
make build          # локальный бинарник
make test           # unit-тесты
make docker-build TAG=shop-api:v1
make docker-save TAG=shop-api:v1
```

## Локальный запуск

```shell
make run
# или
docker run --rm -p 8080:8080 -e APP_VERSION=v1 shop-api:v1
curl http://localhost:8080/api/v1/products
```

## Endpoints

| Path | Probe |
|------|-------|
| `GET /health` | liveness |
| `GET /ready` | readiness |
| `GET /api/v1/info` | blue/green check |
| `GET /api/v1/products` | smoke test |

Порт: **8080**
