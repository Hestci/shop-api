# Публикация shop-api на GitHub

Локальный git уже инициализирован, первый commit создан.

## 1. Авторизация GitHub (один раз)

```powershell
gh auth login
```

Выбери:
- GitHub.com
- HTTPS
- Login with a web browser

## 2. Создать публичный репозиторий и запушить

Из этой папки (`shop-api`):

```powershell
gh repo create shop-api --public --source=. --remote=origin --push --description "Go REST API for Kubernetes live-lab practice"
```

Если имя `shop-api` занято — укажи своё:

```powershell
gh repo create k8s-shop-api --public --source=. --remote=origin --push
```

## 3. Клонирование на VDS

```bash
git clone https://github.com/YOUR_USERNAME/shop-api.git
cd shop-api
make docker-build TAG=shop-api:v1
```

## Альтернатива без gh

1. Создай пустой public repo на https://github.com/new
2. `git remote add origin https://github.com/YOUR_USERNAME/shop-api.git`
3. `git push -u origin main`
