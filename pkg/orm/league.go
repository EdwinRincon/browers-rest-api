package orm

import (
	"errors"
	"fmt"

	"github.com/EdwinRincon/browersfc-api/config"
	"gorm.io/gorm"
)

// errOldLeagueData stops the start, because the new schema cannot hold the old league data.
var errOldLeagueData = errors.New("the database has league data in the previous schema; " +
	"run the API with -reset-league-data to delete it (accounts and passkeys stay)")

// oldLeagueTables holds the tables that changed, before the ones they depend on.
const oldLeagueTables = "lineups, player_stats, team_stats, player_teams, matches, articles, players, teams, seasons"

// ResetLeagueData permanently deletes the league data of the configured database and
// creates the tables again. It refuses to run outside development.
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
		if err := tx.Exec("DROP TABLE IF EXISTS match_players, " + oldLeagueTables).Error; err != nil {
			return fmt.Errorf("drop league tables: %w", err)
		}
		return Migrate(tx)
	})
}

// upgradeOldSchema prepares a database of the previous version, which kept the lineups, the
// statistics and the standings in tables of their own. AutoMigrate cannot do this alone.
func upgradeOldSchema(db *gorm.DB) error {
	if db.Migrator().HasTable("team_stats") {
		var hasData bool
		err := db.Raw(`SELECT EXISTS (SELECT 1 FROM seasons) OR EXISTS (SELECT 1 FROM teams)
			OR EXISTS (SELECT 1 FROM players)`).Scan(&hasData).Error
		if err != nil {
			return fmt.Errorf("check old league data: %w", err)
		}
		if hasData {
			return errOldLeagueData
		}
		if err := db.Exec("DROP TABLE IF EXISTS " + oldLeagueTables).Error; err != nil {
			return fmt.Errorf("drop old league tables: %w", err)
		}
	}
	return upgradeAccountColumns(db)
}

// upgradeAccountColumns converts the IDs from text to uuid and the dates without a time
// zone, which are in UTC, to dates with one.
func upgradeAccountColumns(db *gorm.DB) error {
	err := db.Exec(`DO $$
		DECLARE col record;
		BEGIN
			FOR col IN SELECT table_name, column_name, data_type FROM information_schema.columns
				WHERE table_schema = current_schema()
					AND (data_type = 'timestamp without time zone' AND table_name IN ('roles', 'users')
						OR data_type = 'character' AND (table_name, column_name) IN (('users', 'id'),
							('passkeys', 'id'), ('passkeys', 'user_id'), ('invitations', 'user_id'), ('auth_challenges', 'id')))
			LOOP
				IF col.data_type = 'character' THEN
					EXECUTE format('ALTER TABLE %I ALTER COLUMN %I TYPE uuid USING %2$I::uuid', col.table_name, col.column_name);
				ELSE
					EXECUTE format('ALTER TABLE %I ALTER COLUMN %I TYPE timestamptz USING %2$I AT TIME ZONE ''UTC''', col.table_name, col.column_name);
				END IF;
			END LOOP;
		END $$`).Error
	if err != nil {
		return fmt.Errorf("upgrade account columns: %w", err)
	}
	return nil
}
