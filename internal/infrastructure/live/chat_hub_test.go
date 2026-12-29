package live

import (
	"testing"

	"github.com/EdwinRincon/browersfc-api/domain"
)

func drain(changes <-chan domain.ChatChange) (count int, open bool) {
	for {
		select {
		case _, open := <-changes:
			if !open {
				return count, false
			}
			count++
		default:
			return count, true
		}
	}
}

func TestChatReaders(t *testing.T) {
	hub := NewChatHub()
	slow, stopSlow := hub.Follow(1)
	other, stopOther := hub.Follow(2)
	for range pendingChanges + 1 {
		hub.Publish(1, domain.ChatChange{})
	}
	if count, open := drain(slow); count != pendingChanges || open {
		t.Errorf("a slow reader got %d changes, and open = %v", count, open)
	}
	stopSlow() // Closing it twice would panic

	hub.Publish(2, domain.ChatChange{})
	if count, open := drain(other); count != 1 || !open {
		t.Errorf("another match got %d changes, and open = %v", count, open)
	}
	hub.End(2)
	if _, open := drain(other); open {
		t.Error("the reader stays after the end")
	}
	stopOther()

	last, _ := hub.Follow(3)
	hub.Close()
	after, _ := hub.Follow(3)
	for _, changes := range []<-chan domain.ChatChange{last, after} {
		if _, open := drain(changes); open {
			t.Error("the connection stays open when the server stops")
		}
	}
	if len(hub.readers) != 0 {
		t.Error("the readers who left still take memory")
	}
}
