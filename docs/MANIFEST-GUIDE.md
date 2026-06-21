# Shop API — гайд по написанию Kubernetes-манифестов

Этот документ описывает **требования к манифестам**, не готовые YAML. Ты пишешь их сам, опираясь на [API.md](API.md).

## Общая схема (сценарий 1)

```
Namespace: live-lab
  ├── Deployment: shop-api (replicas: 2)
  ├── Service: shop-api (ClusterIP :8080)
  ├── ConfigMap: frontend-nginx-config (опционально)
  ├── Deployment: frontend (nginx, опционально)
  └── Service: frontend (:80, опционально)
```

---

## Шаг 0 — Сборка и доставка образа

### Сборка

```shell
cd live-lab/shop-api
make docker-build TAG=shop-api:v1
make docker-save TAG=shop-api:v1
# → dist/shop-api_v1.tar
```

### Доставка на worker-ноды (kubeadm HA, без registry)

```shell
scp dist/shop-api_v1.tar user@worker1:/tmp/
scp dist/shop-api_v1.tar user@worker2:/tmp/
ssh user@worker1 docker load -i /tmp/shop-api_v1.tar
ssh user@worker2 docker load -i /tmp/shop-api_v1.tar
```

Проверка на ноде:

```shell
docker images | grep shop-api
# или для containerd:
crictl images | grep shop-api
```

### Альтернатива: ctr import (containerd на kubeadm)

```shell
docker save shop-api:v1 -o shop-api_v1.tar
scp shop-api_v1.tar worker1:/tmp/
ssh worker1 sudo ctr -n k8s.io images import /tmp/shop-api_v1.tar
```

### imagePullPolicy

Без registry используй:

```yaml
image: shop-api:v1
imagePullPolicy: IfNotPresent
```

---

## Шаг 1 — Namespace

| Поле | Значение |
|------|----------|
| `metadata.name` | `live-lab` |

```shell
kubectl create namespace live-lab
# или apply manifests/00-namespace.yaml из live-lab
```

---

## Шаг 2 — Deployment `shop-api`

### metadata

| Поле | Значение | Источник |
|------|----------|----------|
| `metadata.name` | `shop-api` | — |
| `metadata.namespace` | `live-lab` | — |
| `metadata.labels.app.kubernetes.io/name` | `shop-api` | recommended labels |
| `metadata.labels.app.kubernetes.io/version` | `v1` | = APP_VERSION |

### spec

| Поле | Значение | Источник |
|------|----------|----------|
| `spec.replicas` | `2` | практика HA / балансировка |
| `spec.selector.matchLabels.app` | `shop-api` | — |
| `spec.selector.matchLabels.version` | `v1` | blue/green |
| `spec.template.metadata.labels` | те же, что selector | **обязательно совпадение** |

### container

| Поле | Значение | Источник |
|------|----------|----------|
| `containers[0].name` | `shop-api` | — |
| `containers[0].image` | `shop-api:v1` | локальная сборка |
| `containers[0].imagePullPolicy` | `IfNotPresent` | без registry |
| `containers[0].ports[0].containerPort` | **8080** | [API.md](API.md) |
| `containers[0].ports[0].name` | `http` | — |

### env

| Env | Как задать в манифесте |
|-----|------------------------|
| `APP_VERSION` | `value: "v1"` |
| `PORT` | `value: "8080"` (опционально) |
| `HOSTNAME` | Downward API: `fieldRef.fieldPath: metadata.name` |
| `STARTUP_DELAY` | `value: "0"` (или `"30"` для эксперimentа readiness) |

Пример Downward API:

```yaml
env:
  - name: APP_VERSION
    value: "v1"
  - name: HOSTNAME
    valueFrom:
      fieldRef:
        fieldPath: metadata.name
```

### probes

| Probe | path | port | initialDelaySeconds |
|-------|------|------|---------------------|
| livenessProbe.httpGet | `/health` | 8080 | 5 |
| readinessProbe.httpGet | `/ready` | 8080 | 3 |

### resources

| | cpu | memory |
|---|-----|--------|
| requests | 50m | 64Mi |
| limits | 200m | 128Mi |

---

## Шаг 3 — Service `shop-api`

| Поле | Значение | Источник |
|------|----------|----------|
| `metadata.name` | `shop-api` | DNS: `shop-api.live-lab.svc` |
| `spec.type` | `ClusterIP` (default) | — |
| `spec.selector.app` | `shop-api` | = labels pod |
| `spec.selector.version` | `v1` | = labels pod |
| `spec.ports[0].port` | 8080 | Service port |
| `spec.ports[0].targetPort` | 8080 | = containerPort |
| `spec.ports[0].name` | `http` | — |

DNS внутри namespace:

```
http://shop-api:8080
http://shop-api.live-lab.svc.cluster.local:8080
```

---

## Шаг 4 — Blue/Green (опционально)

1. Второй Deployment `shop-api-v2`:
   - labels: `version: v2`
   - env: `APP_VERSION: "v2"`
   - image: `shop-api:v2` (тот же код, другой tag)
2. Service selector пока `version: v1`
3. Переключение: patch Service selector на `version: v2`
4. Проверка: `curl http://shop-api:8080/api/v1/info` → `"version":"v2"`

---

## Шаг 5 — Frontend nginx (опционально)

### ConfigMap `frontend-nginx-config`

Ключ `default.conf`:

```nginx
server {
    listen 80;
    location / {
        proxy_pass http://shop-api:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### Deployment `frontend`

| Поле | Значение |
|------|----------|
| image | `nginx:1.27-alpine` |
| containerPort | 80 |
| volumeMount | `/etc/nginx/conf.d` ← ConfigMap |
| labels | `app: frontend` |

### Service `frontend`

| Поле | Значение |
|------|----------|
| port / targetPort | 80 |
| selector | `app: frontend` |

---

## Таблица: API → манифест

| Концепция API | Поле Kubernetes |
|---------------|-----------------|
| Порт 8080 | `containerPort`, `Service.port`, `Service.targetPort`, probe `port` |
| `/health` | `livenessProbe.httpGet.path` |
| `/ready` | `readinessProbe.httpGet.path` |
| `APP_VERSION` | `env`, label `version`, label `app.kubernetes.io/version` |
| `HOSTNAME` | Downward API → env |
| Selector Service | = labels на Pod template |
| `X-App-Version` header | проверка через curl после deploy |

---

## Верификация после apply

```shell
kubectl get pods,svc,endpoints -n live-lab
kubectl describe deployment shop-api -n live-lab
kubectl logs -n live-lab -l app=shop-api --tail=20
```

Debug-pod:

```shell
kubectl run curl-test --rm -it --image=curlimages/curl -n live-lab -- sh
curl -sf http://shop-api:8080/health
curl -sf http://shop-api:8080/api/v1/products
curl -sf http://frontend:80/api/v1/products   # если frontend есть
```

Endpoints не пустой:

```shell
kubectl get endpoints shop-api -n live-lab
# должен показать IP:8080 для каждого ready pod
```

---

## Типичные ошибки

| Симптом | Причина | Решение |
|---------|---------|---------|
| `ImagePullBackOff` | образ не на ноде, `imagePullPolicy: Always` | `docker load` на worker, `IfNotPresent` |
| Pod Running, не Ready | readiness fail, STARTUP_DELAY | `kubectl describe pod`, проверь `/ready` |
| Endpoints пустой | selector ≠ labels pod | выровняй labels |
| curl timeout | targetPort ≠ containerPort | 8080 везде |
| 502 от nginx | backend Service без endpoints | см. выше |
| CrashLoopBackOff | неверный PORT | PORT=8080 или не задавать |

---

## Эталонное решение

Готовые YAML (не подглядывать при первом прохождении): [../../solutions/01-shop/](../../solutions/01-shop/)

---

## Будущее: свой Docker Registry

Когда поднимешь registry:

1. `docker tag shop-api:v1 registry.example.com/shop-api:v1`
2. `docker push ...`
3. В Deployment: `image: registry.example.com/shop-api:v1`, `imagePullPolicy: Always`
4. При необходимости — `imagePullSecrets`

Это не требуется для текущей практики.
