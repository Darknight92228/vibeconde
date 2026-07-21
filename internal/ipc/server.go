package ipc

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"sync"

	"github.com/Darknight92228/vibeconde/internal/config"
)

// Handler is the interface for handling IPC method calls.
type Handler interface {
	HandleMethod(method string, params json.RawMessage) (interface{}, error)
}

// Server is the IPC server that listens on a Unix socket.
type Server struct {
	mu        sync.RWMutex
	listener  net.Listener
	handler   Handler
	clients   map[net.Conn]struct{}
	running   bool
	closeOnce sync.Once
}

// NewServer creates a new IPC server.
func NewServer(handler Handler) *Server {
	return &Server{
		handler: handler,
		clients: make(map[net.Conn]struct{}),
	}
}

// Start begins listening on the Unix socket.
func (s *Server) Start() error {
	socketPath := config.SocketPath()

	// Ensure runtime directory exists
	if err := config.EnsureDir(config.RuntimePath()); err != nil {
		return fmt.Errorf("failed to create runtime directory: %w", err)
	}

	// Remove stale socket file
	if err := os.Remove(socketPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove stale socket: %w", err)
	}

	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		return fmt.Errorf("failed to listen on socket: %w", err)
	}

	// Set socket permissions
	if err := os.Chmod(socketPath, 0600); err != nil {
		listener.Close()
		return fmt.Errorf("failed to set socket permissions: %w", err)
	}

	s.mu.Lock()
	s.listener = listener
	s.running = true
	s.mu.Unlock()

	log.Printf("IPC server listening on %s", socketPath)

	go s.acceptLoop()
	return nil
}

// Stop closes the server and all client connections.
func (s *Server) Stop() {
	s.closeOnce.Do(func() {
		s.mu.Lock()
		s.running = false

		if s.listener != nil {
			s.listener.Close()
		}

		// Close all client connections
		for conn := range s.clients {
			conn.Close()
		}
		s.clients = make(map[net.Conn]struct{})
		s.mu.Unlock()

		// Clean up socket file
		os.Remove(config.SocketPath())
	})
}

// Broadcast sends a notification to all connected clients.
func (s *Server) Broadcast(notification *Notification) {
	data, err := json.Marshal(notification)
	if err != nil {
		log.Printf("Failed to marshal notification: %v", err)
		return
	}
	data = append(data, '\n')

	s.mu.RLock()
	clients := make([]net.Conn, 0, len(s.clients))
	for conn := range s.clients {
		clients = append(clients, conn)
	}
	s.mu.RUnlock()

	for _, conn := range clients {
		if _, err := conn.Write(data); err != nil {
			// Client disconnected, will be cleaned up
			log.Printf("Failed to send notification to client: %v", err)
		}
	}
}

func (s *Server) acceptLoop() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			s.mu.RLock()
			running := s.running
			s.mu.RUnlock()

			if !running {
				return // Server stopped
			}
			log.Printf("Accept error: %v", err)
			continue
		}

		s.mu.Lock()
		s.clients[conn] = struct{}{}
		s.mu.Unlock()

		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer func() {
		conn.Close()
		s.mu.Lock()
		delete(s.clients, conn)
		s.mu.Unlock()
	}()

	scanner := bufio.NewScanner(conn)
	// Increase buffer for large messages
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var req Request
		if err := json.Unmarshal(line, &req); err != nil {
			s.sendError(conn, nil, ErrCodeParse, "Parse error")
			continue
		}

		if req.JSONRPC != "2.0" {
			s.sendError(conn, req.ID, ErrCodeInvalidRequest, "Invalid JSON-RPC version")
			continue
		}

		// Handle the request
		result, err := s.handler.HandleMethod(req.Method, req.Params)
		if err != nil {
			s.sendError(conn, req.ID, ErrCodeInternal, err.Error())
			continue
		}

		// Send response
		resp, err := NewResponse(req.ID, result)
		if err != nil {
			s.sendError(conn, req.ID, ErrCodeInternal, "Failed to create response")
			continue
		}

		s.sendResponse(conn, resp)
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Scanner error: %v", err)
	}
}

func (s *Server) sendResponse(conn net.Conn, resp *Response) {
	data, err := json.Marshal(resp)
	if err != nil {
		log.Printf("Failed to marshal response: %v", err)
		return
	}
	data = append(data, '\n')
	if _, err := conn.Write(data); err != nil {
		log.Printf("Failed to write response: %v", err)
	}
}

func (s *Server) sendError(conn net.Conn, id *int, code int, message string) {
	resp := NewErrorResponse(id, code, message)
	s.sendResponse(conn, resp)
}
