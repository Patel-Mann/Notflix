package replication

import (
	"log"

	"github.com/patel-mann/notflix/backend/db"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func getLastAppliedLogID() int64 {
	var cs db.ClusterState
	if err := db.DB.Where("id = ?", 1).First(&cs).Error; err != nil {
		return 0
	}
	return cs.LastAppliedLogID
}

func setLastAppliedLogID(id int64) error {
	return db.DB.Model(&db.ClusterState{}).Where("id = ?", 1).Update("last_applied_log_id", id).Error
}

func setLastAppliedLogIDWith(dbx *gorm.DB, id int64) error {
	if dbx == nil {
		return setLastAppliedLogID(id)
	}
	return dbx.Model(&db.ClusterState{}).Where("id = ?", 1).Update("last_applied_log_id", id).Error
}

func fetchLogEntriesAfter(afterID int64, limit int) ([]db.ReplicationLogEntry, error) {
	var rows []db.ReplicationLogEntry
	q := db.DB.Where("id > ?", afterID).Order("id ASC")
	if limit > 0 {
		q = q.Limit(limit)
	}
	err := q.Find(&rows).Error
	return rows, err
}

func mirrorReplicationLog(id int64, opType string, table string, payload string) {
	entry := db.ReplicationLogEntry{
		ID:          id,
		OpType:      opType,
		EntityTable: table,
		Payload:     payload,
	}
	if err := db.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&entry).Error; err != nil {
		log.Printf("mirror replication_log id=%d: %v", id, err)
	}
}

func deleteReplicationLogEntry(id int64) error {
	return db.DB.Delete(&db.ReplicationLogEntry{}, id).Error
}
