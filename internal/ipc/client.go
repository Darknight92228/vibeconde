package ipc

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"sync/atomic"

	"github.com/Darknight92228/vibeconde/internal/config"
)

// Client is an IPC client that connects to the daemon.
type Client struct {
	mu            sync.Mutex
	conn          net.Conn
	encoder       *json.Encoder
	scanner       *bufio.Scanner
	nextID        atomic.Int32
	pending       map[int]chan *Response
	pendingMu     sync.Mutex
	notifications chan *Notification
	closed        bool
}

// Connect creates a new client connected to the daemon.
func Connect() (*Client, error) {
	socketPath := config.SocketPath()
	conn, err := net.Dial("unix", socketPath)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to daemon: %w", err)
	}

	c := &Client{
		conn:          conn,
		encoder:       json.NewEncoder(conn),
		scanner:       bufio.NewScanner(conn),
		pending:       make(map[int]chan *Response),
		notifications: make(chan *Notification, 100),
	}

	// Increase scanner buffer
	buf := make([]byte, 0, 64*1024)
	c.scanner.Buffer(buf, 1024*1024)

	// Start reading responses
	go c.readLoop()

	return c, nil
}

// Call makes a synchronous RPC call.
func (c *Client) Call(method string, params interface{}, result interface{}) error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return fmt.Errorf("client is closed")
	}

	id := int(c.nextID.Add(1))

	// Create response channel
	respChan := make(chan *Response, 1)
	c.pendingMu.Lock()
	c.pending[id] = respChan
	c.pendingMu.Unlock()

	// Build and send request
	req, err := NewRequest(id, method, params)
	if err != nil {
		c.mu.Unlock()
		c.pendingMu.Lock()
		delete(c.pending, id)
		c.pendingMu.Unlock()
		return fmt.Errorf("failed to create request: %w", err)
	}

	if err := c.encoder.Encode(req); err != nil {
		c.mu.Unlock()
		c.pendingMu.Lock()
		delete(c.pending, id)
		c.pendingMu.Unlock()
		return fmt.Errorf("failed to send request: %w", err)
	}
	c.mu.Unlock()

	// Wait for response
	resp, ok := <-respChan
	if !ok || resp == nil {
		return fmt.Errorf("connection closed")
	}

	if resp.Error != nil {
		return fmt.Errorf("RPC error %d: %s", resp.Error.Code, resp.Error.Message)
	}

	if result != nil && resp.Result != nil {
		if err := json.Unmarshal(resp.Result, result); err != nil {
			return fmt.Errorf("failed to unmarshal result: %w", err)
		}
	}

	return nil
}

// Notifications returns a channel of push notifications.
func (c *Client) Notifications() <-chan *Notification {
	return c.notifications
}

// Close closes the client connection.
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil
	}

	c.closed = true
	close(c.notifications)
	return c.conn.Close()
}

func (c *Client) readLoop() {
	for c.scanner.Scan() {
		line := c.scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		// Check if client is closed
		c.mu.Lock()
		closed := c.closed
		c.mu.Unlock()
		if closed {
			return
		}

		// Try to parse as response first (has id field)
		var resp Response
		if err := json.Unmarshal(line, &resp); err == nil && resp.ID != nil {
			c.pendingMu.Lock()
			ch, ok := c.pending[*resp.ID]
			if ok {
				delete(c.pending, *resp.ID)
			}
			c.pendingMu.Unlock()

			if ok {
				ch <- &resp
			}
			continue
		}

		// Try to parse as notification (only if not closed)
		c.mu.Lock()
		closed = c.closed
		c.mu.Unlock()
		if closed {
			return
		}

		var notif Notification
		if err := json.Unmarshal(line, &notif); err == nil && notif.Method != "" {
			select {
			case c.notifications <- &notif:
			default:
				// Channel full, drop notification
			}
		}
	}

	// Connection closed, clean up pending requests
	c.pendingMu.Lock()
	for id, ch := range c.pending {
		close(ch)
		delete(c.pending, id)
	}
	c.pendingMu.Unlock()
}

// IsConnected returns true if the client appears to be connected.
func (c *Client) IsConnected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return !c.closed
}
