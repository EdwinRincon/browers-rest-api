package live

import (
	"testing"

	"github.com/EdwinRincon/browersfc-api/domain"
)

func score(matchID uint64, goals uint8) domain.LiveMatch {
	return domain.LiveMatch{Match: &domain.Match{ID: matchID, HomeGoals: goals}}
}

func TestSlowFollowerGetsTheLastChange(t *testing.T) {
	hub := NewHub()
	changes, stop := hub.Follow(1)
	for goals := range uint8(5) {
		hub.Publish(score(1, goals))
	}
	hub.Publish(score(2, 9)) // Another match

	if live := <-changes; live.Match.HomeGoals != 4 {
		t.Errorf("goals = %d, want the last score", live.Match.HomeGoals)
	}
	stop()
	hub.Publish(score(1, 5))
	if len(changes) != 0 || len(hub.followers) != 0 {
		t.Error("a follower who left still takes memory")
	}
}

func TestCloseEndsTheConnections(t *testing.T) {
	hub := NewHub()
	before, stop := hub.Follow(1)
	hub.Close()
	after, _ := hub.Follow(1)
	for _, changes := range []<-chan domain.LiveMatch{before, after} {
		if _, open := <-changes; open {
			t.Error("the connection is still open")
		}
	}
	stop()
	hub.Publish(score(1, 1))
}
