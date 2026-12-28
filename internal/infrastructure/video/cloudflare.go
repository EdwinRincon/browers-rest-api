// Package video delivers the cameras with the Cloudflare Realtime SFU.
package video

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/EdwinRincon/browersfc-api/domain"
)

const (
	requestTimeout   = 5 * time.Second
	maxResponseBytes = 1 << 20

	// Names of the tracks inside the session of each camera.
	videoName = "video"
	audioName = "audio"

	local  = "local"
	remote = "remote"
)

// baseURL is a variable so that the tests can use another server.
var baseURL = "https://rtc.live.cloudflare.com/v1"

// errGone means that the session or the track no longer exists.
var errGone = errors.New("the connection no longer exists")

// Cloudflare implements domain.VideoServer.
type Cloudflare struct {
	client *http.Client
	appURL string
	secret string
}

func NewCloudflare(appID, secret string) *Cloudflare {
	return &Cloudflare{
		client: &http.Client{Timeout: requestTimeout},
		appURL: baseURL + "/apps/" + url.PathEscape(appID),
		secret: secret,
	}
}

type description struct {
	Type string `json:"type"`
	SDP  string `json:"sdp"`
}

type track struct {
	Location  string `json:"location,omitempty"`
	Mid       string `json:"mid,omitempty"`
	TrackName string `json:"trackName,omitempty"`
	SessionID string `json:"sessionId,omitempty"`
	Status    string `json:"status,omitempty"`
	ErrorCode string `json:"errorCode,omitempty"`
}

type message struct {
	SessionID   string       `json:"sessionId,omitempty"`
	Description *description `json:"sessionDescription,omitempty"`
	Tracks      []track      `json:"tracks,omitempty"`
	Force       bool         `json:"force,omitempty"`
	ErrorCode   string       `json:"errorCode,omitempty"`
}

func (c *Cloudflare) Publish(ctx context.Context, offer, videoTrack, audioTrack string) (domain.VideoConnection, string, error) {
	tracks := []track{{Location: local, Mid: videoTrack, TrackName: videoName}}
	if audioTrack != "" {
		tracks = append(tracks, track{Location: local, Mid: audioTrack, TrackName: audioName})
	}
	session, response, err := c.connect(ctx, message{Description: &description{Type: "offer", SDP: offer}, Tracks: tracks})
	if err != nil {
		return domain.VideoConnection{}, "", err
	}
	return domain.VideoConnection{Session: session, VideoTrack: videoTrack, AudioTrack: audioTrack}, response.Description.SDP, nil
}

func (c *Cloudflare) Watch(ctx context.Context, camera domain.VideoConnection) (domain.VideoConnection, string, error) {
	tracks := []track{{Location: remote, SessionID: camera.Session, TrackName: videoName}}
	if camera.AudioTrack != "" {
		tracks = append(tracks, track{Location: remote, SessionID: camera.Session, TrackName: audioName})
	}
	session, response, err := c.connect(ctx, message{Tracks: tracks})
	if err != nil {
		return domain.VideoConnection{}, "", err
	}
	viewer := domain.VideoConnection{Session: session}
	for _, track := range response.Tracks {
		if track.TrackName == audioName {
			viewer.AudioTrack = track.Mid
		} else {
			viewer.VideoTrack = track.Mid
		}
	}
	return viewer, response.Description.SDP, nil
}

// connect creates a session with some tracks. The video must work, but a camera can go on
// without its sound.
func (c *Cloudflare) connect(ctx context.Context, tracks message) (string, *message, error) {
	created, err := c.do(ctx, http.MethodPost, "/sessions/new", nil)
	if err != nil {
		return "", nil, unavailable(err)
	}
	if created.SessionID == "" {
		return "", nil, unavailable(errors.New("there is no session"))
	}
	response, err := c.do(ctx, http.MethodPost, sessionPath(created.SessionID)+"/tracks/new", &tracks)
	if err != nil {
		return "", nil, unavailable(err)
	}
	hasVideo := slices.ContainsFunc(response.Tracks, func(t track) bool {
		return t.TrackName == videoName && t.ErrorCode == ""
	})
	if !hasVideo {
		return "", nil, unavailable(errors.New("the video track failed"))
	}
	if response.Description == nil {
		return "", nil, unavailable(errors.New("there is no session description"))
	}
	return created.SessionID, response, nil
}

func (c *Cloudflare) Answer(ctx context.Context, viewer domain.VideoConnection, answer string) error {
	body := message{Description: &description{Type: "answer", SDP: answer}}
	_, err := c.do(ctx, http.MethodPut, sessionPath(viewer.Session)+"/renegotiate", &body)
	return unavailable(err)
}

// Close forces the end of the tracks, which needs nothing from the other side.
func (c *Cloudflare) Close(ctx context.Context, connection domain.VideoConnection) error {
	body := message{Force: true}
	for _, mid := range []string{connection.VideoTrack, connection.AudioTrack} {
		if mid != "" {
			body.Tracks = append(body.Tracks, track{Mid: mid})
		}
	}
	response, err := c.do(ctx, http.MethodPut, sessionPath(connection.Session)+"/tracks/close", &body)
	if errors.Is(err, errGone) {
		return nil
	}
	if err != nil {
		return unavailable(err)
	}
	for _, track := range response.Tracks {
		// The other error is that the track was already closed
		if track.ErrorCode == "internal_error" {
			return unavailable(errors.New("a track did not close"))
		}
	}
	return nil
}

func (c *Cloudflare) IsReceiving(ctx context.Context, camera domain.VideoConnection) (bool, error) {
	state, err := c.do(ctx, http.MethodGet, sessionPath(camera.Session), nil)
	if errors.Is(err, errGone) {
		return false, nil
	}
	if err != nil {
		return false, unavailable(err)
	}
	for _, track := range state.Tracks {
		if track.TrackName == videoName && track.Location == local {
			return track.Status != "inactive", nil
		}
	}
	return false, nil
}

func (c *Cloudflare) do(ctx context.Context, method, path string, body *message) (*message, error) {
	var content io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encode the request: %w", err)
		}
		content = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, c.appURL+path, content)
	if err != nil {
		return nil, errors.New("create the request")
	}
	request.Header.Set("Authorization", "Bearer "+c.secret)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := c.client.Do(request)
	if err != nil {
		// The original error contains the address, with the session
		return nil, errors.New("the video server did not answer")
	}
	defer func() { _ = response.Body.Close() }()

	var decoded message
	decodeErr := json.NewDecoder(io.LimitReader(response.Body, maxResponseBytes)).Decode(&decoded)
	switch {
	case response.StatusCode == http.StatusGone, response.StatusCode == http.StatusNotFound:
		return nil, errGone
	case response.StatusCode == http.StatusBadRequest, response.StatusCode == http.StatusNotAcceptable:
		return nil, fmt.Errorf("%w: %s", domain.ErrInvalidData, decoded.ErrorCode)
	case response.StatusCode >= http.StatusMultipleChoices:
		return nil, fmt.Errorf("the video server answered %d: %s", response.StatusCode, decoded.ErrorCode)
	case decodeErr != nil:
		return nil, errors.New("the answer of the video server is not valid")
	case decoded.ErrorCode != "":
		return nil, fmt.Errorf("the video server failed: %s", decoded.ErrorCode)
	}
	return &decoded, nil
}

func sessionPath(session string) string { return "/sessions/" + url.PathEscape(session) }

func unavailable(err error) error {
	if err == nil || errors.Is(err, domain.ErrInvalidData) {
		return err
	}
	return fmt.Errorf("%w: %w", domain.ErrVideoUnavailable, err)
}
