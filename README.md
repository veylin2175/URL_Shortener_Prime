# URL Shortener Prime

**URL Shortener Prime** — это современный сервис для сокращения ссылок с аналитикой переходов и мониторингом. Проект построен на Go и использует PostgreSQL, Redis, Prometheus, Grafana, Promtail и Loki для мониторинга. Также в сервисе используется pprof для профилирования приложения на предмет CPU и памяти. Настроен автоматический пайплайн через GitLab CI, а также реализован свой кластер Kubernetes (minikube).

---

## Основные возможности

- Сокращение длинных URL.
- Статистика переходов: user-agent, дата и время.
- Миграции базы данных.
- Поддержка Redis для кэширования.
- Полный стек мониторинга:
  - **Prometheus** для метрик.
  - **Grafana** для визуализации.
  - **Loki** и **Promtail** для логов.
- pprof для сбора профилей CPU и памяти.
- Автоматический pipeline через GitLab CI.
- Оркестрация контейнеров через Kubernetes (minikube).
- Возможность масштабирования через Deployment replicas.

---

##  Структура проекта

```
URL_Shortener_Prime/
├─ .minikube/
├─ cmd/
│  └─ url-shortener-prime/
│     └─ main.go
├─ config/
│  └─ local.yml
├─ internal/
│  ├─ config/
│  ├─ http-server/
│     ├─ handlers/
│     └─ middleware/
│  ├─ lib/
│     ├─ logger/
│     └─ response/
│  ├─ metrics/
│  ├─ random/
│  └─ storage/
│     ├─ postgres/
│     └─ redisClient/
├─ k8s/
│  ├─ app/
│  ├─ db/
│  ├─ migrations/
│  ├─ redis/
│  └─ monitoring/
│     ├─ grafana/
│     ├─ loki/
│     ├─ prometheus/
│     └─ promtail/
├─ migrations/
│  ├─ 000001_init.up.sql
│  ├─ 000001_init.down.sql
│  ├─ 000002_add_indexes.up.sql
│  └─ 000002_add_indexes.down.sql
├─ monitoring/
│  └─ grafana-provisioning/
│     ├─ dashboards/
│     └─ datasources/
│  ├─ loki-config.yml
│  ├─ prometheus.yml
│  └─ promtail-config.yml
├─ static/
│  ├─ index.html
│  └─ script.js
├─ .gitignore
├─ .gitlab-ci.yml
├─ docker-compose.yml
├─ Dockerfile
├─ README.md
└─ go.mod
````

---

## Быстрый запуск через Docker

1. Постройте Docker-образы:

```bash
docker compose up -d --build
````

2. Перейдите в браузере по адресу:

```
http://localhost:8080
```

---

## Миграции базы данных (Docker)

Миграции лежат в папке `migrations/`.

Для выполнения миграций через Docker:

```bash
docker compose up migrate
```

---

## pprof

1. pprof доступен на порту 6060. Чтобы посмотреть информацию, перейдите по адресу:

```bash
http://localhost:6060/debug/pprof
```

2. Чтобы собрать CPU-профиль, введите команду:

```bash
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30
```

3. Чтобы собрать профиль по памяти, введите команду:

```bash
go tool pprof http://localhost:6060/debug/pprof/heap
```

---

## GitLab CI

В проекте настроен автоматический пайплайн через GitLab CI. Конфигурация представлена в файле `.gitlcab-ci.yml`

---

## Kubernetes

### 1. Применение конфигурации

1. Убедитесь, что Minikube или ваш кластер Kubernetes запущен:

```bash
minikube start --driver=docker
```

2. Постройте Docker-образ внутри Minikube:

```bash
minikube -p minikube docker-env | Invoke-Expression
docker build -t url-shortener-prime:latest .
```

3. Примените все манифесты Kubernetes:

```bash
kubectl apply -R -f k8s/
```

---

### 2. Проверка подов

```bash
kubectl get pods
```

Пример вывода:

```
NAME                                   READY   STATUS      RESTARTS   AGE
postgres-67f7999d5b-qggrp              1/1     Running     0          10m
redis-7699f47487-8n4sl                 1/1     Running     0          10m
url-shortener-prime-85d64b59c-gm8gd    1/1     Running     0          1m
url-shortener-migrate-d4rv8            0/1     Completed   0          2m
...
```

---

### 3. Доступ к сервису

#### Через NodePort:

```bash
kubectl get svc url-shortener-prime
```

Пример:

```
NAME                  TYPE       CLUSTER-IP      EXTERNAL-IP   PORT(S)                         AGE
url-shortener-prime   NodePort   10.99.206.132   <none>        8080:32563/TCP,6060:30540/TCP   5m
```

В браузере:

```
http://<minikube-ip>:<NodePort>
```

или через проброс портов:

```bash
kubectl port-forward svc/url-shortener-prime 8080:8080
```

В браузере:

```
http://localhost:8080
```

> Статические файлы (JS/CSS/HTML) будут монтироваться через `volumeMounts`.

---

### 4. Масштабирование

Чтобы увеличить количество реплик:

```bash
kubectl scale deployment url-shortener-prime --replicas=5
```

Проверка:

```bash
kubectl get pods
```

---

### 5. Логи приложения

```bash
kubectl logs <pod-name>
kubectl logs -f <pod-name>
```

---

### 6. Мониторинг

* **Prometheus**: собирает метрики Go-приложения.
* **Grafana**: строит графики на основе Prometheus.
* **Loki + Promtail**: собирает логи всех подов.

---

## Конфигурация

Пример `config/local.yml`:

```yaml
env: "local"

database:
  host: "postgres"
  port: 5432
  user: "url-shortener-prime-user"
  password: "your_password"
  dbname: "shortener_prime_db"
  sslmode: "disable"

redis:
  addr: "redis:6379"
  password: ""
  db: 0
  dial_timeout: 5s
  read_timeout: 3s
  write_timeout: 3s
  pool_size: 10
  pool_timeout: 30s
  ttl: 24h

http_server:
  address: "0.0.0.0:8080"
  timeout: 4s
  idle_timeout: 60s
```

---

## Советы

1. Всегда пересобирайте Docker-образ при изменениях кода:

```bash
docker build -t url-shortener-prime:latest .
```

2. Для обновления подов в Kubernetes после новой версии образа:

```bash
kubectl rollout restart deployment url-shortener-prime
```

3. Для быстрого теста на локальной машине через Minikube:

```bash
minikube ip
kubectl port-forward svc/url-shortener-prime 8080:8080
```

4. Для миграций удобно использовать ConfigMap вместо HostPath для совместимости с Windows.