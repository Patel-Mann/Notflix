# Notflix Backend

## Run Commands

### Single Node (Development)
```bash
cd backend
go run .
```

### 4-Node Cluster

#### Option A: Cluster Script
```bash
cd backend
./start-cluster.sh
./stop-cluster.sh
```

#### Option B: Automated Fault Tolerance Demo
```bash
cd backend
./scripts/demo-4-node-fault-tolerance.sh
```

#### Option C: Manual (Each in separate terminal)
```bash
# Node 1
cd backend
ELECTION_ENABLED=true NODE_ID=node-1 NODE_ADDR=127.0.0.1:8080 PORT=:8080 \
  CLUSTER_NODES=127.0.0.1:8080,127.0.0.1:8081,127.0.0.1:8082,127.0.0.1:8083 \
  DB_PATH=./sqlite-data/node-8080.db go run .
```

```bash
# Node 2
cd backend
ELECTION_ENABLED=true NODE_ID=node-2 NODE_ADDR=127.0.0.1:8081 PORT=:8081 \
  CLUSTER_NODES=127.0.0.1:8080,127.0.0.1:8081,127.0.0.1:8082,127.0.0.1:8083 \
  DB_PATH=./sqlite-data/node-8081.db go run .
```

```bash
# Node 3
cd backend
ELECTION_ENABLED=true NODE_ID=node-3 NODE_ADDR=127.0.0.1:8082 PORT=:8082 \
  CLUSTER_NODES=127.0.0.1:8080,127.0.0.1:8081,127.0.0.1:8082,127.0.0.1:8083 \
  DB_PATH=./sqlite-data/node-8082.db go run .
```

```bash
# Node 4 (Leader)
cd backend
ELECTION_ENABLED=true NODE_ID=node-4 NODE_ADDR=127.0.0.1:8083 PORT=:8083 \
  CLUSTER_NODES=127.0.0.1:8080,127.0.0.1:8081,127.0.0.1:8082,127.0.0.1:8083 \
  DB_PATH=./sqlite-data/node-8083.db go run .
```

### Stop All Nodes
```bash
lsof -ti:8080 -ti:8081 -ti:8082 -ti:8083 | xargs kill -9
```

### Clean Up Databases
```bash
cd backend
rm -rf ./sqlite-data
```

## Replication APIs

### Cluster Info
```bash
curl http://localhost:8080/cluster/info
curl http://localhost:8081/cluster/info
curl http://localhost:8082/cluster/info
curl http://localhost:8083/cluster/info
```

### Replication Status
```bash
curl http://localhost:8080/replication/status
curl http://localhost:8081/replication/status
curl http://localhost:8082/replication/status
curl http://localhost:8083/replication/status
```

### Catchup
```bash
curl http://localhost:8080/replication/catchup
```

### Write to Leader
```bash
curl -X POST http://localhost:8080/api/genres \
  -H "Content-Type: application/json" \
  -d '{"name":"Test","slug":"test","description":"test genre"}'
```

### Read from Any Node
```bash
curl http://localhost:8080/api/genres
curl http://localhost:8081/api/genres
curl http://localhost:8082/api/genres
curl http://localhost:8083/api/genres
```
