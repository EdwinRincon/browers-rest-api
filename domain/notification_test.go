package domain

import (
	"strings"
	"testing"
)

func TestPushSubscriptionOnlyReachesPushServices(t *testing.T) {
	for endpoint, want := range map[string]bool{
		"https://fcm.googleapis.com/fcm/send/abc":               true,
		"https://updates.push.services.mozilla.com/wpush/v2/ab": true,
		"https://web.push.apple.com/abc":                        true,
		"https://db5p.notify.windows.com/w/?token=abc":          true,

		"http://fcm.googleapis.com/abc":                           false,
		"https://fcm.googleapis.com:8443/abc":                     false,
		"https://fcm.googleapis.com@127.0.0.1/abc":                false,
		"https://user@fcm.googleapis.com/abc":                     false,
		"https://fcm.googleapis.com.example.com/abc":              false,
		"https://evilnotify.windows.com/abc":                      false,
		"https://169.254.169.254/latest/meta-data":                false,
		"https://localhost/abc":                                   false,
		"":                                                        false,
		"https://web.push.apple.com/" + strings.Repeat("a", 1000): false,
	} {
		subscription := PushSubscription{Endpoint: endpoint, P256dh: strings.Repeat("A", 87), Auth: strings.Repeat("A", 22)}
		if got := subscription.IsValid(); got != want {
			t.Errorf("%.60s: valid = %t, want %t", endpoint, got, want)
		}
	}
	short := PushSubscription{Endpoint: "https://web.push.apple.com/a", P256dh: "AAAA", Auth: strings.Repeat("A", 22)}
	if short.IsValid() {
		t.Error("a short key was accepted")
	}
}
