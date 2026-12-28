package persistence

import (
	"context"
	"fmt"

	"github.com/EdwinRincon/browersfc-api/domain"
	"gorm.io/gorm"
)

// StatisticsRepositoryImpl implements domain.StatisticsRepository with read-only queries.
type StatisticsRepositoryImpl struct {
	db *gorm.DB
}

func NewStatisticsRepository(db *gorm.DB) domain.StatisticsRepository {
	return &StatisticsRepositoryImpl{db: db}
}

// playedMatchesSQL holds the rows that count: a scheduled match can already have a lineup.
const playedMatchesSQL = `
	SELECT mp.*, m.season_id, COALESCE(m.mvp_player_id = mp.player_id, false) AS is_mvp,
		mp.starting OR mp.minutes_played > 0 AS took_part
	FROM match_players mp JOIN matches m ON m.id = mp.match_id
	WHERE m.status IN ('in_progress', 'completed')`

const playerTotalsSQL = `
	COUNT(*) FILTER (WHERE p.took_part) AS matches,
	COUNT(*) FILTER (WHERE p.starting) AS starts,
	COALESCE(SUM(p.minutes_played), 0) AS minutes_played,
	COALESCE(SUM(p.goals), 0) AS goals,
	COALESCE(SUM(p.assists), 0) AS assists,
	COALESCE(SUM(p.saves), 0) AS saves,
	COALESCE(SUM(p.yellow_cards), 0) AS yellow_cards,
	COALESCE(SUM(p.red_cards), 0) AS red_cards,
	COUNT(*) FILTER (WHERE p.is_mvp) AS mvp_count,
	ROUND(AVG(p.rating))::smallint AS rating`

type standingRow struct {
	domain.Standing
	TeamID    uint64
	FullName  string
	ShortName string
	Shield    string
}

func (r *StatisticsRepositoryImpl) GetStandings(ctx context.Context, seasonID uint64) ([]domain.Standing, error) {
	// Every match gives one row per team. Those not completed only add the team to the table.
	const query = `
		WITH results AS (
			SELECT home_team_id AS team_id, home_goals AS scored, away_goals AS conceded, status = 'completed' AS done
			FROM matches WHERE season_id = @season
			UNION ALL
			SELECT away_team_id, away_goals, home_goals, status = 'completed'
			FROM matches WHERE season_id = @season
		), totals AS (
			SELECT team_id,
				COUNT(*) FILTER (WHERE done) AS played,
				COUNT(*) FILTER (WHERE done AND scored > conceded) AS wins,
				COUNT(*) FILTER (WHERE done AND scored = conceded) AS draws,
				COUNT(*) FILTER (WHERE done AND scored < conceded) AS losses,
				COALESCE(SUM(scored) FILTER (WHERE done), 0) AS goals_for,
				COALESCE(SUM(conceded) FILTER (WHERE done), 0) AS goals_against
			FROM results GROUP BY team_id
		)
		SELECT RANK() OVER (ORDER BY 3 * wins + draws DESC, goals_for - goals_against DESC, goals_for DESC) AS rank,
			totals.*, 3 * wins + draws AS points, teams.full_name, teams.short_name, teams.shield
		FROM totals JOIN teams ON teams.id = totals.team_id
		ORDER BY rank, teams.full_name`

	var rows []standingRow
	if err := r.db.WithContext(ctx).Raw(query, map[string]any{"season": seasonID}).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("error calculating the standings: %w", err)
	}

	standings := make([]domain.Standing, len(rows))
	for i, row := range rows {
		standings[i] = row.Standing
		standings[i].Team = domain.Team{ID: row.TeamID, FullName: row.FullName, ShortName: row.ShortName, Shield: row.Shield}
	}
	return standings, nil
}

// playerStatsSort holds the columns that can order the player statistics.
var playerStatsSort = map[string]string{
	"player":         "nick_name",
	"team":           "team_name",
	"squad_number":   "squad_number",
	"matches":        "matches",
	"starts":         "starts",
	"minutes_played": "minutes_played",
	"goals":          "goals",
	"assists":        "assists",
	"saves":          "saves",
	"yellow_cards":   "yellow_cards",
	"red_cards":      "red_cards",
	"mvp_count":      "mvp_count",
	"rating":         "rating",
}

type playerStatsRow struct {
	domain.PlayerTotals
	PlayerID    uint64
	NickName    string
	Position    string
	SquadNumber *uint8
	TeamID      uint64
	TeamName    string
	ShortName   string
}

func (r *StatisticsRepositoryImpl) GetPlayerStats(ctx context.Context, filter domain.PlayerStatsFilter, sort string, order string, page int, pageSize int) ([]domain.PlayerSeasonStats, int64, error) {
	column, ok := playerStatsSort[sort]
	if !ok {
		return nil, 0, fmt.Errorf("invalid sort field: %s", sort)
	}
	direction := "ASC"
	if SortOrder(order) == SortOrderDesc {
		direction = "DESC"
	}

	squad := whereOptional(r.db.WithContext(ctx).Table("player_teams pt").Where("pt.season_id = ?", filter.SeasonID), "pt.team_id", filter.TeamID).
		Session(&gorm.Session{})
	var total int64
	if err := squad.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("error counting the player statistics: %w", err)
	}

	var rows []playerStatsRow
	err := squad.
		Select(`pt.player_id, pl.nick_name, pl.position,
			pt.squad_number, pt.team_id, t.full_name AS team_name, t.short_name, ` + playerTotalsSQL).
		Joins("JOIN players pl ON pl.id = pt.player_id").
		Joins("JOIN teams t ON t.id = pt.team_id").
		Joins("LEFT JOIN (" + playedMatchesSQL + ") p ON p.player_id = pt.player_id AND p.team_id = pt.team_id AND p.season_id = pt.season_id").
		Group("pt.id, pl.id, t.id").
		// Built only from constants, so no request text reaches the SQL
		Order(column + " " + direction + " NULLS LAST, nick_name, pt.id").
		Offset(page * pageSize).Limit(pageSize).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, fmt.Errorf("error calculating the player statistics: %w", err)
	}

	stats := make([]domain.PlayerSeasonStats, len(rows))
	for i, row := range rows {
		stats[i] = domain.PlayerSeasonStats{
			Player:       domain.Player{ID: row.PlayerID, NickName: row.NickName, Position: row.Position},
			Team:         domain.Team{ID: row.TeamID, FullName: row.TeamName, ShortName: row.ShortName},
			SquadNumber:  row.SquadNumber,
			PlayerTotals: row.PlayerTotals,
		}
	}
	return stats, total, nil
}

func (r *StatisticsRepositoryImpl) GetPlayerCareer(ctx context.Context, playerID uint64) (*domain.PlayerCareer, error) {
	var career domain.PlayerCareer
	query := `SELECT ` + playerTotalsSQL + `, (
			SELECT pt.squad_number FROM player_teams pt JOIN seasons s ON s.id = pt.season_id
			WHERE pt.player_id = @player AND s.is_current ORDER BY pt.id DESC LIMIT 1
		) AS squad_number
		FROM (` + playedMatchesSQL + ` AND mp.player_id = @player) p`
	if err := r.db.WithContext(ctx).Raw(query, map[string]any{"player": playerID}).Scan(&career).Error; err != nil {
		return nil, fmt.Errorf("error calculating the career of a player: %w", err)
	}
	return &career, nil
}
