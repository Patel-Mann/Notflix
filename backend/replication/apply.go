package replication

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/patel-mann/notflix/backend/db"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func ApplyLogEntry(opType OperationType, table string, payload string) error {
	switch opType {
	case OpInsert:
		return applyInsert(table, payload)
	case OpUpdate:
		return applyUpdate(table, payload)
	case OpDelete:
		return applyDelete(table, payload)
	default:
		return fmt.Errorf("unknown op type %s", opType)
	}
}

func applyInsert(table string, payload string) error {
	switch table {
	case "users":
		var u struct {
			ID           uint       `json:"id"`
			Email        string     `json:"email"`
			PasswordHash string     `json:"password_hash"`
			FullName     string     `json:"full_name"`
			IsAdmin      bool       `json:"is_admin"`
			IsActive     bool       `json:"is_active"`
			CreatedAt    time.Time  `json:"created_at"`
			LastLogin    *time.Time `json:"last_login"`
		}
		if err := json.Unmarshal([]byte(payload), &u); err != nil {
			return err
		}
		row := db.User{
			ID:           u.ID,
			Email:        u.Email,
			PasswordHash: u.PasswordHash,
			FullName:     u.FullName,
			IsAdmin:      u.IsAdmin,
			IsActive:     u.IsActive,
			CreatedAt:    u.CreatedAt,
			LastLogin:    u.LastLogin,
		}
		return db.DB.Session(&gorm.Session{FullSaveAssociations: false}).Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoNothing: true,
		}).Create(&row).Error
	case "profiles":
		var p db.Profile
		if err := json.Unmarshal([]byte(payload), &p); err != nil {
			return err
		}
		return db.DB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoNothing: true,
		}).Create(&p).Error
	case "content":
		var c db.Content
		if err := json.Unmarshal([]byte(payload), &c); err != nil {
			return err
		}
		return db.DB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoNothing: true,
		}).Create(&c).Error
	case "genres":
		var g db.Genre
		if err := json.Unmarshal([]byte(payload), &g); err != nil {
			return err
		}
		return db.DB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoNothing: true,
		}).Create(&g).Error
	case "content_genres":
		var cg db.ContentGenre
		if err := json.Unmarshal([]byte(payload), &cg); err != nil {
			return err
		}
		return db.DB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "content_id"}, {Name: "genre_id"}},
			DoNothing: true,
		}).Create(&cg).Error
	case "favorites":
		var f db.Favorite
		if err := json.Unmarshal([]byte(payload), &f); err != nil {
			return err
		}
		return db.DB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoNothing: true,
		}).Create(&f).Error
	case "watch_history":
		var w db.WatchHistory
		if err := json.Unmarshal([]byte(payload), &w); err != nil {
			return err
		}
		return db.DB.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoNothing: true,
		}).Create(&w).Error
	default:
		return fmt.Errorf("insert: unknown table %s", table)
	}
}

type updateEnvelope struct {
	ID      uint                   `json:"id"`
	Updates map[string]interface{} `json:"updates"`
}

func applyUpdate(table string, payload string) error {
	switch table {
	case "users":
		var env updateEnvelope
		if err := json.Unmarshal([]byte(payload), &env); err != nil {
			return err
		}
		return db.DB.Model(&db.User{}).Where("id = ?", env.ID).Updates(env.Updates).Error
	case "profiles":
		var env updateEnvelope
		if err := json.Unmarshal([]byte(payload), &env); err != nil {
			return err
		}
		return db.DB.Model(&db.Profile{}).Where("id = ?", env.ID).Updates(env.Updates).Error
	case "genres":
		var env updateEnvelope
		if err := json.Unmarshal([]byte(payload), &env); err != nil {
			return err
		}
		return db.DB.Model(&db.Genre{}).Where("id = ?", env.ID).Updates(env.Updates).Error
	case "content":
		var raw map[string]interface{}
		if err := json.Unmarshal([]byte(payload), &raw); err != nil {
			return err
		}
		if inc, ok := raw["increment_view"].(bool); ok && inc {
			idf, ok := raw["id"].(float64)
			if !ok {
				return fmt.Errorf("content increment: id")
			}
			return db.DB.Model(&db.Content{}).Where("id = ?", uint(idf)).Update("view_count", gorm.Expr("view_count + ?", 1)).Error
		}
		var env struct {
			ID       uint                   `json:"id"`
			Updates  map[string]interface{} `json:"updates"`
			GenreIDs []uint                 `json:"genre_ids,omitempty"`
		}
		if err := json.Unmarshal([]byte(payload), &env); err != nil {
			return err
		}
		if err := db.DB.Model(&db.Content{}).Where("id = ?", env.ID).Updates(env.Updates).Error; err != nil {
			return err
		}
		if len(env.GenreIDs) > 0 {
			db.DB.Where("content_id = ?", env.ID).Delete(&db.ContentGenre{})
			for _, gid := range env.GenreIDs {
				if err := db.DB.Create(&db.ContentGenre{ContentID: env.ID, GenreID: gid}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	case "watch_history":
		var env struct {
			ProfileID       uint `json:"profile_id"`
			ContentID       uint `json:"content_id"`
			ProgressSeconds int  `json:"progress_seconds"`
			Completed       bool `json:"completed"`
		}
		if err := json.Unmarshal([]byte(payload), &env); err != nil {
			return err
		}
		var h db.WatchHistory
		err := db.DB.Where("profile_id = ? AND content_id = ?", env.ProfileID, env.ContentID).First(&h).Error
		if err == nil {
			return db.DB.Model(&h).Updates(map[string]interface{}{
				"progress_seconds": env.ProgressSeconds,
				"completed":        env.Completed,
				"last_watched":     time.Now(),
			}).Error
		}
		h = db.WatchHistory{
			ProfileID:       env.ProfileID,
			ContentID:       env.ContentID,
			ProgressSeconds: env.ProgressSeconds,
			Completed:       env.Completed,
			LastWatched:     time.Now(),
		}
		return db.DB.Create(&h).Error
	default:
		return fmt.Errorf("update: unknown table %s", table)
	}
}

func applyDelete(table string, payload string) error {
	var env struct {
		ID         uint `json:"id"`
		ProfileID  uint `json:"profile_id"`
		ClearWatch bool `json:"clear_watch_for_profile"`
	}
	if err := json.Unmarshal([]byte(payload), &env); err != nil {
		return err
	}
	switch table {
	case "users":
		return db.DB.Delete(&db.User{}, env.ID).Error
	case "content":
		return db.DB.Delete(&db.Content{}, env.ID).Error
	case "genres":
		return db.DB.Delete(&db.Genre{}, env.ID).Error
	case "profiles":
		return db.DB.Delete(&db.Profile{}, env.ID).Error
	case "favorites":
		return db.DB.Delete(&db.Favorite{}, env.ID).Error
	case "watch_history":
		if env.ClearWatch {
			return db.DB.Where("profile_id = ?", env.ProfileID).Delete(&db.WatchHistory{}).Error
		}
		return db.DB.Delete(&db.WatchHistory{}, env.ID).Error
	default:
		return fmt.Errorf("delete: unknown table %s", table)
	}
}
