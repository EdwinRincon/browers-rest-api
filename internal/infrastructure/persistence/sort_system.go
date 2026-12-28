package persistence

import (
	"fmt"
	"strings"

	"gorm.io/gorm/clause"
)

// EntityType represents the type of entity being sorted
type EntityType string

const (
	EntityArticle    EntityType = "article"
	EntityMatch      EntityType = "match"
	EntityPlayer     EntityType = "player"
	EntityPlayerTeam EntityType = "player_team"
	EntityRole       EntityType = "role"
	EntitySeason     EntityType = "season"
	EntityTeam       EntityType = "team"
	EntityUser       EntityType = "user"
)

// SortOrder indicates the direction of sorting (ascending or descending).
type SortOrder string

const (
	SortOrderAsc  SortOrder = "asc"
	SortOrderDesc SortOrder = "desc"
)

// IsValid reports whether the sort order is valid.
func (s SortOrder) IsValid() bool {
	return s == SortOrderAsc || s == SortOrderDesc
}

// SortConfig represents the configuration for a sortable field.
type SortConfig struct {
	SQLFragment string
	IsRelation  bool
}

// EntitySortConfig holds all sorting configurations for all entities
var EntitySortConfig = map[EntityType]map[string]SortConfig{
	EntityArticle: {
		"id":         {SQLFragment: "articles.id", IsRelation: false},
		"title":      {SQLFragment: "articles.title", IsRelation: false},
		"content":    {SQLFragment: "articles.content", IsRelation: false},
		"img_banner": {SQLFragment: "articles.img_banner", IsRelation: false},
		"date":       {SQLFragment: "articles.date", IsRelation: false},
		"season_id":  {SQLFragment: "articles.season_id", IsRelation: false},
		"created_at": {SQLFragment: "articles.created_at", IsRelation: false},
		"updated_at": {SQLFragment: "articles.updated_at", IsRelation: false},
		"season":     {SQLFragment: "(SELECT year FROM seasons WHERE seasons.id = articles.season_id)", IsRelation: true},
	},
	EntityMatch: {
		"id":            {SQLFragment: "matches.id", IsRelation: false},
		"status":        {SQLFragment: "matches.status", IsRelation: false},
		"kickoff":       {SQLFragment: "matches.kickoff", IsRelation: false},
		"location":      {SQLFragment: "matches.location", IsRelation: false},
		"home_goals":    {SQLFragment: "matches.home_goals", IsRelation: false},
		"away_goals":    {SQLFragment: "matches.away_goals", IsRelation: false},
		"home_team_id":  {SQLFragment: "matches.home_team_id", IsRelation: false},
		"away_team_id":  {SQLFragment: "matches.away_team_id", IsRelation: false},
		"season_id":     {SQLFragment: "matches.season_id", IsRelation: false},
		"mvp_player_id": {SQLFragment: "matches.mvp_player_id", IsRelation: false},
		"created_at":    {SQLFragment: "matches.created_at", IsRelation: false},
		"updated_at":    {SQLFragment: "matches.updated_at", IsRelation: false},
		"season":        {SQLFragment: "(SELECT year FROM seasons WHERE seasons.id = matches.season_id)", IsRelation: true},
		"home_team":     {SQLFragment: "(SELECT short_name FROM teams WHERE teams.id = matches.home_team_id)", IsRelation: true},
		"away_team":     {SQLFragment: "(SELECT short_name FROM teams WHERE teams.id = matches.away_team_id)", IsRelation: true},
	},
	EntityPlayer: {
		"id":                {SQLFragment: "players.id", IsRelation: false},
		"nick_name":         {SQLFragment: "players.nick_name", IsRelation: false},
		"birth_date":        {SQLFragment: "players.birth_date", IsRelation: false},
		"height":            {SQLFragment: "players.height", IsRelation: false},
		"country":           {SQLFragment: "players.country", IsRelation: false},
		"secondary_country": {SQLFragment: "players.secondary_country", IsRelation: false},
		"foot":              {SQLFragment: "players.foot", IsRelation: false},
		"position":          {SQLFragment: "players.position", IsRelation: false},
		"injured":           {SQLFragment: "players.injured", IsRelation: false},
		"career_summary":    {SQLFragment: "players.career_summary", IsRelation: false},
		"created_at":        {SQLFragment: "players.created_at", IsRelation: false},
		"updated_at":        {SQLFragment: "players.updated_at", IsRelation: false},
	},
	EntityPlayerTeam: {
		"id":           {SQLFragment: "player_teams.id", IsRelation: false},
		"player_id":    {SQLFragment: "player_teams.player_id", IsRelation: false},
		"team_id":      {SQLFragment: "player_teams.team_id", IsRelation: false},
		"season_id":    {SQLFragment: "player_teams.season_id", IsRelation: false},
		"squad_number": {SQLFragment: "player_teams.squad_number", IsRelation: false},
		"created_at":   {SQLFragment: "player_teams.created_at", IsRelation: false},
		"updated_at":   {SQLFragment: "player_teams.updated_at", IsRelation: false},
		"player_name":  {SQLFragment: "(SELECT nick_name FROM players WHERE players.id = player_teams.player_id)", IsRelation: true},
		"team_name":    {SQLFragment: "(SELECT short_name FROM teams WHERE teams.id = player_teams.team_id)", IsRelation: true},
	},
	EntityRole: {
		"id":          {SQLFragment: "roles.id", IsRelation: false},
		"name":        {SQLFragment: "roles.name", IsRelation: false},
		"description": {SQLFragment: "roles.description", IsRelation: false},
		"created_at":  {SQLFragment: "roles.created_at", IsRelation: false},
		"updated_at":  {SQLFragment: "roles.updated_at", IsRelation: false},
	},
	EntitySeason: {
		"id":         {SQLFragment: "seasons.id", IsRelation: false},
		"year":       {SQLFragment: "seasons.year", IsRelation: false},
		"start_date": {SQLFragment: "seasons.start_date", IsRelation: false},
		"end_date":   {SQLFragment: "seasons.end_date", IsRelation: false},
		"is_current": {SQLFragment: "seasons.is_current", IsRelation: false},
		"created_at": {SQLFragment: "seasons.created_at", IsRelation: false},
		"updated_at": {SQLFragment: "seasons.updated_at", IsRelation: false},
	},
	EntityTeam: {
		"id":              {SQLFragment: "teams.id", IsRelation: false},
		"full_name":       {SQLFragment: "teams.full_name", IsRelation: false},
		"short_name":      {SQLFragment: "teams.short_name", IsRelation: false},
		"primary_color":   {SQLFragment: "teams.primary_color", IsRelation: false},
		"secondary_color": {SQLFragment: "teams.secondary_color", IsRelation: false},
		"shield":          {SQLFragment: "teams.shield", IsRelation: false},
		"created_at":      {SQLFragment: "teams.created_at", IsRelation: false},
		"updated_at":      {SQLFragment: "teams.updated_at", IsRelation: false},
	},
	EntityUser: {
		"id":          {SQLFragment: "users.id", IsRelation: false},
		"name":        {SQLFragment: "users.name", IsRelation: false},
		"last_name":   {SQLFragment: "users.last_name", IsRelation: false},
		"username":    {SQLFragment: "users.username", IsRelation: false},
		"birthdate":   {SQLFragment: "users.birthdate", IsRelation: false},
		"img_profile": {SQLFragment: "users.img_profile", IsRelation: false},
		"img_banner":  {SQLFragment: "users.img_banner", IsRelation: false},
		"role_id":     {SQLFragment: "users.role_id", IsRelation: false},
		"created_at":  {SQLFragment: "users.created_at", IsRelation: false},
		"updated_at":  {SQLFragment: "users.updated_at", IsRelation: false},
		"role_name":   {SQLFragment: "(SELECT name FROM roles WHERE roles.id = users.role_id)", IsRelation: true},
	},
}

// BuildOrderClause validates inputs and returns a safe GORM clause for ORDER BY.
// It supports both direct columns (via clause API) and pre-approved raw SQL fragments.
func BuildOrderClause(entityType EntityType, sort, order string) (clause.OrderByColumn, string, error) {
	// Default to created_at if no sort field is provided
	if sort == "" {
		sort = "created_at"
	}

	entityConfig, exists := EntitySortConfig[entityType]
	if !exists {
		return clause.OrderByColumn{}, "", fmt.Errorf("unsupported entity type: %s", entityType)
	}

	config, exists := entityConfig[sort]
	if !exists {
		return clause.OrderByColumn{}, "", fmt.Errorf("invalid sort field: %s", sort)
	}

	sortOrder := SortOrder(strings.ToLower(order))
	if !sortOrder.IsValid() {
		sortOrder = SortOrderAsc
	}

	if config.IsRelation {
		// Built only from constants, so no request text reaches the raw SQL
		direction := " ASC"
		if sortOrder == SortOrderDesc {
			direction = " DESC"
		}
		return clause.OrderByColumn{}, config.SQLFragment + direction, nil
	}

	// Safe structured clause for direct fields
	return clause.OrderByColumn{
		Column: clause.Column{Name: config.SQLFragment},
		Desc:   sortOrder == SortOrderDesc,
	}, "", nil
}
