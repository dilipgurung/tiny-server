package livereload

import "testing"

func TestHub(t *testing.T) {
	hub := NewHub()

	// Test addClient
	ch := make(chan string, 1)
	hub.addClient(ch)
	if len(hub.clients) != 1 {
		t.Errorf("Expected 1 client, got %d", len(hub.clients))
	}

	// Test Broadcast delivers message
	hub.Broadcast("reload")
	if msg := <-ch; msg != "reload" {
		t.Errorf("Expected 'reload', got %q", msg)
	}

	// Test removeClient
	hub.removeClient(ch)
	if len(hub.clients) != 0 {
		t.Errorf("Expected 0 clients, got %d", len(hub.clients))
	}
}

// TestHubVersion verifies the version contract clients rely on to detect a
// reload they missed while disconnected.
func TestHubVersion(t *testing.T) {
	hub := NewHub()

	v1 := hub.addClient(make(chan string, 1))
	if v1 == "" {
		t.Fatal("empty version")
	}
	if v := hub.addClient(make(chan string, 1)); v != v1 {
		t.Errorf("version changed without a broadcast: %q -> %q", v1, v)
	}

	hub.Broadcast("reload")
	v2 := hub.addClient(make(chan string, 1))
	if v2 == v1 {
		t.Errorf("version unchanged after broadcast: %q", v2)
	}

	if v := NewHub().addClient(make(chan string, 1)); v == v1 {
		t.Errorf("a new hub reused version %q", v)
	}
}
