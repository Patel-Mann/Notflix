# Notflix

A streaming platform built with React, Go, and MariaDB.

## Setup

### 1. Database

```bash
cd database
docker-compose up -d
```
> PS: run `docker-compose down -v` to remove all data and mariaDB instances


This starts a MariaDB cluster with 1 master and 2 replicas for replication.

### 2. Backend

```bash
cd backend
go mod download
go run main.go
```

The backend runs on **http://localhost:8080**.

### 3. Frontend

```bash
cd frontend
npm install
npm run dev
```

The frontend runs on **http://localhost:5173**.

## Database Credentials

| Field     | Value        |
| --------- | ------------ |
| Host      | localhost    |
| Port      | 3306         |
| User      | notflix_user |
| Password  | notflix1234  |
| Database  | notflix      |

## Troubleshooting

> If you cant play any video make sure you define the MEDIAS_PATH explicitly with an absolute path
