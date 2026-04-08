package replication

import (
	"errors"

	"gorm.io/gorm"
)

var ErrReplicationQuorum = errors.New("replication: insufficient follower acknowledgements")

func ReplicateIfLeader(opType OperationType, table string, payload interface{}) error {
	rs := GetReplicationService()
	if rs == nil {
		return nil
	}
	return rs.ReplicateWithQuorum(opType, table, payload)
}

// ReplicateIfLeaderTx is safe to call while holding a write transaction.
// It will write the replication_log entry using the same transaction connection,
// avoiding SQLITE_BUSY caused by cross-connection write contention.
func ReplicateIfLeaderTx(tx *gorm.DB, opType OperationType, table string, payload interface{}) error {
	rs := GetReplicationService()
	if rs == nil {
		return nil
	}
	return rs.ReplicateWithQuorumTx(tx, opType, table, payload)
}
