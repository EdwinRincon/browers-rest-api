package handler

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/EdwinRincon/browersfc-api/domain"
	domainservice "github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/live"
)

type noGoals struct{ domain.LiveMatchRepository }

func (noGoals) GetGoals(context.Context, uint64) ([]domain.Goal, error) { return nil, nil }

type noCameras struct{ domain.BroadcastRepository }

func (noCameras) GetOpenBroadcasts(context.Context, *uint64) ([]domain.Broadcast, error) {
	return nil, nil
}

// The server closes slow requests, but a match lasts longer than its timeouts.
func TestStreamOutlivesTheTimeoutsOfTheServer(t *testing.T) {
	const timeout = 200 * time.Millisecond
	matches := &fakeMatches{stored: domain.Match{ID: 7, Status: "in_progress", HomeGoals: 1}}
	hub := live.NewHub()
	service := domainservice.NewLiveMatchDomainService(matches, noGoals{}, noCameras{}, hub, domainservice.NewNotificationDomainService(nil, nil))

	router := gin.New()
	router.GET("/matches/:id/live", NewLiveMatchHandler(service).Stream)
	server := httptest.NewUnstartedServer(router)
	server.Config.ReadTimeout, server.Config.WriteTimeout = timeout, timeout
	server.Start()
	defer server.Close()

	response, err := http.Get(server.URL + "/matches/7/live")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if got := response.Header.Get("Content-Type"); got != "text/event-stream" {
		t.Errorf("Content-Type = %q", got)
	}
	reader := bufio.NewReader(response.Body)
	next := func() string {
		t.Helper()
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		_, _ = reader.ReadString('\n')
		return line
	}

	if first := next(); !strings.Contains(first, `"home_goals":1,"away_goals":0,"goals":[],"cameras":[]`) {
		t.Errorf("first event = %s", first)
	}
	time.Sleep(3 * timeout)
	matches.stored.AwayGoals = 1
	service.Publish(context.Background(), 7)
	if second := next(); !strings.Contains(second, `"away_goals":1`) {
		t.Errorf("second event = %s", second)
	}
	hub.Close()
	if _, err := reader.ReadString('\n'); err == nil {
		t.Error("the connection stays open when the server stops")
	}
}
