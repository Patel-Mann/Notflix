package rpc

import "time"

type Message struct {
	Type      string    `msgpack:"type"`
	FromID    string    `msgpack:"from_id"`
	FromAddr  string    `msgpack:"from_addr"`
	Priority  int64     `msgpack:"priority"`
	Term      int64     `msgpack:"term"`
	Timestamp time.Time `msgpack:"timestamp"`
}

type ClusterInfo struct {
	NodeID      string `msgpack:"node_id"`
	Address     string `msgpack:"address"`
	Priority    int64  `msgpack:"priority"`
	IsLeader    bool   `msgpack:"is_leader"`
	LeaderID    string `msgpack:"leader_id"`
	LeaderAddr  string `msgpack:"leader_addr"`
	CurrentTerm int64  `msgpack:"current_term"`
}

type ReplArgs struct {
	LogID      int64  `msgpack:"log_id"`
	LeaderTerm int64  `msgpack:"leader_term"`
	Operation  string `msgpack:"operation"`
	Table      string `msgpack:"table"`
	Data       string `msgpack:"data"`
}

type LogEntry struct {
	ID        int64  `msgpack:"id"`
	OpType    string `msgpack:"op_type"`
	TableName string `msgpack:"table_name"`
	Payload   string `msgpack:"payload"`
}

type CatchupArgs struct {
	AfterID int64 `msgpack:"after_id"`
	Limit   int   `msgpack:"limit"`
}

type Status struct {
	NodeID        string   `msgpack:"node_id"`
	Address       string   `msgpack:"address"`
	OutboxSize    int      `msgpack:"outbox_size"`
	LastAppliedID int64    `msgpack:"last_applied_log_id"`
	Followers     []string `msgpack:"followers"`
}

type ReplReply struct {
	Ack           bool  `msgpack:"ack"`
	LastAppliedID int64 `msgpack:"last_applied_id"`
}

type Empty struct{}
