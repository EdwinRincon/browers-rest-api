package server

import (
	"github.com/EdwinRincon/browersfc-api/domain"
	domainservice "github.com/EdwinRincon/browersfc-api/internal/domain/service"
)

// CreateAuthenticationDomainService creates an authentication domain service with repository implementing domain interface
func CreateAuthenticationDomainService(authRepo domain.AuthenticationRepository, userRepo domain.UserRepository) *domainservice.AuthenticationDomainService {
	return domainservice.NewAuthenticationDomainService(authRepo, userRepo)
}

// CreatePasskeyDomainService creates a passkey domain service with repositories implementing domain interfaces
func CreatePasskeyDomainService(
	userRepo domain.UserRepository,
	passkeyRepo domain.PasskeyRepository,
	invitationRepo domain.InvitationRepository,
	challengeRepo domain.AuthChallengeRepository,
	verifier domain.PasskeyVerifier,
) *domainservice.PasskeyDomainService {
	return domainservice.NewPasskeyDomainService(userRepo, passkeyRepo, invitationRepo, challengeRepo, verifier)
}

// CreateArticleDomainService creates an article domain service with repository implementing domain interface
func CreateArticleDomainService(articleRepo domain.ArticleRepository, seasonRepo domain.SeasonRepository) *domainservice.ArticleDomainService {
	return domainservice.NewArticleDomainService(articleRepo, seasonRepo)
}

// CreateMatchDomainService creates a match domain service with repository implementing domain interface
func CreateMatchDomainService(matchRepo domain.MatchRepository) *domainservice.MatchDomainService {
	// Repository already implements domain.MatchRepository interface
	return domainservice.NewMatchDomainService(matchRepo)
}

// CreateRoleDomainService creates a role domain service with repository implementing domain interface
func CreateRoleDomainService(roleRepo domain.RoleRepository) *domainservice.RoleDomainService {
	return domainservice.NewRoleDomainService(roleRepo)
}

// CreateSeasonDomainService creates a season domain service with repository implementing domain interface
func CreateSeasonDomainService(seasonRepo domain.SeasonRepository) *domainservice.SeasonDomainService {
	return domainservice.NewSeasonDomainService(seasonRepo)
}

// CreateUserDomainService creates a user domain service with repository implementing domain interface
func CreateUserDomainService(userRepo domain.UserRepository) *domainservice.UserDomainService {
	return domainservice.NewUserDomainService(userRepo)
}

// CreateTeamDomainService creates a team domain service with repository implementing domain interface
func CreateTeamDomainService(teamRepo domain.TeamRepository) *domainservice.TeamDomainService {
	return domainservice.NewTeamDomainService(teamRepo)
}

// CreatePlayerDomainService creates a player domain service with repository implementing domain interface
func CreatePlayerDomainService(playerRepo domain.PlayerRepository) *domainservice.PlayerDomainService {
	return domainservice.NewPlayerDomainService(playerRepo)
}

// CreatePlayerTeamDomainService creates a player team domain service with repository implementing domain interface
func CreatePlayerTeamDomainService(
	playerTeamRepo domain.PlayerTeamRepository,
	playerRepo domain.PlayerRepository,
	teamRepo domain.TeamRepository,
	seasonRepo domain.SeasonRepository,
) *domainservice.PlayerTeamDomainService {
	return domainservice.NewPlayerTeamDomainService(playerTeamRepo, playerRepo, teamRepo, seasonRepo)
}

// CreateLineupDomainService creates a lineup domain service with repository implementing domain interface
func CreateLineupDomainService(
	lineupRepo domain.LineupRepository,
	matchRepo domain.MatchRepository,
	playerRepo domain.PlayerRepository,
) *domainservice.LineupDomainService {
	return domainservice.NewLineupDomainService(lineupRepo, matchRepo, playerRepo)
}

// CreateTeamStatsDomainService creates a team stats domain service with repository implementing domain interface
func CreateTeamStatsDomainService(
	teamStatsRepo domain.TeamStatsRepository,
	teamRepo domain.TeamRepository,
	seasonRepo domain.SeasonRepository,
) *domainservice.TeamStatsDomainService {
	return domainservice.NewTeamStatsDomainService(teamStatsRepo, teamRepo, seasonRepo)
}

// CreatePlayerStatsDomainService creates a player stats domain service with repository implementing domain interface
func CreatePlayerStatsDomainService(
	playerStatsRepo domain.PlayerStatsRepository,
	playerRepo domain.PlayerRepository,
	matchRepo domain.MatchRepository,
	seasonRepo domain.SeasonRepository,
	teamRepo domain.TeamRepository,
) *domainservice.PlayerStatsDomainService {
	return domainservice.NewPlayerStatsDomainService(playerStatsRepo, playerRepo, matchRepo, seasonRepo, teamRepo)
}
