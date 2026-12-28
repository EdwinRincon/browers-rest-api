package service

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/EdwinRincon/browersfc-api/domain"
)

// publishTimeout limits the work that follows a change which is already saved.
const publishTimeout = 5 * time.Second

// LiveMatchDomainService runs a match of the club while it is played, and tells its followers.
type LiveMatchDomainService struct {
	matches       domain.MatchRepository
	live          domain.LiveMatchRepository
	broadcasts    domain.BroadcastRepository
	feed          domain.LiveFeed
	notifications *NotificationDomainService

	// publishing makes the last state sent to the feed the last one saved
	publishing sync.Mutex
}

func NewLiveMatchDomainService(matches domain.MatchRepository, live domain.LiveMatchRepository, broadcasts domain.BroadcastRepository, feed domain.LiveFeed, notifications *NotificationDomainService) *LiveMatchDomainService {
	return &LiveMatchDomainService{matches: matches, live: live, broadcasts: broadcasts, feed: feed, notifications: notifications}
}

// Current returns the state of any match.
func (s *LiveMatchDomainService) Current(ctx context.Context, matchID uint64) (*domain.LiveMatch, error) {
	match, err := s.matches.GetMatchByID(ctx, matchID)
	if err != nil {
		return nil, err
	}
	if match == nil {
		return nil, domain.ErrRecordNotFound
	}
	goals, err := s.live.GetGoals(ctx, matchID)
	if err != nil {
		return nil, err
	}
	cameras, err := s.broadcasts.GetOpenBroadcasts(ctx, &matchID)
	if err != nil {
		return nil, err
	}
	return &domain.LiveMatch{Match: match, Goals: goals, Cameras: cameras}, nil
}

// Follow returns the changes of a match from now on. See domain.LiveFeed.
func (s *LiveMatchDomainService) Follow(matchID uint64) (<-chan domain.LiveMatch, func()) {
	return s.feed.Follow(matchID)
}

func (s *LiveMatchDomainService) Start(ctx context.Context, matchID uint64) error {
	if _, err := s.clubMatch(ctx, matchID); err != nil {
		return err
	}
	if err := s.live.StartMatch(ctx, matchID); err != nil {
		return err
	}
	s.announce(ctx, matchID, domain.NoticeStart)
	return nil
}

func (s *LiveMatchDomainService) Finish(ctx context.Context, matchID uint64) error {
	if _, err := s.clubMatch(ctx, matchID); err != nil {
		return err
	}
	if err := s.live.FinishMatch(ctx, matchID); err != nil {
		return err
	}
	s.announce(ctx, matchID, domain.NoticeEnd)
	return nil
}

// AddGoal notes a goal after the last one that the administrator has seen, zero if none. Only
// the goals of the club can have a scorer, from its lineup.
func (s *LiveMatchDomainService) AddGoal(ctx context.Context, matchID, teamID uint64, playerID *uint64, lastGoalID uint64) error {
	match, err := s.clubMatch(ctx, matchID)
	if err != nil {
		return err
	}
	if !match.HasTeam(teamID) || playerID != nil && teamID != match.ClubID() {
		return domain.ErrInvalidData
	}
	goal := &domain.Goal{MatchID: matchID, TeamID: teamID, PlayerID: playerID, ScoredAt: time.Now()}
	if err := s.live.AddGoal(ctx, goal, lastGoalID); err != nil {
		return err
	}
	s.announce(ctx, matchID, domain.NoticeGoal)
	return nil
}

// UndoGoal removes the last goal, which must be the given one.
func (s *LiveMatchDomainService) UndoGoal(ctx context.Context, matchID, goalID uint64) error {
	if _, err := s.clubMatch(ctx, matchID); err != nil {
		return err
	}
	if err := s.live.UndoGoal(ctx, matchID, goalID); err != nil {
		return err
	}
	s.announce(ctx, matchID, domain.NoticeCorrection)
	return nil
}

// Publish sends the state of a match to its followers. The change that caused it is already
// saved, so a failure is only logged: an error would make the user repeat the change.
func (s *LiveMatchDomainService) Publish(ctx context.Context, matchID uint64) *domain.LiveMatch {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), publishTimeout)
	defer cancel()

	s.publishing.Lock()
	defer s.publishing.Unlock()
	live, err := s.Current(ctx, matchID)
	if err != nil {
		slog.Error("Failed to publish a match", "match_id", matchID, "error", err)
		return nil
	}
	s.feed.Publish(*live)
	return live
}

// announce publishes the match and notifies the browsers that asked for it.
func (s *LiveMatchDomainService) announce(ctx context.Context, matchID uint64, kind domain.NoticeKind) {
	live := s.Publish(ctx, matchID)
	if live == nil {
		return
	}
	match := live.Match
	notice := domain.Notice{
		Kind: kind, MatchID: matchID,
		HomeTeam: match.HomeTeam.FullName, AwayTeam: match.AwayTeam.FullName,
		HomeGoals: match.HomeGoals, AwayGoals: match.AwayGoals,
	}
	if kind == domain.NoticeGoal && len(live.Goals) > 0 {
		if scorer := live.Goals[len(live.Goals)-1].Player; scorer != nil {
			notice.Scorer = scorer.NickName
		}
	}
	s.notifications.Announce(notice)
}

func (s *LiveMatchDomainService) clubMatch(ctx context.Context, matchID uint64) (*domain.Match, error) {
	match, err := s.matches.GetMatchByID(ctx, matchID)
	switch {
	case err != nil:
		return nil, err
	case match == nil:
		return nil, domain.ErrRecordNotFound
	case match.ClubID() == 0:
		return nil, domain.ErrNotClubMatch
	default:
		return match, nil
	}
}
