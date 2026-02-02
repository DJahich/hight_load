# Simple Metrics Service

Высоконагруженный сервис обработки потоковых метрик на Go с базовой статистической аналитикой и автоматическим масштабированием в Kubernetes.

## О проекте

Простой, но производительный сервис, который:

- принимает метрики (CPU, RPS) по HTTP в формате JSON
- сохраняет последние 50 значений в Redis
- считает **rolling average** (скользящее среднее) по окну 50 событий
- определяет аномалии с помощью **z-score** (порог > 2σ)
- экспортирует метрики в Prometheus
- автоматически масштабируется через Horizontal Pod Autoscaler (HPA)

Цель проекта — продемонстрировать навыки разработки на Go + Kubernetes + Prometheus + Redis + нагрузочное тестирование.

Проект выполнен в рамках учебного/демонстрационного задания (февраль 2026).

## Технологический стек

- **Язык**: Go 1.22+
- **Кэш / хранение последних метрик**: Redis
- **Мониторинг**: Prometheus + Grafana
- **Оркестрация**: Kubernetes (Minikube / Kind / Killercoda / Yandex Managed K8s)
- **Нагрузочное тестирование**: Locust
- **Контейнеризация**: Docker
- **Автомасштабирование**: HPA (по CPU 70%)
- **Ingress**: NGINX Ingress

## Возможности

- Приём метрик: `POST /metrics`
- Аналитика: `GET /analyze` → возвращает скользящее среднее и статус аномалии
- Метрики Prometheus: `/prometheus`
- Обработка ≥ 1000 RPS при адекватной инфраструктуре
- Детекция аномалий с низким уровнем ложных срабатываний
- Автоматическое масштабирование подов (2 → 5)

## Структура проекта
simple-metrics-service/
├── main.go                 # основной код сервиса
├── Dockerfile              # сборка образа
├── k8s/
│   ├── deployment.yaml
│   ├── service.yaml
│   ├── ingress.yaml
│   └── hpa.yaml
├── locust/
│   └── locustfile.py       # сценарий нагрузочного теста
├── README.md
└── go.mod / go.sum
text## Быстрый старт (локально с Minikube)

### 1. Запуск Minikube

```bash
minikube start --cpus=4 --memory=8192
minikube addons enable ingress
2. Установка Redis
Bashhelm repo add bitnami https://charts.bitnami.com/bitnami
helm repo update
helm install redis bitnami/redis --set auth.enabled=false
3. Сборка и загрузка образа
Bashdocker build -t go-metrics-service:1.0 .
minikube image load go-metrics-service:1.0
4. Развёртывание
Bashkubectl apply -f k8s/
5. Проверка
Bashminikube service go-service --url
# или
minikube tunnel   # для работы Ingress
6. Отправка тестовой метрики
Bashcurl -X POST http://$(minikube ip)/metrics \
  -H "Content-Type: application/json" \
  -d '{"timestamp": '$(date +%s)', "cpu": 42.5, "rps": 780}'
7. Просмотр аналитики
Bashcurl http://$(minikube ip)/analyze
Нагрузочное тестирование
Bash# Установите locust, если ещё не установлен
pip install locust

# Запуск Locust
locust -f locust/locustfile.py --host=http://$(minikube ip)
Рекомендуемые настройки для теста:

Кол-во пользователей: 800–1500
Скорость появления: 50–100 в секунду
Длительность: 5–10 минут

Ожидаемые результаты на средней машине:

RPS: 1000–1400
P95 latency: < 50 мс
Кол-во реплик: до 4–5

Мониторинг

Установите Prometheus + Grafana через helm:

Bashhelm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm install prometheus prometheus-community/kube-prometheus-stack

Добавьте scrape-конфиг для сервиса (endpoint /prometheus).
Импортируйте дашборды Grafana (или создайте свои):
RPS и latency
Количество аномалий
Кол-во реплик HPA


Полезные команды
Bash# Посмотреть поды
kubectl get pods -l app=go-service

# Логи
kubectl logs -f deployment/go-service

# Состояние HPA
kubectl get hpa go-service-hpa -w

# Redis содержимое
kubectl exec -it redis-master-0 -- redis-cli LRANGE metrics 0 -1
