package ipc

import (
	"bufio"
	"encoding/json"
	"net"
	"testing"
	"time"
)

// Close used to close the notifications channel while readLoop could still
// send on it, which panics. Closing mid-stream must be safe and must end the
// notifications channel.
func TestCloseWhileNotificationsStream(t *testing.T) {
	for i := 0; i < 50; i++ {
		server, clientConn := net.Pipe()
		c := &Client{
			conn:          clientConn,
			encoder:       json.NewEncoder(clientConn),
			scanner:       bufio.NewScanner(clientConn),
			pending:       make(map[int]chan *Response),
			notifications: make(chan *Notification, 100),
		}
		go c.readLoop()

		done := make(chan struct{})
		go func() {
			defer close(done)
			line := []byte(`{"jsonrpc":"2.0","method":"log_entry","params":{}}` + "\n")
			for {
				if _, err := server.Write(line); err != nil {
					return
				}
			}
		}()

		// Drain a few so readLoop is actively sending when Close runs.
		for j := 0; j < 3; j++ {
			select {
			case <-c.Notifications():
			case <-time.After(time.Second):
				t.Fatalf("iteration %d: no notification received", i)
			}
		}

		if err := c.Close(); err != nil {
			t.Fatalf("iteration %d: Close: %v", i, err)
		}

		// Channel must end once readLoop exits.
		timeout := time.After(2 * time.Second)
	drain:
		for {
			select {
			case _, ok := <-c.Notifications():
				if !ok {
					break drain
				}
			case <-timeout:
				t.Fatalf("iteration %d: notifications channel never closed", i)
			}
		}

		server.Close()
		<-done
	}
}
