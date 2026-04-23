package rpc

import (
	"net"
	"net/rpc"
	"os"
	"strconv"
	"strings"

	"github.com/patel-mann/notflix/backend/common"
)

var logger *common.Logger

func init() {
	nodeID := os.Getenv("NODE_ID")
	if nodeID == "" {
		nodeID = "rpc"
	}
	logger = common.NewLogger(nodeID)
}

type Election struct{}

func (e *Election) HandleMessage(args *Message, reply *Empty) error {
	if es := electionGetService(); es != nil {
		es.HandleRPCMessage(args)
	}
	*reply = Empty{}
	return nil
}

func (e *Election) GetClusterInfo(args struct{}, reply *ClusterInfo) error {
	if es := electionGetService(); es != nil {
		info := es.GetRPCClusterInfo()
		*reply = info
	} else {
		*reply = ClusterInfo{}
	}
	return nil
}

type Replication struct{}

func (r *Replication) HandleReplication(args *ReplArgs, reply *ReplReply) error {
	if rs := replGetService(); rs != nil {
		lastID := rs.HandleRPCReplication(args)
		*reply = ReplReply{Ack: true, LastAppliedID: lastID}
	} else {
		*reply = ReplReply{Ack: false}
	}
	return nil
}

func (r *Replication) GetCatchupEntries(args *CatchupArgs, reply *[]LogEntry) error {
	if rs := replGetService(); rs != nil {
		entries := rs.GetRPCCatchupEntries(args.AfterID, args.Limit)
		*reply = entries
	} else {
		*reply = []LogEntry{}
	}
	return nil
}

func (r *Replication) GetStatus(args struct{}, reply *Status) error {
	if rs := replGetService(); rs != nil {
		*reply = rs.GetRPCStatus()
	} else {
		*reply = Status{}
	}
	return nil
}

type ElectionServiceRPC interface {
	HandleRPCMessage(msg *Message)
	GetRPCClusterInfo() ClusterInfo
}

type ReplicationServiceRPC interface {
	HandleRPCReplication(args *ReplArgs) int64
	GetRPCCatchupEntries(afterID int64, limit int) []LogEntry
	GetRPCStatus() Status
}

var (
	_ ElectionServiceRPC    = (ElectionServiceRPC)(nil)
	_ ReplicationServiceRPC = (ReplicationServiceRPC)(nil)

	electionSvc ElectionServiceRPC
	replSvc     ReplicationServiceRPC
)

func RegisterElectionService(svc ElectionServiceRPC) {
	electionSvc = svc
}

func RegisterReplicationService(svc ReplicationServiceRPC) {
	replSvc = svc
}

func electionGetService() ElectionServiceRPC {
	return electionSvc
}

func replGetService() ReplicationServiceRPC {
	return replSvc
}

func StartRPCServer() error {
	rpc.Register(new(Election))
	rpc.Register(new(Replication))

	rpcPort := os.Getenv("RPC_PORT")
	if rpcPort == "" {
		httpPort := os.Getenv("PORT")
		if httpPort == "" {
			httpPort = ":8080"
		}
		if !strings.HasPrefix(httpPort, ":") {
			httpPort = ":" + httpPort
		}
		rpcPort = httpPort
	}

	lis, err := net.Listen("tcp", rpcPort)
	if err != nil {
		return err
	}

	logger.Rpcf("RPC server listening on %s", lis.Addr())
	go func() {
		for {
			conn, err := lis.Accept()
			if err != nil {
				logger.Rpcf("RPC accept error: %v", err)
				continue
			}
			go rpc.ServeConn(conn)
		}
	}()
	return nil
}

func DialRPC(addr string) (*rpc.Client, error) {
	return rpc.Dial("tcp", addr)
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func ParseLimit(s string, def int) int {
	if s == "" {
		return def
	}
	if v, err := strconv.Atoi(s); err == nil && v > 0 {
		if v > 2000 {
			return 2000
		}
		return v
	}
	return def
}
