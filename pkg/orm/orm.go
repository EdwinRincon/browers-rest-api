package orm

import (
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/EdwinRincon/browersfc-api/config"
	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence/model"
	_ "github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	instance *gorm.DB
	once     sync.Once
	initErr  error
)

// GetDBInstance returns a singleton *gorm.DB instance.
func GetDBInstance() (*gorm.DB, error) {
	once.Do(func() {
		initErr = initializeDatabase()
	})
	return instance, initErr
}

func initializeDatabase() error {
	gormDB, err := open()
	if err != nil {
		return err
	}
	instance = gormDB

	if err := Migrate(gormDB); err != nil {
		return err
	}
	return EnsureRoles(gormDB)
}

// open connects to the configured database without changing its schema.
func open() (*gorm.DB, error) {
	dsn, err := config.GetDBURL()
	if err != nil {
		return nil, fmt.Errorf("error getting database URL: %w", err)
	}
	sqlDB, err := openSQLConnection(dsn)
	if err != nil {
		return nil, err
	}
	configureConnectionPool(sqlDB)
	return openGormConnection(sqlDB)
}

func openSQLConnection(dsn string) (*sql.DB, error) {
	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("error opening SQL connection: %w", err)
	}
	return sqlDB, nil
}

func openGormConnection(sqlDB *sql.DB) (*gorm.DB, error) {
	gormConfig := &gorm.Config{Logger: NewContextAwareGormLogger()}
	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("error opening GORM connection: %w", err)
	}
	return gormDB, nil
}

func configureConnectionPool(sqlDB *sql.DB) {
	// The free plan of Supabase allows 15, and a deploy runs two instances for a while
	sqlDB.SetMaxOpenConns(5)
	sqlDB.SetMaxIdleConns(2)
	sqlDB.SetConnMaxLifetime(time.Hour)
}

// accountModels returns the tables of the accounts and of the subscribed browsers, each after
// the ones it references.
func accountModels() []any {
	return []any{&model.Role{}, &model.User{}, &model.Passkey{}, &model.Invitation{}, &model.AuthChallenge{}, &model.PushSubscription{}}
}

// leagueModels returns the tables of the league data, each after the ones it references.
func leagueModels() []any {
	return []any{
		&model.Season{}, &model.Team{}, &model.Player{}, &model.SquadMember{},
		&model.Match{}, &model.MatchPlayer{}, &model.Goal{}, &model.Broadcast{}, &model.Article{},
	}
}

// Migrate creates or updates the database schema. A failure leaves it as it was.
func Migrate(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		models := append(accountModels(), leagueModels()...)
		if err := tx.AutoMigrate(models...); err != nil {
			return fmt.Errorf("error migrating the schema: %w", err)
		}
		return closeToOtherRoles(tx, models)
	})
}

// closeToOtherRoles turns on row level security without any policy: only the owner of the
// tables, which is the API, can use them. Hosts such as Supabase have other roles that anybody
// on the internet can use.
func closeToOtherRoles(tx *gorm.DB, models []any) error {
	for _, value := range models {
		statement := &gorm.Statement{DB: tx}
		if err := statement.Parse(value); err != nil {
			return fmt.Errorf("error reading a model: %w", err)
		}
		if err := tx.Exec("ALTER TABLE ? ENABLE ROW LEVEL SECURITY", clause.Table{Name: statement.Schema.Table}).Error; err != nil {
			return fmt.Errorf("error protecting the table %s: %w", statement.Schema.Table, err)
		}
	}
	return nil
}

// EnsureRoles creates the roles that accounts can have, unless they exist.
func EnsureRoles(db *gorm.DB) error {
	roles := make([]model.Role, 0, len(domain.Roles()))
	for _, role := range domain.Roles() {
		roles = append(roles, model.Role{Name: role.Name, Description: role.Description})
	}
	err := db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "name"}}, DoNothing: true}).Create(&roles).Error
	if err != nil {
		return fmt.Errorf("error creating roles: %w", err)
	}
	return nil
}
