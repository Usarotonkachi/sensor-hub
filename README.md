# sensor-hub
!!!in russian language is below!!!


A Go project for handling IoT metrics.  
Supports three types of connections: HTTP REST, WebSocket, TCP, and stores data in PostgreSQL.

---

## Overview

Sensor Hub allows you to:

- Receive metrics from IoT devices via TCP
- Record data through HTTP REST API
- Broadcast new metrics in real-time via WebSocket
- Store data in PostgreSQL

Architecture:

IoT Device / TCP Client ---> TCP Server ---> PostgreSQL ---> WebSocket Server ---> Web Clients
HTTP Client ---> HTTP REST API ---------/

---

## Installation & Running

### 1. Clone the repository

```bash
git clone https://github.com/YourUsername/sensor-hub.git
cd sensor-hub
```
## 2. Install Go dependencies and configure .env in project root

```bash
go mod tidy
```
```bash
DB_USER=bamba
DB_PASSWORD=47ronins
DB_NAME=sensorhub
DB_HOST=localhost
DB_PORT=5432
```

## 3. Start PostgreSQL via Docker

```bash
docker-compose up -d
```

## 4. Run Go server (HTTP + WS + TCP)

```bash
go run cmd/server/main.go
```

The server will run on ports:

HTTP REST: 8080
WebSocket: 8081/ws
TCP: 8082

## USAGE

## HTTP REST API
```bash
# POST /metrics
curl -X POST -H "Content-Type: application/json" \
-d '{"device":"sensor1","temp":22.5}' \
http://localhost:8080/metrics
```

```bash
# GET /metrics
curl http://localhost:8080/metrics
```
## WebSocket

```bash
wscat -c ws://localhost:8081/ws
```

## TCP (имитация IoT устройств)

TCP (IoT Device Simulation)


```bash
nc localhost 8082
```

Send data in the format:

device_name,temperature


Example:

sensor1,23.7


All new data will be automatically saved to PostgreSQL and broadcasted to WebSocket clients.

## Просмотр данных в PostgreSQL

Connect to the database inside Docker:

```bash
docker exec -it sensor-hub-postgres-1 psql -U bamba -d sensorhub
```

View tables:

```bash
\dt
```

View data:

```bash
SELECT * FROM metrics ORDER BY id DESC;
```

#####################
in Russian:

Проект на Go для работы с IoT-метриками.  
Поддерживает три типа соединений: HTTP REST, WebSocket, TCP и хранит данные в PostgreSQL.

---

##

Sensor Hub позволяет:

- Получать метрики от IoT-устройств по TCP
- Записывать данные через HTTP REST API
- Рассылать новые метрики в реальном времени через WebSocket
- Хранить данные в PostgreSQL


Архитектура:

IoT Device / TCP Client ---> TCP Server ---> PostgreSQL ---> WebSocket Server ---> Web Clients
HTTP Client ---> HTTP REST API ---------/

---

##  УСТАНОВКА И ЗАПУСК

### 1. Клонирование репозитория

```bash
git clone https://github.com/YourUsername/sensor-hub.git
cd sensor-hub
```
## 2. Установка зависимости Go и настройка .env в корне проекта

```bash
go mod tidy
```
```bash
DB_USER=bamba
DB_PASSWORD=47ronins
DB_NAME=sensorhub
DB_HOST=localhost
DB_PORT=5432
```

## 3. Запуск PostgreSQL через Docker

```bash
docker-compose up -d
```

## 4. Запуск Go сервера (HTTP + WS + TCP)

```bash
go run cmd/server/main.go
```

Сервер запускается на портах:

HTTP REST: 8080
WebSocket: 8081/ws
TCP: 8082

## ИСПОЛЬЗОВАНИЕ

## HTTP REST API
```bash
# POST /metrics
curl -X POST -H "Content-Type: application/json" \
-d '{"device":"sensor1","temp":22.5}' \
http://localhost:8080/metrics
```

```bash
# GET /metrics
curl http://localhost:8080/metrics
```
## WebSocket

```bash
wscat -c ws://localhost:8081/ws
```

## TCP (имитация IoT устройств)

Подключение TCP-клиента:


```bash
nc localhost 8082
```

Отправляем данные в формате:

device_name,temperature


Пример:

sensor1,23.7


Все новые данные будут автоматически сохраняться в PostgreSQL и отправляться на WebSocket клиентов.

## Просмотр данных в PostgreSQL

Подключение к базе внутри Docker:

```bash
docker exec -it sensor-hub-postgres-1 psql -U bamba -d sensorhub
```

Просмотр таблиц:

```bash
\dt
```

Просмотр данных:

```bash
SELECT * FROM metrics ORDER BY id DESC;
```