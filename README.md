# Notflix: Install & Run Commands

This is a simple **Streaming** only platform, we don't have nor will ever support uploading capabilties for any type of users.

## Install
```
git clone https://codeberg.org/mannpatel/Notflix.git
```

## Frontend
```bash
cd frontend
npm install
npm run dev -- --host # Flag required to run remote
```
1. By default fronted will listen for the proxy on the same machine(i.e. `localhost`), so run both on the same machine.

## Proxy
```bash
cd proxy

go run main.go # use to run on localhost with default ports 

MODE=REMOTE \                                               # Required for remote mode
BACKEND_NODES="<List_of_all_Nodes_as_<IP_address:Port>>" \    # Required in remote mode
go run main.go
```
## Backend
```bash
cd backend

go get .

# local 4 node scripted start and stop
./start-cluster.sh
./stop-cluster.sh

# individual nodes start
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
1. Make sure that in `CLSUTER_NODEs` and `RPC_NODES` you reclare your nodes `<IP_address:RPC_Port>`.
2. `<` and `>` are placeholder symbols remove them on executing command.