package orm

import (
	"fmt"

	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
	"gorm.io/gorm"
)

// LegacyAccounts is what remains from the Google login: roles that no longer give access,
// their users, and the link between players and users.
type LegacyAccounts struct {
	Users         int64
	Roles         int64
	LinkedPlayers int64
}

// CountLegacyAccounts reports what RemoveLegacyAccounts would delete.
func CountLegacyAccounts(db *gorm.DB) (LegacyAccounts, error) {
	var found LegacyAccounts
	if err := legacyRoles(db).Count(&found.Roles).Error; err != nil {
		return found, fmt.Errorf("count legacy roles: %w", err)
	}
	if err := legacyUsers(db).Count(&found.Users).Error; err != nil {
		return found, fmt.Errorf("count legacy users: %w", err)
	}
	if db.Migrator().HasColumn("players", "user_id") {
		if err := db.Table("players").Where("user_id IS NOT NULL").Count(&found.LinkedPlayers).Error; err != nil {
			return found, fmt.Errorf("count linked players: %w", err)
		}
	}
	return found, nil
}

// RemoveLegacyAccounts permanently deletes the legacy accounts. The players stay.
func RemoveLegacyAccounts(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("ALTER TABLE players DROP COLUMN IF EXISTS user_id").Error; err != nil {
			return fmt.Errorf("unlink players: %w", err)
		}
		for _, access := range []any{&model.Passkey{}, &model.Invitation{}} {
			if err := tx.Where("user_id IN (?)", legacyUsers(tx).Select("id")).Delete(access).Error; err != nil {
				return fmt.Errorf("delete the access of legacy users: %w", err)
			}
		}
		if err := legacyUsers(tx).Delete(&model.User{}).Error; err != nil {
			return fmt.Errorf("delete legacy users: %w", err)
		}
		if err := legacyRoles(tx).Delete(&model.Role{}).Error; err != nil {
			return fmt.Errorf("delete legacy roles: %w", err)
		}
		return nil
	})
}

func legacyRoles(db *gorm.DB) *gorm.DB {
	current := make([]string, 0, len(domain.Roles()))
	for _, role := range domain.Roles() {
		current = append(current, role.Name)
	}
	return db.Model(&model.Role{}).Where("name NOT IN ?", current)
}

func legacyUsers(db *gorm.DB) *gorm.DB {
	return db.Model(&model.User{}).Where("role_id IN (?)", legacyRoles(db).Select("id"))
}
