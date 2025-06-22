package tui

import (
	"context"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/TFMV/ghostline/internal/core"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
)

// Dashboard represents the main TUI dashboard with high performance
type Dashboard struct {
	ctx             context.Context
	cancel          context.CancelFunc
	refreshInterval time.Duration
	theme           *Theme
	width           int
	height          int
	activeTab       int
	tabs            []Tab

	// High-performance data collectors
	processData atomic.Value // *ProcessData
	networkData atomic.Value // *NetworkData
	alertData   atomic.Value // *AlertData
	systemData  atomic.Value // *SystemData

	// Performance optimizations
	renderCache    map[int]string
	renderCacheMu  sync.RWMutex
	lastRenderTime time.Time
	dataCollectors []DataCollector
	workerPool     chan struct{}

	// State
	initialized int64 // atomic
	lastUpdate  time.Time
	errorMsg    string
	stats       DashboardStats
}

// DataCollector interface for high-performance data collection
type DataCollector interface {
	Collect() (interface{}, error)
	Type() string
}

// DashboardStats tracks performance metrics
type DashboardStats struct {
	CollectionTime time.Duration
	RenderTime     time.Duration
	UpdateCount    int64
	CacheHits      int64
	CacheMisses    int64
}

// Tab represents a dashboard tab with caching
type Tab struct {
	Name         string
	Content      TabContent
	lastRendered time.Time
	cachedView   string
	dirty        bool
}

// TabContent interface for different tab implementations
type TabContent interface {
	Update(data interface{}) tea.Cmd
	View(width, height int, theme *Theme) string
	HandleKey(key string) tea.Cmd
	IsDirty() bool
	SetDirty(bool)
}

// Theme defines the visual styling
type Theme struct {
	Primary    lipgloss.Color
	Secondary  lipgloss.Color
	Accent     lipgloss.Color
	Background lipgloss.Color
	Text       lipgloss.Color
	Muted      lipgloss.Color
	Success    lipgloss.Color
	Warning    lipgloss.Color
	Error      lipgloss.Color
}

// High-performance data structures
type ProcessData struct {
	Processes   []FastProcessInfo
	Total       int
	Running     int
	Sleeping    int
	Zombie      int
	CollectedAt time.Time
	mu          sync.RWMutex
}

type FastProcessInfo struct {
	PID        int32
	Name       string
	Status     string
	CPUPercent float64
	MemoryMB   float32
	CreateTime time.Time
	Suspicious bool
	Hash       uint64 // for quick comparison
}

type NetworkData struct {
	Connections []FastConnectionInfo
	Listeners   []ListenerInfo
	Total       int
	Established int
	Listening   int
	CollectedAt time.Time
	mu          sync.RWMutex
}

type FastConnectionInfo struct {
	LocalAddr   string
	LocalPort   uint32
	RemoteAddr  string
	RemotePort  uint32
	Status      string
	PID         int32
	ProcessName string
	Suspicious  bool
	Hash        uint64
}

type ListenerInfo struct {
	Port        uint32
	Protocol    string
	ProcessName string
	PID         int32
}

type AlertData struct {
	Recent      []core.Alert
	Count       AlertCount
	CollectedAt time.Time
	mu          sync.RWMutex
}

type AlertCount struct {
	High   int
	Medium int
	Low    int
	Total  int
}

type SystemData struct {
	Uptime         time.Duration
	LoadAvg        [3]float64
	MemoryUsage    float64
	DiskUsage      float64
	Temperature    float64
	CollectedAt    time.Time
	GoroutineCount int
	HeapSize       uint64
}

// ProcessCollector implements high-performance process data collection
type ProcessCollector struct {
	cache      map[int32]*FastProcessInfo
	cacheMu    sync.RWMutex
	lastUpdate time.Time
}

func NewProcessCollector() *ProcessCollector {
	return &ProcessCollector{
		cache: make(map[int32]*FastProcessInfo, 1024),
	}
}

func (pc *ProcessCollector) Type() string {
	return "process"
}

func (pc *ProcessCollector) Collect() (interface{}, error) {
	start := time.Now()

	pids, err := process.Pids()
	if err != nil {
		return nil, err
	}

	data := &ProcessData{
		Total:       len(pids),
		CollectedAt: start,
	}

	// Use worker pool for concurrent processing
	numWorkers := runtime.NumCPU()
	pidChan := make(chan int32, len(pids))
	resultChan := make(chan *FastProcessInfo, len(pids))

	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go pc.processWorker(pidChan, resultChan, &wg)
	}

	// Send PIDs to workers
	go func() {
		defer close(pidChan)
		for _, pid := range pids {
			pidChan <- pid
		}
	}()

	// Collect results
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Gather processed data
	processes := make([]FastProcessInfo, 0, len(pids))
	for info := range resultChan {
		if info != nil {
			processes = append(processes, *info)

			// Count by status
			switch info.Status {
			case "R":
				data.Running++
			case "S":
				data.Sleeping++
			case "Z":
				data.Zombie++
			}
		}
	}

	data.Processes = processes
	pc.lastUpdate = time.Now()

	return data, nil
}

func (pc *ProcessCollector) processWorker(pidChan <-chan int32, resultChan chan<- *FastProcessInfo, wg *sync.WaitGroup) {
	defer wg.Done()

	for pid := range pidChan {
		info := pc.processQuick(pid)
		resultChan <- info
	}
}

func (pc *ProcessCollector) processQuick(pid int32) *FastProcessInfo {
	// Check cache first
	pc.cacheMu.RLock()
	cached, exists := pc.cache[pid]
	pc.cacheMu.RUnlock()

	if exists && time.Since(pc.lastUpdate) < 2*time.Second {
		return cached
	}

	proc, err := process.NewProcess(pid)
	if err != nil {
		return nil
	}

	name, _ := proc.Name()
	if name == "" {
		return nil
	}

	status, _ := proc.Status()
	if len(status) == 0 {
		status = []string{"U"} // Unknown
	}

	info := &FastProcessInfo{
		PID:        pid,
		Name:       name,
		Status:     status[0],
		Suspicious: isSuspiciousProcessFast(name),
		Hash:       hashString(name),
	}

	// Update cache
	pc.cacheMu.Lock()
	pc.cache[pid] = info
	pc.cacheMu.Unlock()

	return info
}

// NetworkCollector implements high-performance network data collection
type NetworkCollector struct {
	cache      map[string]*FastConnectionInfo
	cacheMu    sync.RWMutex
	lastUpdate time.Time
}

func NewNetworkCollector() *NetworkCollector {
	return &NetworkCollector{
		cache: make(map[string]*FastConnectionInfo, 512),
	}
}

func (nc *NetworkCollector) Type() string {
	return "network"
}

func (nc *NetworkCollector) Collect() (interface{}, error) {
	start := time.Now()

	connections, err := net.Connections("tcp")
	if err != nil {
		return nil, err
	}

	data := &NetworkData{
		Total:       len(connections),
		CollectedAt: start,
	}

	// Process connections concurrently
	numWorkers := runtime.NumCPU()
	connChan := make(chan net.ConnectionStat, len(connections))
	resultChan := make(chan *FastConnectionInfo, len(connections))

	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go nc.connectionWorker(connChan, resultChan, &wg)
	}

	// Send connections to workers
	go func() {
		defer close(connChan)
		for _, conn := range connections {
			connChan <- conn
		}
	}()

	// Collect results
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Gather processed data
	fastConnections := make([]FastConnectionInfo, 0, len(connections))
	for info := range resultChan {
		if info != nil {
			fastConnections = append(fastConnections, *info)

			if info.Status == "ESTABLISHED" {
				data.Established++
			} else if info.Status == "LISTEN" {
				data.Listening++
			}
		}
	}

	data.Connections = fastConnections
	nc.lastUpdate = time.Now()

	return data, nil
}

func (nc *NetworkCollector) connectionWorker(connChan <-chan net.ConnectionStat, resultChan chan<- *FastConnectionInfo, wg *sync.WaitGroup) {
	defer wg.Done()

	for conn := range connChan {
		info := nc.processConnection(conn)
		resultChan <- info
	}
}

func (nc *NetworkCollector) processConnection(conn net.ConnectionStat) *FastConnectionInfo {
	key := fmt.Sprintf("%s:%d->%s:%d", conn.Laddr.IP, conn.Laddr.Port, conn.Raddr.IP, conn.Raddr.Port)

	// Check cache
	nc.cacheMu.RLock()
	cached, exists := nc.cache[key]
	nc.cacheMu.RUnlock()

	if exists && time.Since(nc.lastUpdate) < 5*time.Second {
		return cached
	}

	info := &FastConnectionInfo{
		LocalAddr:  conn.Laddr.IP,
		LocalPort:  conn.Laddr.Port,
		RemoteAddr: conn.Raddr.IP,
		RemotePort: conn.Raddr.Port,
		Status:     conn.Status,
		PID:        conn.Pid,
		Suspicious: isSuspiciousConnectionFast(conn),
		Hash:       hashString(key),
	}

	// Update cache
	nc.cacheMu.Lock()
	nc.cache[key] = info
	nc.cacheMu.Unlock()

	return info
}

// NewDashboard creates a new high-performance TUI dashboard
func NewDashboard() *Dashboard {
	ctx, cancel := context.WithCancel(context.Background())
	numWorkers := runtime.NumCPU() * 2

	d := &Dashboard{
		ctx:             ctx,
		cancel:          cancel,
		refreshInterval: 500 * time.Millisecond, // Higher frequency
		theme:           getDefaultTheme(),
		renderCache:     make(map[int]string, 10),
		workerPool:      make(chan struct{}, numWorkers),
	}

	// Initialize atomic values
	d.processData.Store(&ProcessData{})
	d.networkData.Store(&NetworkData{})
	d.alertData.Store(&AlertData{})
	d.systemData.Store(&SystemData{})

	// Initialize high-performance data collectors
	d.dataCollectors = []DataCollector{
		NewProcessCollector(),
		NewNetworkCollector(),
	}

	// Initialize tabs with performance optimizations
	d.tabs = []Tab{
		{"Overview", &OverviewTab{}, time.Time{}, "", true},
		{"Processes", &ProcessTab{}, time.Time{}, "", true},
		{"Network", &NetworkTab{}, time.Time{}, "", true},
		{"Files", &FileTab{}, time.Time{}, "", true},
		{"Alerts", &AlertTab{}, time.Time{}, "", true},
		{"System", &SystemTab{}, time.Time{}, "", true},
	}

	// Pre-fill worker pool
	for i := 0; i < numWorkers; i++ {
		d.workerPool <- struct{}{}
	}

	return d
}

// SetRefreshInterval sets the dashboard refresh rate
func (d *Dashboard) SetRefreshInterval(interval string) {
	if duration, err := time.ParseDuration(interval); err == nil {
		d.refreshInterval = duration
	}
}

// SetTheme sets the dashboard theme
func (d *Dashboard) SetTheme(themeName string) {
	switch themeName {
	case "dark":
		d.theme = getDefaultTheme()
	case "light":
		d.theme = getLightTheme()
	default:
		d.theme = getDefaultTheme()
	}

	// Invalidate render cache
	d.renderCacheMu.Lock()
	d.renderCache = make(map[int]string, 10)
	d.renderCacheMu.Unlock()
}

// Run starts the TUI dashboard
func (d *Dashboard) Run() error {
	p := tea.NewProgram(d, tea.WithAltScreen(), tea.WithMouseCellMotion())
	_, err := p.Run()
	d.cancel()
	return err
}

// Init implements the tea.Model interface
func (d *Dashboard) Init() tea.Cmd {
	return tea.Batch(
		d.tick(),
		d.collectDataFast(),
	)
}

// Update implements the tea.Model interface
func (d *Dashboard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		d.width = msg.Width
		d.height = msg.Height
		atomic.StoreInt64(&d.initialized, 1)

		// Invalidate render cache on resize
		d.renderCacheMu.Lock()
		d.renderCache = make(map[int]string, 10)
		d.renderCacheMu.Unlock()

		return d, nil

	case tea.KeyMsg:
		return d.handleKeyMsg(msg)

	case tickMsg:
		return d, tea.Batch(d.tick(), d.collectDataFast())

	case fastDataMsg:
		return d.handleFastDataMsg(msg)

	case tea.MouseMsg:
		return d.handleMouseMsg(msg)
	}

	return d, nil
}

// View implements the tea.Model interface with caching
func (d *Dashboard) View() string {
	if atomic.LoadInt64(&d.initialized) == 0 {
		return "Initializing High-Performance Ghostline Dashboard..."
	}

	start := time.Now()
	defer func() {
		d.stats.RenderTime = time.Since(start)
	}()

	// Check render cache
	cacheKey := d.getCacheKey()
	d.renderCacheMu.RLock()
	if cached, exists := d.renderCache[cacheKey]; exists && time.Since(d.lastRenderTime) < 100*time.Millisecond {
		d.renderCacheMu.RUnlock()
		atomic.AddInt64(&d.stats.CacheHits, 1)
		return cached
	}
	d.renderCacheMu.RUnlock()

	atomic.AddInt64(&d.stats.CacheMisses, 1)

	var doc strings.Builder
	doc.Grow(8192) // Pre-allocate buffer

	// Header
	header := d.renderHeaderFast()
	doc.WriteString(header)
	doc.WriteString("\n")

	// Tab navigation
	tabs := d.renderTabsFast()
	doc.WriteString(tabs)
	doc.WriteString("\n")

	// Content
	content := d.renderContentFast()
	doc.WriteString(content)

	// Footer
	footer := d.renderFooterFast()
	doc.WriteString("\n")
	doc.WriteString(footer)

	// Error message if any
	if d.errorMsg != "" {
		errorStyle := lipgloss.NewStyle().
			Foreground(d.theme.Error).
			Bold(true)
		doc.WriteString("\n")
		doc.WriteString(errorStyle.Render("Error: " + d.errorMsg))
	}

	result := doc.String()

	// Update cache
	d.renderCacheMu.Lock()
	d.renderCache[cacheKey] = result
	d.lastRenderTime = time.Now()
	d.renderCacheMu.Unlock()

	return result
}

// handleKeyMsg handles keyboard input
func (d *Dashboard) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return d, tea.Quit

	case "tab", "right":
		d.activeTab = (d.activeTab + 1) % len(d.tabs)
		return d, nil

	case "shift+tab", "left":
		d.activeTab = (d.activeTab - 1 + len(d.tabs)) % len(d.tabs)
		return d, nil

	case "r":
		// Force refresh
		return d, d.collectDataFast()

	case "1", "2", "3", "4", "5", "6":
		if idx, err := strconv.Atoi(msg.String()); err == nil && idx <= len(d.tabs) {
			d.activeTab = idx - 1
			return d, nil
		}

	default:
		// Pass key to active tab
		if d.activeTab < len(d.tabs) {
			cmd := d.tabs[d.activeTab].Content.HandleKey(msg.String())
			return d, cmd
		}
	}

	return d, nil
}

// handleDataMsg handles data update messages
func (d *Dashboard) handleDataMsg(msg dataMsg) (tea.Model, tea.Cmd) {
	d.lastUpdate = time.Now()
	d.errorMsg = ""

	switch data := msg.data.(type) {
	case *ProcessData:
		d.processData.Store(data)
	case *NetworkData:
		d.networkData.Store(data)
	case *AlertData:
		d.alertData.Store(data)
	case *SystemData:
		d.systemData.Store(data)
	}

	return d, nil
}

// handleMouseMsg handles mouse input
func (d *Dashboard) handleMouseMsg(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	// Handle tab clicks
	if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft && msg.Y == 2 {
		// Calculate which tab was clicked based on X position
		// This is a simplified implementation
		tabWidth := d.width / len(d.tabs)
		clickedTab := msg.X / tabWidth
		if clickedTab >= 0 && clickedTab < len(d.tabs) {
			d.activeTab = clickedTab
		}
	}

	return d, nil
}

// collectDataFast collects system data with high performance
func (d *Dashboard) collectDataFast() tea.Cmd {
	return func() tea.Msg {
		start := time.Now()

		// Collect data concurrently
		var wg sync.WaitGroup
		results := make(map[string]interface{}, len(d.dataCollectors))
		resultsMu := sync.Mutex{}

		for _, collector := range d.dataCollectors {
			wg.Add(1)
			go func(c DataCollector) {
				defer wg.Done()

				if data, err := c.Collect(); err == nil {
					resultsMu.Lock()
					results[c.Type()] = data
					resultsMu.Unlock()
				}
			}(collector)
		}

		wg.Wait()

		d.stats.CollectionTime = time.Since(start)
		atomic.AddInt64(&d.stats.UpdateCount, 1)

		return fastDataMsg{data: results}
	}
}

// getCacheKey generates a cache key for render caching
func (d *Dashboard) getCacheKey() int {
	return d.activeTab*1000 + d.width + d.height*10
}

// Helper functions for performance
func isSuspiciousProcessFast(name string) bool {
	// Optimized suspicious process detection
	switch name {
	case "nc", "netcat", "ncat", "socat":
		return true
	default:
		return strings.Contains(name, "suspicious")
	}
}

func isSuspiciousConnectionFast(conn net.ConnectionStat) bool {
	// Optimized suspicious connection detection
	return conn.Raddr.Port == 4444 || conn.Raddr.Port == 1234 || conn.Laddr.Port == 31337
}

func hashString(s string) uint64 {
	h := uint64(0)
	for _, c := range s {
		h = h*31 + uint64(c)
	}
	return h
}

// Message types for high-performance updates
type fastDataMsg struct {
	data map[string]interface{}
}

func (d *Dashboard) handleFastDataMsg(msg fastDataMsg) (tea.Model, tea.Cmd) {
	d.lastUpdate = time.Now()
	d.errorMsg = ""

	// Update atomic values
	if processData, ok := msg.data["process"]; ok {
		d.processData.Store(processData)
	}
	if networkData, ok := msg.data["network"]; ok {
		d.networkData.Store(networkData)
	}

	// Mark tabs as dirty for re-rendering
	for i := range d.tabs {
		d.tabs[i].dirty = true
	}

	return d, nil
}

// Performance-optimized rendering methods
func (d *Dashboard) renderHeaderFast() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(d.theme.Text).
		Background(d.theme.Primary).
		Padding(0, 2)

	statusStyle := lipgloss.NewStyle().
		Foreground(d.theme.Muted)

	title := titleStyle.Render("GHOSTLINE - High Performance Mode")

	alertData := d.alertData.Load().(*AlertData)

	status := fmt.Sprintf("Updates: %d | Cache: %d/%d | Goroutines: %d | Alerts: %d",
		atomic.LoadInt64(&d.stats.UpdateCount),
		atomic.LoadInt64(&d.stats.CacheHits),
		atomic.LoadInt64(&d.stats.CacheMisses),
		runtime.NumGoroutine(),
		alertData.Count.Total,
	)

	statusRendered := statusStyle.Render(status)

	// Optimized padding calculation
	headerWidth := d.width
	titleWidth := lipgloss.Width(title)
	statusWidth := lipgloss.Width(statusRendered)
	padding := headerWidth - titleWidth - statusWidth

	if padding < 0 {
		padding = 0
	}

	return title + strings.Repeat(" ", padding) + statusRendered
}

func (d *Dashboard) renderTabsFast() string {
	// Use cached tab rendering when possible
	var tabs []string

	activeTabStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(d.theme.Text).
		Background(d.theme.Accent).
		Padding(0, 1).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(d.theme.Accent)

	inactiveTabStyle := lipgloss.NewStyle().
		Foreground(d.theme.Muted).
		Background(d.theme.Background).
		Padding(0, 1).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(d.theme.Secondary)

	for i, tab := range d.tabs {
		tabText := fmt.Sprintf("[%d] %s", i+1, tab.Name)
		if i == d.activeTab {
			tabs = append(tabs, activeTabStyle.Render(tabText))
		} else {
			tabs = append(tabs, inactiveTabStyle.Render(tabText))
		}
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
}

func (d *Dashboard) renderContentFast() string {
	if d.activeTab >= len(d.tabs) {
		return "Invalid tab"
	}

	contentHeight := d.height - 6
	if contentHeight < 1 {
		contentHeight = 1
	}

	tab := &d.tabs[d.activeTab]

	// Use cached content if not dirty
	if !tab.dirty && tab.cachedView != "" && time.Since(tab.lastRendered) < 200*time.Millisecond {
		return tab.cachedView
	}

	// Get appropriate data for the tab
	var data interface{}
	switch tab.Name {
	case "Processes":
		data = d.processData.Load()
	case "Network":
		data = d.networkData.Load()
	case "Alerts":
		data = d.alertData.Load()
	case "System":
		data = d.systemData.Load()
	default:
		data = map[string]interface{}{
			"processes": d.processData.Load(),
			"network":   d.networkData.Load(),
			"alerts":    d.alertData.Load(),
			"system":    d.systemData.Load(),
		}
	}

	// Update tab with data and get content
	tab.Content.Update(data)
	content := tab.Content.View(d.width, contentHeight, d.theme)

	// Cache the result
	tab.cachedView = content
	tab.lastRendered = time.Now()
	tab.dirty = false

	// Add border around content
	contentStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(d.theme.Secondary).
		Padding(1).
		Width(d.width - 2).
		Height(contentHeight)

	return contentStyle.Render(content)
}

func (d *Dashboard) renderFooterFast() string {
	helpStyle := lipgloss.NewStyle().
		Foreground(d.theme.Muted)

	help := fmt.Sprintf("Navigation: [1-6] Jump • [Tab] Next • [R] Refresh • [Q] Quit | Render: %v | Collection: %v",
		d.stats.RenderTime.Truncate(time.Microsecond),
		d.stats.CollectionTime.Truncate(time.Microsecond),
	)
	return helpStyle.Render(help)
}

// tick returns a command that waits for the refresh interval
func (d *Dashboard) tick() tea.Cmd {
	return tea.Tick(d.refreshInterval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// Theme functions
func getDefaultTheme() *Theme {
	return &Theme{
		Primary:    lipgloss.Color("#7D56F4"),
		Secondary:  lipgloss.Color("#626262"),
		Accent:     lipgloss.Color("#F25D94"),
		Background: lipgloss.Color("#1A1A1A"),
		Text:       lipgloss.Color("#FAFAFA"),
		Muted:      lipgloss.Color("#626262"),
		Success:    lipgloss.Color("#04B575"),
		Warning:    lipgloss.Color("#FF8700"),
		Error:      lipgloss.Color("#FF5F87"),
	}
}

func getLightTheme() *Theme {
	return &Theme{
		Primary:    lipgloss.Color("#5A67D8"),
		Secondary:  lipgloss.Color("#A0AEC0"),
		Accent:     lipgloss.Color("#D53F8C"),
		Background: lipgloss.Color("#FFFFFF"),
		Text:       lipgloss.Color("#1A202C"),
		Muted:      lipgloss.Color("#718096"),
		Success:    lipgloss.Color("#38A169"),
		Warning:    lipgloss.Color("#D69E2E"),
		Error:      lipgloss.Color("#E53E3E"),
	}
}

// Message types
type tickMsg time.Time

type dataMsg struct {
	data interface{}
	err  error
}
