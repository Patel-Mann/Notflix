# Notflix Backend

## Run Commands

### Frontend
```bash
cd frontend
npm run dev -- --host
```
### Proxy
```bash
cd proxy
go run main.go
```

### Backend 
```bash
cd backend
go run main.go
```

### Backend Cluster

#### Option A: Cluster Script
```bash
cd backend

# Scripts
./start-cluster.sh
./stop-cluster.sh

# Manual

NODE_ID=node-1
NODE_ADDR=100.104.234.27:8080 PORT=:8080 
RPC_PORT=:18080 DB_PATH="./notflix.db" 
CLUSTER_NODES="100.104.234.27:8080,100.125.5.93:8081,100.111.211.33:8082" 
RPC_NODES="100.104.234.27:18080,100.125.5.93:18081,100.111.211.33:18082" 
ELECTION_ENABLED=true go run .

```

## Replication APIs
```bash
curl http://localhost:8081/cluster/info
curl http://localhost:8080/replication/status
```
