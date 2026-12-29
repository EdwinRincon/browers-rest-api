package service

import (
	"context"
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/EdwinRincon/browersfc-api/domain"
)

type chatFeedStore struct {
	domain.ChatFeed
	changes []domain.ChatChange
	ended   bool
}

func (f *chatFeedStore) Publish(_ uint64, change domain.ChatChange) {
	f.changes = append(f.changes, change)
}
func (f *chatFeedStore) Follow(uint64) (<-chan domain.ChatChange, func()) { return nil, func() {} }
func (f *chatFeedStore) End(uint64)                                       { f.ended = true }

func newChatTest() (*ChatDomainService, *onAir, *chatFeedStore) {
	match, feed := &onAir{status: "in_progress"}, &chatFeedStore{}
	return NewChatDomainService(match, feed), match, feed
}

func readAll(t *testing.T, chat *ChatDomainService) string {
	t.Helper()
	current, _, _, err := chat.Follow(context.Background(), 1)
	if err != nil || !current.Reset {
		t.Fatalf("follow = %+v, %v", current, err)
	}
	all := ""
	for _, message := range current.Messages {
		all += fmt.Sprintf("%d %s: %s|", message.ID, message.Nickname, message.Text)
	}
	return all
}

func TestChatRejectsWhatItMust(t *testing.T) {
	chat, match, _ := newChatTest()
	ctx := context.Background()
	for text, want := range map[string]error{"hola": nil, "  ": domain.ErrInvalidData} {
		wantError(t, "text "+text, chat.Post(ctx, 1, "a", "Ana", text), want)
	}
	for _, name := range []string{"Admin", "A-d-m-i-n 7", "Browers FC", "MODERADORA"} {
		wantError(t, name, chat.Post(ctx, 1, "b", name, "hola"), domain.ErrNicknameReserved)
	}
	wantError(t, "missing match", chat.Post(ctx, 2, "a", "Ana", "hola"), domain.ErrRecordNotFound)

	match.status = "completed"
	chat = NewChatDomainService(match, &chatFeedStore{})
	wantError(t, "match over", chat.Post(ctx, 1, "a", "Ana", "hola"), domain.ErrMatchNotOnAir)
	_, _, _, err := chat.Follow(ctx, 1)
	wantError(t, "read a match over", err, domain.ErrMatchNotOnAir)
}

func TestChatLimits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		chat, _, _ := newChatTest()
		ctx := context.Background()
		post := func(author string) error { return chat.Post(ctx, 1, author, "Ana", "hola") }

		for range authorLimit.messages {
			wantError(t, "within the limit", post("a"), nil)
		}
		wantError(t, "too many", post("a"), domain.ErrChatTooFast)
		wantError(t, "somebody else", post("b"), nil)
		time.Sleep(authorLimit.within)
		wantError(t, "after waiting", post("a"), nil)

		wantError(t, "slow", chat.SetMode(ctx, 1, domain.ChatSlow), nil)
		wantError(t, "too soon in slow mode", post("a"), domain.ErrChatTooFast)
		time.Sleep(slowLimit.within)
		wantError(t, "after the slow wait", post("a"), nil)

		wantError(t, "close", chat.SetMode(ctx, 1, domain.ChatClosed), nil)
		wantError(t, "closed", post("c"), domain.ErrChatClosed)
		wantError(t, "unknown mode", chat.SetMode(ctx, 1, "loud"), domain.ErrInvalidData)

		wantError(t, "open", chat.SetMode(ctx, 1, domain.ChatOpen), nil)
		time.Sleep(roomLimit.within)
		for i := range roomLimit.messages {
			wantError(t, "within the limit of the room", post(fmt.Sprint("many", i)), nil)
		}
		wantError(t, "too many in the room", post("d"), domain.ErrChatTooFast)

		time.Sleep(time.Minute)
		chat.Sweep(ctx)
		if remembered := len(chat.rooms[1].sent); remembered != 0 {
			t.Errorf("%d authors in memory after a minute", remembered)
		}
	})
}

func TestChatModeration(t *testing.T) {
	chat, match, feed := newChatTest()
	ctx := context.Background()
	for _, m := range [][2]string{{"a", "uno"}, {"b", "dos"}, {"b", "tres"}, {"c", "cuatro"}} {
		wantError(t, m[1], chat.Post(ctx, 1, m[0], "N", m[1]), nil)
	}
	wantError(t, "delete", chat.Delete(1, 1), nil)
	wantError(t, "delete it again", chat.Delete(1, 1), domain.ErrRecordNotFound)
	wantError(t, "mute", chat.Mute(1, 3), nil)
	if got := readAll(t, chat); got != "4 N: cuatro|" {
		t.Errorf("messages = %s", got)
	}
	if last := feed.changes[len(feed.changes)-1]; fmt.Sprint(last.Deleted) != "[2 3]" {
		t.Errorf("deleted = %v", last.Deleted)
	}
	wantError(t, "write while muted", chat.Post(ctx, 1, "b", "Otro", "hola"), domain.ErrChatMuted)
	wantError(t, "unmute", chat.UnmuteAll(ctx, 1), nil)
	wantError(t, "write again", chat.Post(ctx, 1, "b", "N", "cinco"), nil)

	chat.Sweep(ctx)
	if feed.ended {
		t.Error("the chat ended during the match")
	}
	match.status = "completed"
	chat.Sweep(ctx)
	if !feed.ended || len(chat.rooms) != 0 {
		t.Error("the messages stay after the match")
	}
}

func TestChatKeepsTheLastMessages(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		chat, _, _ := newChatTest()
		for i := range domain.ChatHistory + 5 {
			time.Sleep(time.Second)
			if err := chat.Post(context.Background(), 1, fmt.Sprint(i), "N", "hola"); err != nil {
				t.Fatal(err)
			}
		}
		if messages := chat.rooms[1].messages; len(messages) != domain.ChatHistory || messages[0].ID != 6 {
			t.Errorf("%d messages from %d", len(messages), messages[0].ID)
		}
	})
}
