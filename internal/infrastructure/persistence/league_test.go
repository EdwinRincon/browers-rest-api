package persistence_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/EdwinRincon/browersfc-api/domain"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence"
	"gorm.io/gorm"
)

func ptr[T any](v T) *T { return &v }

// createMatch creates a match of the league that createLeague makes and saves its players.
func createMatch(t *testing.T, db *gorm.DB, status string, home, away uint64, homeGoals, awayGoals uint8, mvp *uint64, players ...domain.MatchPlayer) *domain.Match {
	t.Helper()
	ctx := context.Background()
	repo := persistence.NewMatchRepository(db)
	match := &domain.Match{
		Status: status, Kickoff: time.Date(2030, 5, 1, 20, 0, 0, 0, time.UTC), Location: "Home Ground",
		HomeGoals: homeGoals, AwayGoals: awayGoals, HomeTeamID: home, AwayTeamID: away, SeasonID: 1,
	}
	if err := repo.CreateMatch(ctx, match); err != nil {
		t.Fatalf("create match: %v", err)
	}
	if err := repo.SaveMatchPlayers(ctx, match.ID, players, mvp); err != nil {
		t.Fatalf("save match players: %v", err)
	}
	return match
}

func TestSaveMatchPlayersReplacesPlayersAndMVP(t *testing.T) {
	db := newTestDB(t)
	createLeague(t, db)
	repo := persistence.NewMatchRepository(db)
	ctx := context.Background()
	match := createMatch(t, db, "completed", 1, 2, 1, 0, ptr(uint64(1)),
		domain.MatchPlayer{PlayerID: 1, TeamID: 1, Position: "del", Starting: true, Goals: 1, Rating: ptr(uint8(80))},
		domain.MatchPlayer{PlayerID: 3, TeamID: 2, Position: "por", Starting: true})

	replacement := []domain.MatchPlayer{
		{PlayerID: 2, TeamID: 1, Position: "por"},
		{PlayerID: 1, TeamID: 1, Position: "med", Starting: true, MinutesPlayed: 90},
	}
	if err := repo.SaveMatchPlayers(ctx, match.ID, replacement, nil); err != nil {
		t.Fatalf("replace: %v", err)
	}
	players, err := repo.GetMatchPlayers(ctx, match.ID)
	if err != nil || len(players) != 2 {
		t.Fatalf("players = %+v, %v; want 2", players, err)
	}
	if first := players[0]; first.PlayerID != 1 || first.Position != "med" || first.Goals != 0 || first.Rating != nil || first.Player == nil || first.Player.NickName != "A1" {
		t.Errorf("first player = %+v, want the starter with the new data", first)
	}
	if got, err := repo.GetMatchByID(ctx, match.ID); err != nil || got.MVPPlayerID != nil {
		t.Errorf("MVP = %v, %v; want none", got, err)
	}

	// A failure keeps what there was
	missing := []domain.MatchPlayer{{PlayerID: 99, TeamID: 1, Position: "del"}}
	if err := repo.SaveMatchPlayers(ctx, match.ID, missing, ptr(uint64(1))); !errors.Is(err, domain.ErrInvalidData) {
		t.Errorf("missing player error = %v, want ErrInvalidData", err)
	}
	players, _ = repo.GetMatchPlayers(ctx, match.ID)
	got, _ := repo.GetMatchByID(ctx, match.ID)
	if len(players) != 2 || got.MVPPlayerID != nil {
		t.Errorf("after the failure: %d players and MVP %v, want no change", len(players), got.MVPPlayerID)
	}
}

func TestUpdateMatchKeepsTheMVP(t *testing.T) {
	db := newTestDB(t)
	createLeague(t, db)
	repo := persistence.NewMatchRepository(db)
	match := createMatch(t, db, "completed", 1, 2, 1, 0, ptr(uint64(1)), domain.MatchPlayer{PlayerID: 1, TeamID: 1, Position: "del"})

	match.MVPPlayerID, match.Location = nil, "Elsewhere"
	if err := repo.UpdateMatch(context.Background(), match.ID, match); err != nil {
		t.Fatalf("update: %v", err)
	}
	got, err := repo.GetMatchByID(context.Background(), match.ID)
	if err != nil || got.Location != "Elsewhere" || got.MVPPlayerID == nil || *got.MVPPlayerID != 1 {
		t.Errorf("match = %+v, %v; want the new location and the same MVP", got, err)
	}
}

func TestStandings(t *testing.T) {
	db := newTestDB(t)
	createLeague(t, db)
	repo := persistence.NewStatisticsRepository(db)
	ctx := context.Background()
	if standings, err := repo.GetStandings(ctx, 1); err != nil || len(standings) != 0 {
		t.Errorf("without matches: %+v, %v; want none", standings, err)
	}

	createMatch(t, db, "completed", 1, 2, 2, 2, nil)
	createMatch(t, db, "completed", 2, 1, 0, 3, nil)
	createMatch(t, db, "scheduled", 3, 1, 9, 0, nil)
	createMatch(t, db, "in_progress", 2, 3, 0, 9, nil)

	standings, err := repo.GetStandings(ctx, 1)
	if err != nil || len(standings) != 3 {
		t.Fatalf("standings = %+v, %v; want 3 rows", standings, err)
	}
	first, second, third := standings[0], standings[1], standings[2]
	if first.Team.ShortName != "TA" || first.Rank != 1 || first.Points != 4 || first.Played != 2 || first.Wins != 1 || first.Draws != 1 || first.GoalsFor != 5 || first.GoalsAgainst != 2 {
		t.Errorf("first = %+v", first)
	}
	if second.Team.ShortName != "TB" || second.Rank != 2 || second.Points != 1 || second.Losses != 1 {
		t.Errorf("second = %+v", second)
	}
	if third.Team.ShortName != "TC" || third.Played != 0 || third.Points != 0 || third.GoalsFor != 0 {
		t.Errorf("third = %+v, want a team without results", third)
	}
}

func TestStandingsShareTheRankOnATie(t *testing.T) {
	db := newTestDB(t)
	createLeague(t, db)
	createMatch(t, db, "completed", 1, 2, 1, 1, nil)
	standings, err := persistence.NewStatisticsRepository(db).GetStandings(context.Background(), 1)
	if err != nil || len(standings) != 2 || standings[0].Rank != 1 || standings[1].Rank != 1 {
		t.Errorf("standings = %+v, %v; want two teams in the first place", standings, err)
	}
}

func TestPlayerStatsAndCareer(t *testing.T) {
	db := newTestDB(t)
	createLeague(t, db)
	repo := persistence.NewStatisticsRepository(db)
	ctx := context.Background()
	createMatch(t, db, "completed", 1, 2, 2, 0, ptr(uint64(1)),
		domain.MatchPlayer{PlayerID: 1, TeamID: 1, Position: "del", Starting: true, MinutesPlayed: 90, Goals: 2, Rating: ptr(uint8(80))},
		domain.MatchPlayer{PlayerID: 2, TeamID: 1, Position: "med"}) // Did not play
	createMatch(t, db, "in_progress", 2, 1, 0, 1, nil,
		domain.MatchPlayer{PlayerID: 1, TeamID: 1, Position: "del", Starting: true, Goals: 1, Rating: ptr(uint8(71))})
	createMatch(t, db, "scheduled", 1, 3, 0, 0, nil,
		domain.MatchPlayer{PlayerID: 1, TeamID: 1, Position: "del", Starting: true})

	stats, total, err := repo.GetPlayerStats(ctx, domain.PlayerStatsFilter{SeasonID: 1}, "goals", "desc", 0, 10)
	if err != nil || total != 6 || len(stats) != 6 {
		t.Fatalf("stats = %+v, total %d, %v; want the 6 players", stats, total, err)
	}
	best := stats[0]
	if best.Player.NickName != "A1" || best.Team.ShortName != "TA" || best.SquadNumber == nil || *best.SquadNumber != 1 ||
		best.Matches != 2 || best.Starts != 2 || best.Goals != 3 || best.MinutesPlayed != 90 || best.MVPCount != 1 || best.Rating == nil || *best.Rating != 76 {
		t.Errorf("best = %+v", best)
	}
	if other := stats[1]; other.Player.NickName != "A2" || other.Matches != 0 || other.Rating != nil {
		t.Errorf("second = %+v, want A2 without matches", other)
	}

	team, total, err := repo.GetPlayerStats(ctx, domain.PlayerStatsFilter{SeasonID: 1, TeamID: ptr(uint64(2))}, "rating", "desc", 1, 1)
	if err != nil || total != 2 || len(team) != 1 || team[0].Player.NickName != "B2" {
		t.Errorf("second page of team B = %+v, total %d, %v; want B2 of 2", team, total, err)
	}
	if _, _, err := repo.GetPlayerStats(ctx, domain.PlayerStatsFilter{SeasonID: 1}, "goals; DROP TABLE users--", "desc", 0, 10); err == nil {
		t.Error("unknown sort field was accepted")
	}

	career, err := repo.GetPlayerCareer(ctx, 1)
	if err != nil || career.Goals != 3 || career.Matches != 2 || career.MVPCount != 1 || career.SquadNumber == nil || *career.SquadNumber != 1 {
		t.Errorf("career = %+v, %v", career, err)
	}
	career, err = repo.GetPlayerCareer(ctx, 6)
	if err != nil || career.Matches != 0 || career.Rating != nil || career.SquadNumber == nil || *career.SquadNumber != 2 {
		t.Errorf("career without matches = %+v, %v", career, err)
	}
}

func TestListFilters(t *testing.T) {
	db := newTestDB(t)
	createLeague(t, db)
	ctx := context.Background()
	if err := persistence.NewSeasonRepository(db).CreateSeason(ctx, newSeason(2031, false)); err != nil {
		t.Fatal(err)
	}
	createMatch(t, db, "completed", 1, 2, 0, 0, nil)
	createMatch(t, db, "scheduled", 3, 1, 0, 0, nil)

	matches := persistence.NewMatchRepository(db)
	for name, tt := range map[string]struct {
		filter domain.MatchFilter
		want   int64
	}{
		"none":         {domain.MatchFilter{}, 2},
		"season":       {domain.MatchFilter{SeasonID: ptr(uint64(1))}, 2},
		"other season": {domain.MatchFilter{SeasonID: ptr(uint64(2))}, 0},
		"home or away": {domain.MatchFilter{TeamID: ptr(uint64(1))}, 2},
		"all together": {domain.MatchFilter{SeasonID: ptr(uint64(1)), TeamID: ptr(uint64(3)), Status: "scheduled"}, 1},
	} {
		got, total, err := matches.GetPaginatedMatches(ctx, tt.filter, "home_team", "asc", 0, 10)
		if err != nil || total != tt.want || int64(len(got)) != tt.want {
			t.Errorf("matches by %s = %d of %d, %v; want %d", name, len(got), total, err, tt.want)
		}
	}

	squads := persistence.NewPlayerTeamRepository(db)
	filter := domain.PlayerTeamFilter{SeasonID: ptr(uint64(1)), TeamID: ptr(uint64(2))}
	squad, total, err := squads.GetPaginatedPlayerTeams(ctx, filter, "squad_number", "desc", 0, 10)
	if err != nil || total != 2 || squad[0].Player.NickName != "B2" || squad[0].Season.Year != 2030 {
		t.Errorf("squad = %+v, total %d, %v", squad, total, err)
	}

	articles := persistence.NewArticleRepository(db)
	if err := articles.CreateArticle(ctx, &domain.Article{Title: "Title", Content: "Content", Date: time.Now(), SeasonID: 1}); err != nil {
		t.Fatal(err)
	}
	for season, want := range map[uint64]int64{1: 1, 2: 0} {
		if _, total, err := articles.GetPaginatedArticles(ctx, &season, "date", "desc", 0, 10); err != nil || total != want {
			t.Errorf("articles of season %d = %d, %v; want %d", season, total, err, want)
		}
	}
}

func TestSquadRules(t *testing.T) {
	db := newTestDB(t)
	createLeague(t, db)
	repo := persistence.NewPlayerTeamRepository(db)
	ctx := context.Background()

	for name, tt := range map[string]struct {
		place domain.PlayerTeam
		want  error
	}{
		"player twice":     {domain.PlayerTeam{PlayerID: 1, TeamID: 1, SeasonID: 1}, domain.ErrRecordAlreadyExists},
		"number twice":     {domain.PlayerTeam{PlayerID: 3, TeamID: 1, SeasonID: 1, SquadNumber: ptr(uint8(1))}, domain.ErrRecordAlreadyExists},
		"missing player":   {domain.PlayerTeam{PlayerID: 99, TeamID: 1, SeasonID: 1}, domain.ErrInvalidData},
		"without a number": {domain.PlayerTeam{PlayerID: 3, TeamID: 1, SeasonID: 1}, nil},
		"no number again":  {domain.PlayerTeam{PlayerID: 4, TeamID: 1, SeasonID: 1}, nil},
	} {
		if err := repo.Create(ctx, &tt.place); !errors.Is(err, tt.want) {
			t.Errorf("%s: error = %v, want %v", name, err, tt.want)
		}
	}
}

func TestRecordsInUseCannotBeDeleted(t *testing.T) {
	db := newTestDB(t)
	createLeague(t, db)
	ctx := context.Background()
	match := createMatch(t, db, "completed", 1, 2, 0, 0, nil, domain.MatchPlayer{PlayerID: 1, TeamID: 1, Position: "del"})
	squads := persistence.NewPlayerTeamRepository(db)

	for name, remove := range map[string]func() error{
		"season": func() error { return persistence.NewSeasonRepository(db).DeleteSeason(ctx, 1) },
		"team":   func() error { return persistence.NewTeamRepository(db).DeleteTeam(ctx, 1) },
		"player": func() error { return persistence.NewPlayerRepository(db).DeletePlayer(ctx, 1) },
		"squad":  func() error { return squads.DeletePlayerTeam(ctx, 1) },
	} {
		if err := remove(); !errors.Is(err, domain.ErrRecordInUse) {
			t.Errorf("%s: error = %v, want ErrRecordInUse", name, err)
		}
	}
	if err := squads.DeletePlayerTeam(ctx, 2); err != nil {
		t.Errorf("player without matches: %v", err)
	}

	if err := persistence.NewMatchRepository(db).DeleteMatch(ctx, match.ID); err != nil {
		t.Fatalf("delete match: %v", err)
	}
	if err := squads.DeletePlayerTeam(ctx, 1); err != nil {
		t.Errorf("player after deleting the match: %v", err)
	}
}

func TestThereIsOneClubAtMost(t *testing.T) {
	db := newTestDB(t)
	createLeague(t, db)
	repo := persistence.NewTeamRepository(db)
	ctx := context.Background()
	if club, err := repo.GetClub(ctx); err != nil || club != nil {
		t.Fatalf("club = %v, %v; want none", club, err)
	}
	for _, id := range []uint64{1, 2} {
		team, err := repo.GetTeamByID(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		team.IsClub = true
		if err := repo.UpdateTeam(ctx, team); err != nil {
			t.Fatalf("choose team %d: %v", id, err)
		}
		if club, err := repo.GetClub(ctx); err != nil || club == nil || club.ID != id {
			t.Errorf("club = %+v, %v; want team %d", club, err, id)
		}
	}
	if err := db.Exec("UPDATE teams SET is_club = true").Error; err == nil {
		t.Error("database accepted several clubs")
	}
}
