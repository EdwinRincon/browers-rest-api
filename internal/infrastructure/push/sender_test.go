package push

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/EdwinRincon/browersfc-api/domain"
)

func TestSend(t *testing.T) {
	status := http.StatusCreated
	var request *http.Request
	var body []byte
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		request = r
		body, _ = io.ReadAll(r.Body)
		w.Header().Set("Location", "/elsewhere")
		w.WriteHeader(status)
	}))
	defer service.Close()

	sender, err := NewSender(bytes.Repeat([]byte{7}, 32), "https://club.example.com")
	if err != nil {
		t.Fatal(err)
	}
	browserKey, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	subscription := domain.PushSubscription{
		Endpoint: service.URL + "/browser",
		P256dh:   base64.RawURLEncoding.EncodeToString(browserKey.PublicKey().Bytes()),
		Auth:     base64.RawURLEncoding.EncodeToString(make([]byte, 16)),
	}
	send := func() error {
		return sender.Send(context.Background(), subscription, domain.Notice{Kind: domain.NoticeGoal, HomeTeam: "Browers"})
	}

	if err := send(); err != nil {
		t.Fatal(err)
	}
	if auth := request.Header.Get("Authorization"); !strings.HasPrefix(auth, "vapid ") || !strings.HasSuffix(auth, "k="+sender.PublicKey()) {
		t.Errorf("Authorization = %q", auth)
	}
	if len(body) == 0 || bytes.Contains(body, []byte("Browers")) {
		t.Error("the notification is empty or not encrypted")
	}

	status = http.StatusGone
	if err := send(); !errors.Is(err, domain.ErrSubscriptionGone) {
		t.Errorf("a cancelled subscription: %v", err)
	}
	status = http.StatusTemporaryRedirect
	if err := send(); err == nil || request.URL.Path != "/browser" {
		t.Errorf("a redirect was followed to %s, error %v", request.URL.Path, err)
	}
	service.Close()
	if err := send(); err == nil || strings.Contains(err.Error(), "browser") {
		t.Errorf("error = %v, want one without the address of the browser", err)
	}
}

func TestNewSenderRejectsInvalidKeys(t *testing.T) {
	if _, err := NewSender(make([]byte, 32), "https://club.example.com"); err == nil {
		t.Error("a key of zeros was accepted")
	}
}
