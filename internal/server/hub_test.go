package server

import (
	"testing"
	"time"
)

func TestHub_Broadcast(t *testing.T) {
	h := NewHub()
	defer h.Close()

	a := h.Subscribe()
	b := h.Subscribe()

	h.Broadcast(Event{Name: "changed", Data: map[string]string{"path": "/x"}})

	for _, ch := range []chan Event{a, b} {
		select {
		case ev := <-ch:
			if ev.Name != "changed" {
				t.Errorf("unexpected event name: %q", ev.Name)
			}
		case <-time.After(time.Second):
			t.Fatal("subscriber did not receive event in time")
		}
	}
}

func TestHub_Unsubscribe(t *testing.T) {
	h := NewHub()
	defer h.Close()

	ch := h.Subscribe()
	h.Unsubscribe(ch)
	if _, ok := <-ch; ok {
		t.Error("expected channel to be closed after unsubscribe")
	}
}

func TestHub_Close(t *testing.T) {
	h := NewHub()
	ch := h.Subscribe()
	h.Close()
	if _, ok := <-ch; ok {
		t.Error("expected channel to be closed after Hub.Close")
	}
	ch2 := h.Subscribe()
	if _, ok := <-ch2; ok {
		t.Error("expected post-close subscribe to be a closed channel")
	}

	t.Run("later broadcasts and unsubscribes are harmless", func(t *testing.T) {
		h := NewHub()
		ch := h.Subscribe()
		h.Close()
		h.Broadcast(Event{Name: "changed"})
		h.Unsubscribe(ch)
		h.Close()
	})
}

func TestHub_Subscribe(t *testing.T) {
	t.Run("keeps 16 events for a slow subscriber", func(t *testing.T) {
		h := NewHub()
		ch := h.Subscribe()
		for range 17 {
			h.Broadcast(Event{Name: "changed"})
		}
		h.Close()
		var kept int
		for range ch {
			kept++
		}
		if kept != 16 {
			t.Errorf("kept %d events, want 16", kept)
		}
	})
}
