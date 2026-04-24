# Notflix: Install & Run Commands

## Install
```
git clone https://codeberg.org/mannpatel/Notflix.git
```

## Frontend
```bash
cd frontend
npm install
npm run dev -- --host
```
## Proxy
```bash
cd proxy

MODE=REMOTE \                                               # Required for remote mode
BACKEND_NODES="<List_of_all_Nodes_as_<IP_address:Port>>" \    # Required in REMOTE mode
go run main.go
```
## Backend
```bash
cd backend

# Scripts
./start-cluster.sh
./stop-cluster.sh

# Seperate nodes
ELECTION_ENABLED=true \
CLUSTER_NODES="<List_of_all_Nodes_as_<IP_address:RPC_Port>>" \
RPC_NODES="<List_of_all_Nodes_as_<IP_address:Port>>" \
NODE_ID=node-<ID> \
NODE_ADDR=<Node-IP-Address:Port> \
PORT=:<Port> \
RPC_PORT=:<RPC_port> \
DB_PATH="./notflix.db" \
go run .
```