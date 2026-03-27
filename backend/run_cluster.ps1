echo "Cleaning up old backend processes..."
Get-NetTCPConnection -LocalPort 8080, 8081, 8082 -ErrorAction SilentlyContinue | ForEach-Object {
    Stop-Process -Id $_.OwningProcess -Force -ErrorAction SilentlyContinue
}

echo "Building the backend..."
go build -o notflix-backend.exe main.go

$env:CLUSTER_NODES = "127.0.0.1:8080,127.0.0.1:8081,127.0.0.1:8082"
$env:ELECTION_ENABLED = "true"

echo "Starting Node 1 on :8080..."
$env:NODE_ID = "node-1"
$env:NODE_ADDR = "127.0.0.1:8080"
$env:DB_PATH = "./node1.db"
Start-Process ./notflix-backend.exe -WindowStyle Normal

echo "Starting Node 2 on :8081..."
$env:NODE_ID = "node-2"
$env:NODE_ADDR = "127.0.0.1:8081"
$env:DB_PATH = "./node2.db"
Start-Process ./notflix-backend.exe -WindowStyle Normal

echo "Starting Node 3 on :8082..."
$env:NODE_ID = "node-3"
$env:NODE_ADDR = "127.0.0.1:8082"
$env:DB_PATH = "./node3.db"
Start-Process ./notflix-backend.exe -WindowStyle Normal

echo "Cluster is running in separate windows!"