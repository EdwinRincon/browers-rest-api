package video

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/EdwinRincon/browersfc-api/domain"
)

// newTestServer answers each request, named by its method and path, with a status and a body.
func newTestServer(t *testing.T, answers map[string]string) (*Cloudflare, *[]string) {
	t.Helper()
	var bodies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("Authorization = %q", got)
		}
		body, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(body))
		answer, found := answers[r.Method+" "+strings.TrimPrefix(r.URL.Path, "/apps/app")]
		if !found {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		var status int
		var content string
		if _, err := fmt.Sscanf(answer, "%d", &status); err != nil {
			t.Error(err)
		}
		_, content, _ = strings.Cut(answer, " ")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, content)
	}))
	previous := baseURL
	baseURL = server.URL
	t.Cleanup(func() { server.Close(); baseURL = previous })
	return NewCloudflare("app", "secret"), &bodies
}

func TestPublishAndWatch(t *testing.T) {
	server, bodies := newTestServer(t, map[string]string{
		"POST /sessions/new": `201 {"sessionId":"s1"}`,
		"POST /sessions/s1/tracks/new": `200 {"sessionDescription":{"type":"offer","sdp":"v=0"},
			"tracks":[{"trackName":"audio","mid":"5"},{"trackName":"video","mid":"4"}]}`,
	})
	camera, sdp, err := server.Publish(context.Background(), "the offer", "0", "1")
	if want := (domain.VideoConnection{Session: "s1", VideoTrack: "0", AudioTrack: "1"}); err != nil || camera != want || sdp != "v=0" {
		t.Errorf("publish = %+v, %q, %v", camera, sdp, err)
	}
	if want := `{"sessionDescription":{"type":"offer","sdp":"the offer"},"tracks":[{"location":"local","mid":"0","trackName":"video"},{"location":"local","mid":"1","trackName":"audio"}]}`; (*bodies)[1] != want {
		t.Errorf("publish sent %s", (*bodies)[1])
	}

	viewer, _, err := server.Watch(context.Background(), domain.VideoConnection{Session: "camera", VideoTrack: "0"})
	if want := (domain.VideoConnection{Session: "s1", VideoTrack: "4", AudioTrack: "5"}); err != nil || viewer != want {
		t.Errorf("watch = %+v, %v", viewer, err)
	}
	if want := `{"tracks":[{"location":"remote","trackName":"video","sessionId":"camera"}]}`; (*bodies)[3] != want {
		t.Errorf("watch sent %s", (*bodies)[3])
	}
}

func TestACameraWithoutSoundStillShows(t *testing.T) {
	server, _ := newTestServer(t, map[string]string{
		"POST /sessions/new": `201 {"sessionId":"s1"}`,
		"POST /sessions/s1/tracks/new": `200 {"sessionDescription":{"type":"offer","sdp":"v=0"},
			"tracks":[{"trackName":"video","mid":"0"},{"trackName":"audio","errorCode":"not_found_track"}]}`,
	})
	viewer, _, err := server.Watch(context.Background(), domain.VideoConnection{Session: "camera", VideoTrack: "0", AudioTrack: "1"})
	if want := (domain.VideoConnection{Session: "s1", VideoTrack: "0"}); err != nil || viewer != want {
		t.Errorf("watch = %+v, %v", viewer, err)
	}
}

func TestErrorsOfTheVideoServer(t *testing.T) {
	for answer, want := range map[string]error{
		`400 {"errorCode":"invalid_sdp"}`: domain.ErrInvalidData,
		`503 {}`:                          domain.ErrVideoUnavailable,
		`200 not json`:                    domain.ErrVideoUnavailable,
		`200 {"tracks":[{"errorCode":"not_found_track"}]}`: domain.ErrVideoUnavailable,
		`200 {}`: domain.ErrVideoUnavailable,
	} {
		server, _ := newTestServer(t, map[string]string{
			"POST /sessions/new": `201 {"sessionId":"s1"}`, "POST /sessions/s1/tracks/new": answer,
		})
		_, _, err := server.Publish(context.Background(), "offer", "0", "")
		if !errors.Is(err, want) || strings.Contains(err.Error(), "secret") {
			t.Errorf("%s: %v, want %v", answer, err, want)
		}
	}
}

func TestCloseIsForcedAndRepeatable(t *testing.T) {
	const path = "PUT /sessions/s1/tracks/close"
	connection := domain.VideoConnection{Session: "s1", VideoTrack: "0", AudioTrack: "1"}
	for answer, fails := range map[string]bool{
		`200 {"tracks":[{"mid":"0"},{"mid":"1"}]}`:                     false,
		`200 {"tracks":[{"mid":"0","errorCode":"close_track_error"}]}`: false,
		`410 {"errorCode":"session_error"}`:                            false,
		`200 {"tracks":[{"mid":"0","errorCode":"internal_error"}]}`:    true,
		`500 {}`: true,
	} {
		server, bodies := newTestServer(t, map[string]string{path: answer})
		if err := server.Close(context.Background(), connection); (err != nil) != fails {
			t.Errorf("%s: %v", answer, err)
		}
		if want := `{"tracks":[{"mid":"0"},{"mid":"1"}],"force":true}`; (*bodies)[0] != want {
			t.Errorf("sent %s", (*bodies)[0])
		}
	}
}

func TestIsReceiving(t *testing.T) {
	for answer, want := range map[string]bool{
		`200 {"tracks":[{"location":"local","trackName":"video","status":"active"}]}`:   true,
		`200 {"tracks":[{"location":"local","trackName":"video","status":"inactive"}]}`: false,
		`200 {"tracks":[]}`:                 false,
		`410 {"errorCode":"session_error"}`: false,
	} {
		server, _ := newTestServer(t, map[string]string{"GET /sessions/s1": answer})
		if got, err := server.IsReceiving(context.Background(), domain.VideoConnection{Session: "s1"}); err != nil || got != want {
			t.Errorf("%s: %v, %v", answer, got, err)
		}
	}
	server, _ := newTestServer(t, map[string]string{"GET /sessions/s1": "503 {}"})
	if _, err := server.IsReceiving(context.Background(), domain.VideoConnection{Session: "s1"}); err == nil {
		t.Error("a failure of the server looks like a camera without signal")
	}
}
