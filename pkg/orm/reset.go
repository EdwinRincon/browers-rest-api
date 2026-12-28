package orm

import (
	"errors"
	"fmt"

	"github.com/EdwinRincon/browersfc-api/config"
	"gorm.io/gorm"
)

// ResetLeagueData permanently deletes the league data of the configured database and
// creates its tables again. It refuses to run outside development.
func ResetLeagueData() error {
	if !config.IsDevelopment() {
		return errors.New("resetting the league data requires GIN_MODE=debug")
	}
	db, err := open()
	if err != nil {
		return err
	}
	return resetLeagueData(db)
}

func resetLeagueData(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Migrator().DropTable(leagueModels()...); err != nil {
			return fmt.Errorf("drop league tables: %w", err)
		}
		return Migrate(tx)
	})
}
