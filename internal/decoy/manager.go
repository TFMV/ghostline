package decoy

import (
	"fmt"
	"log"
	"net"
	"sync"
	"time"
)

// Manager manages decoy processes and honeypots
type Manager struct {
	decoys map[string]*Decoy
	mu     sync.RWMutex
}

// Decoy represents a single decoy/honeypot
type Decoy struct {
	ID          string
	Type        string
	Port        int
	Profile     string
	StartTime   time.Time
	Connections int
	Status      string
	listener    net.Listener
	stopChan    chan bool
}

// Config defines decoy deployment configuration
type Config struct {
	Type    string
	Port    int
	Profile string
	Count   int
}

// NewManager creates a new decoy manager
func NewManager() *Manager {
	return &Manager{
		decoys: make(map[string]*Decoy),
	}
}

// Deploy deploys one or more decoys based on configuration
func (m *Manager) Deploy(config Config) ([]*Decoy, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var decoys []*Decoy

	for i := 0; i < config.Count; i++ {
		decoyID := fmt.Sprintf("%s_%d_%d", config.Type, config.Port+i, time.Now().Unix())

		decoy := &Decoy{
			ID:        decoyID,
			Type:      config.Type,
			Port:      config.Port + i,
			Profile:   config.Profile,
			StartTime: time.Now(),
			Status:    "starting",
			stopChan:  make(chan bool, 1),
		}

		if err := m.startDecoy(decoy); err != nil {
			return nil, fmt.Errorf("failed to start decoy %s: %w", decoyID, err)
		}

		m.decoys[decoyID] = decoy
		decoys = append(decoys, decoy)
	}

	return decoys, nil
}

// startDecoy starts an individual decoy service
func (m *Manager) startDecoy(decoy *Decoy) error {
	switch decoy.Type {
	case "ssh":
		return m.startSSHDecoy(decoy)
	case "http":
		return m.startHTTPDecoy(decoy)
	case "ftp":
		return m.startFTPDecoy(decoy)
	case "process":
		return m.startProcessDecoy(decoy)
	default:
		return fmt.Errorf("unsupported decoy type: %s", decoy.Type)
	}
}

// startSSHDecoy starts a fake SSH service
func (m *Manager) startSSHDecoy(decoy *Decoy) error {
	addr := fmt.Sprintf(":%d", decoy.Port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to bind to port %d: %w", decoy.Port, err)
	}

	decoy.listener = listener
	decoy.Status = "running"

	go func() {
		defer listener.Close()

		for {
			select {
			case <-decoy.stopChan:
				decoy.Status = "stopped"
				return
			default:
				conn, err := listener.Accept()
				if err != nil {
					continue
				}

				decoy.Connections++
				go m.handleSSHConnection(decoy, conn)
			}
		}
	}()

	log.Printf("SSH decoy started on port %d", decoy.Port)
	return nil
}

// startHTTPDecoy starts a fake HTTP service
func (m *Manager) startHTTPDecoy(decoy *Decoy) error {
	addr := fmt.Sprintf(":%d", decoy.Port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to bind to port %d: %w", decoy.Port, err)
	}

	decoy.listener = listener
	decoy.Status = "running"

	go func() {
		defer listener.Close()

		for {
			select {
			case <-decoy.stopChan:
				decoy.Status = "stopped"
				return
			default:
				conn, err := listener.Accept()
				if err != nil {
					continue
				}

				decoy.Connections++
				go m.handleHTTPConnection(decoy, conn)
			}
		}
	}()

	log.Printf("HTTP decoy started on port %d", decoy.Port)
	return nil
}

// startFTPDecoy starts a fake FTP service
func (m *Manager) startFTPDecoy(decoy *Decoy) error {
	addr := fmt.Sprintf(":%d", decoy.Port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to bind to port %d: %w", decoy.Port, err)
	}

	decoy.listener = listener
	decoy.Status = "running"

	go func() {
		defer listener.Close()

		for {
			select {
			case <-decoy.stopChan:
				decoy.Status = "stopped"
				return
			default:
				conn, err := listener.Accept()
				if err != nil {
					continue
				}

				decoy.Connections++
				go m.handleFTPConnection(decoy, conn)
			}
		}
	}()

	log.Printf("FTP decoy started on port %d", decoy.Port)
	return nil
}

// startProcessDecoy starts a fake process
func (m *Manager) startProcessDecoy(decoy *Decoy) error {
	decoy.Status = "running"

	go func() {
		for {
			select {
			case <-decoy.stopChan:
				decoy.Status = "stopped"
				return
			default:
				// Simulate process activity
				time.Sleep(10 * time.Second)
			}
		}
	}()

	log.Printf("Process decoy started: %s", decoy.ID)
	return nil
}

// handleSSHConnection handles incoming SSH connections
func (m *Manager) handleSSHConnection(decoy *Decoy, conn net.Conn) {
	defer conn.Close()

	log.Printf("🚨 SSH decoy connection from %s (decoy: %s)",
		conn.RemoteAddr().String(), decoy.ID)

	// Send fake SSH banner
	_, _ = conn.Write([]byte("SSH-2.0-OpenSSH_8.0\r\n"))

	// Log the intrusion attempt
	// TODO: Integrate with alerting system
}

// handleHTTPConnection handles incoming HTTP connections
func (m *Manager) handleHTTPConnection(decoy *Decoy, conn net.Conn) {
	defer conn.Close()

	log.Printf("🚨 HTTP decoy connection from %s (decoy: %s)",
		conn.RemoteAddr().String(), decoy.ID)

	// Send fake HTTP response
	response := "HTTP/1.1 200 OK\r\nContent-Length: 0\r\n\r\n"
	_, _ = conn.Write([]byte(response))
}

// handleFTPConnection handles incoming FTP connections
func (m *Manager) handleFTPConnection(decoy *Decoy, conn net.Conn) {
	defer conn.Close()

	log.Printf("🚨 FTP decoy connection from %s (decoy: %s)",
		conn.RemoteAddr().String(), decoy.ID)

	// Send fake FTP banner
	_, _ = conn.Write([]byte("220 Welcome to FTP Server\r\n"))
}

// List returns all active decoys
func (m *Manager) List() []*Decoy {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var decoys []*Decoy
	for _, decoy := range m.decoys {
		decoys = append(decoys, decoy)
	}
	return decoys
}

// Stop stops a specific decoy by ID
func (m *Manager) Stop(decoyID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	decoy, exists := m.decoys[decoyID]
	if !exists {
		return fmt.Errorf("decoy %s not found", decoyID)
	}

	decoy.stopChan <- true
	if decoy.listener != nil {
		decoy.listener.Close()
	}

	delete(m.decoys, decoyID)
	return nil
}

// StopAll stops all active decoys
func (m *Manager) StopAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for decoyID, decoy := range m.decoys {
		decoy.stopChan <- true
		if decoy.listener != nil {
			decoy.listener.Close()
		}
		delete(m.decoys, decoyID)
	}
}

// Info returns formatted information about the decoy
func (d *Decoy) Info() string {
	uptime := time.Since(d.StartTime).Round(time.Second)
	return fmt.Sprintf("ID: %s, Type: %s, Port: %d, Status: %s, Uptime: %v, Connections: %d",
		d.ID, d.Type, d.Port, d.Status, uptime, d.Connections)
}

// Format returns a formatted string representation of the decoy
func (d *Decoy) Format() string {
	statusIcon := "✅"
	if d.Status != "running" {
		statusIcon = "❌"
	}

	uptime := time.Since(d.StartTime).Round(time.Second)
	return fmt.Sprintf("%s %s (%s:%d) - %v uptime, %d connections",
		statusIcon, d.Type, d.Status, d.Port, uptime, d.Connections)
}
