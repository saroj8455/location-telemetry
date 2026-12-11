package hub

import (
	"io"
	"log/slog"
	"testing"
	"time"
)

// These tests drive the hub through its public API without real sockets:
// they register Client values directly and read from their send channels.

func newTestHub(t *testing.T) *Hub {
	h := New(slog.New(slog.NewTextHandler(io.Discard, nil)))
	go h.Run()
	t.Cleanup(h.Stop)
	return h
}

func addClient(h *Hub, name string) *Client {
	c := NewClient(h, nil, nil, name, name)
	h.register <- c
	return c
}

func recv(t *testing.T, c *Client) []byte {
	t.Helper()
	select {
	case m := <-c.send:
		return m
	case <-time.After(time.Second):
		t.Fatalf("%s: expected a message", c.Username)
		return nil
	}
}

func expectNothing(t *testing.T, c *Client) {
	t.Helper()
	select {
	case m := <-c.send:
		t.Fatalf("%s: unexpected message %s", c.Username, m)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestRoomBroadcastOnlyReachesMembers(t *testing.T) {
	h := newTestHub(t)
	alice, bob, carol := addClient(h, "alice"), addClient(h, "bob"), addClient(h, "carol")
	h.Join(alice, "general")
	h.Join(bob, "general")
	h.Join(carol, "random")

	h.BroadcastToRoom("general", []byte("hi"))
	if string(recv(t, alice)) != "hi" || string(recv(t, bob)) != "hi" {
		t.Fatal("members should receive the room message")
	}
	expectNothing(t, carol)

	h.Leave(bob, "general")
	h.BroadcastToRoom("general", []byte("again"))
	recv(t, alice)
	expectNothing(t, bob)
}

func TestWatchersAndDirectSend(t *testing.T) {
	h := newTestHub(t)
	watcher, other := addClient(h, "watcher"), addClient(h, "other")
	h.Watch(watcher, true)

	h.BroadcastToWatchers([]byte("loc"))
	recv(t, watcher)
	expectNothing(t, other)

	h.SendTo(other, []byte("direct"))
	if string(recv(t, other)) != "direct" {
		t.Fatal("direct message lost")
	}
}

func TestUnregisterClosesSendAndUpdatesCount(t *testing.T) {
	h := newTestHub(t)
	c := addClient(h, "x")
	h.Join(c, "room")
	h.unregister <- c

	if _, ok := <-c.send; ok {
		t.Fatal("send channel should be closed after unregister")
	}
	// A further broadcast to the (now empty) room must not panic.
	h.BroadcastToRoom("room", []byte("after"))
	h.SendTo(c, []byte("ignored"))
	time.Sleep(20 * time.Millisecond)
	if n := h.ClientCount(); n != 0 {
		t.Fatalf("ClientCount = %d, want 0", n)
	}
}

func TestConcurrentBroadcastIsRaceFree(t *testing.T) {
	h := newTestHub(t)
	c := addClient(h, "c")
	h.Join(c, "r")
	done := make(chan struct{})
	go func() { // drain
		for i := 0; i < 50; i++ {
			<-c.send
		}
		close(done)
	}()
	for i := 0; i < 50; i++ {
		go h.BroadcastToRoom("r", []byte("x"))
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("not all broadcasts delivered")
	}
}
