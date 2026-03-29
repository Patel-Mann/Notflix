package replication

import "errors"

var ErrReplicationQuorum = errors.New("replication: insufficient follower acknowledgements")

func ReplicateIfLeader(opType OperationType, table string, payload interface{}) error {
	rs := GetReplicationService()
	if rs == nil {
		return nil
	}
	return rs.ReplicateWithQuorum(opType, table, payload)
}
