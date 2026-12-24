package bindings

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"deloc/src/states"
)

// Service exposes backend APIs to the Wails frontend runtime.
type Service struct {
	ctx    context.Context
	cache  map[string][]string
	mu     sync.RWMutex
	client *http.Client
	store  *states.Store
}

// NewService creates a new bindings service instance with persistent store.
func NewService(store *states.Store) *Service {
	return &Service{
		cache: make(map[string][]string),
		client: &http.Client{
			Timeout: 8 * time.Second,
		},
		store: store,
	}
}

// Startup is called when the app starts.
func (s *Service) Startup(ctx context.Context) {
	s.ctx = ctx
	if s.store != nil {
		if appSettings, err := s.store.GetAppSettings(); err == nil && appSettings != nil {
			_ = syncRootVolumePathToConfigs(appSettings.RootVolumePath)
		}
	}
}

type dockerHubTagItem struct {
	Name string `json:"name"`
}

type dockerHubTagsResponse struct {
	Count   int                `json:"count"`
	Results []dockerHubTagItem `json:"results"`
	Message string             `json:"message"`
}

// FetchDockerTags queries the Docker Hub API for up to 30 recent tags of a given repository.
// Supports both official library images ("postgres", "redis") and org/repo ("apache/kafka", "bitnami/spark").
// Results are cached in-memory per session to respect Docker Hub rate limits.
func (s *Service) FetchDockerTags(rawRepo string) ([]string, error) {
	clean := strings.TrimSpace(rawRepo)
	if clean == "" {
		return nil, fmt.Errorf("repository name cannot be empty")
	}

	// Strip tag or digest if provided (e.g. "apache/kafka:latest" -> "apache/kafka")
	if idx := strings.Index(clean, "@"); idx != -1 {
		clean = clean[:idx]
	}
	if idx := strings.Index(clean, ":"); idx != -1 {
		clean = clean[:idx]
	}
	// Strip optional docker.io registry prefix
	clean = strings.TrimPrefix(clean, "docker.io/")

	// Check cache
	s.mu.RLock()
	if cached, ok := s.cache[clean]; ok {
		s.mu.RUnlock()
		return cached, nil
	}
	s.mu.RUnlock()

	// Normalize namespace / repository
	var namespace, repository string
	parts := strings.SplitN(clean, "/", 2)
	if len(parts) == 1 {
		namespace = "library"
		repository = parts[0]
	} else {
		namespace = parts[0]
		repository = parts[1]
	}

	apiURL := fmt.Sprintf("https://hub.docker.com/v2/repositories/%s/%s/tags?page_size=30&ordering=last_updated", namespace, repository)

	req, err := http.NewRequestWithContext(s.ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", "DELoc-Client/1.0")
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("docker hub request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("repository '%s/%s' not found on Docker Hub", namespace, repository)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("docker hub returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024)) // 1MB max safety limit
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var data dockerHubTagsResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("failed to parse tags response: %w", err)
	}

	tags := make([]string, 0, len(data.Results))
	for _, item := range data.Results {
		trimmedTag := strings.TrimSpace(item.Name)
		if trimmedTag != "" {
			tags = append(tags, trimmedTag)
		}
	}

	// Cache successful responses
	s.mu.Lock()
	s.cache[clean] = tags
	s.mu.Unlock()

	return tags, nil
}

// OpenTerminal launches an external terminal emulator on the host desktop connected to the container via docker exec.
// It auto-detects installed terminal emulators (gnome-terminal, x-terminal-emulator, kgx, ptyxis, konsole, xfce4-terminal, alacritty, kitty, xterm).
func (s *Service) OpenTerminal(containerName string) error {
	clean := strings.TrimSpace(containerName)
	if clean == "" {
		return fmt.Errorf("container name cannot be empty")
	}

	// Verify docker CLI is installed
	if _, err := exec.LookPath("docker"); err != nil {
		return fmt.Errorf("docker command not found on host system: %w", err)
	}

	// Shell command to run: try bash first, fallback to sh. If it exits with error, pause so user sees why.
	dockerCmd := fmt.Sprintf("docker exec -it %s sh -c 'command -v bash >/dev/null 2>&1 && exec bash || exec sh' || (echo ''; echo 'Process exited. Press Enter to close...'; read _)", clean)

	type termConfig struct {
		bin  string
		args []string
	}

	candidates := []termConfig{
		{bin: "gnome-terminal", args: []string{"--", "bash", "-c", dockerCmd}},
		{bin: "x-terminal-emulator", args: []string{"-e", "bash", "-c", dockerCmd}},
		{bin: "kgx", args: []string{"-e", fmt.Sprintf("bash -c %q", dockerCmd)}},
		{bin: "ptyxis", args: []string{"--", "bash", "-c", dockerCmd}},
		{bin: "konsole", args: []string{"-e", "bash", "-c", dockerCmd}},
		{bin: "xfce4-terminal", args: []string{"-e", fmt.Sprintf("bash -c %q", dockerCmd)}},
		{bin: "alacritty", args: []string{"-e", "bash", "-c", dockerCmd}},
		{bin: "kitty", args: []string{"bash", "-c", dockerCmd}},
		{bin: "xterm", args: []string{"-e", "bash", "-c", dockerCmd}},
	}

	for _, cand := range candidates {
		if path, err := exec.LookPath(cand.bin); err == nil && path != "" {
			cmd := exec.Command(cand.bin, cand.args...)
			if err := cmd.Start(); err == nil {
				return nil
			}
		}
	}

	return fmt.Errorf("no supported terminal emulator found (tried gnome-terminal, x-terminal-emulator, kgx, konsole, xterm)")
}

// SelectDirectory opens the native OS folder picker dialog and returns the selected directory path.
func (s *Service) SelectDirectory(title string) (string, error) {
	if s.ctx == nil {
		return "", fmt.Errorf("application context not ready")
	}
	dlgTitle := strings.TrimSpace(title)
	if dlgTitle == "" {
		dlgTitle = "Select Directory"
	}
	return wailsRuntime.OpenDirectoryDialog(s.ctx, wailsRuntime.OpenDialogOptions{
		Title: dlgTitle,
	})
}

// IsServiceConfigured checks if a service is marked configured in bbolt.
func (s *Service) IsServiceConfigured(serviceName string) (bool, error) {
	if s.store == nil {
		return false, fmt.Errorf("persistent store not initialized")
	}
	name := strings.ToLower(strings.TrimSpace(serviceName))
	return s.store.IsServiceConfigured(name)
}

// isContainerRunning checks if a Docker container is genuinely running using docker inspect.
func isContainerRunning(containerNameOrID string) bool {
	clean := strings.TrimSpace(containerNameOrID)
	if clean == "" {
		return false
	}
	cmd := exec.Command("docker", "inspect", "--format", "{{.State.Running}}", clean)
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) == "true"
}

// GetServiceState returns the persisted state of a service from bbolt, reconciled with live Docker state.
func (s *Service) GetServiceState(serviceName string) (*states.ServiceState, error) {
	if s.store == nil {
		return nil, fmt.Errorf("persistent store not initialized")
	}
	name := strings.ToLower(strings.TrimSpace(serviceName))
	state, err := s.store.GetServiceState(name)
	if err != nil || state == nil {
		return nil, err
	}

	// Reconcile with live Docker status
	if state.Configured {
		containerName := ""
		if state.Config != nil {
			if c, ok := state.Config["containerName"].(string); ok && c != "" {
				containerName = c
			}
		}
		if containerName == "" && state.ContainerID != "" {
			containerName = state.ContainerID
		}
		if containerName == "" {
			currentUser := "user"
			if u, err := user.Current(); err == nil && u.Username != "" {
				currentUser = u.Username
			}
			containerName = fmt.Sprintf("deloc-%s-%s", name, currentUser)
		}

		running := isContainerRunning(containerName)
		if running && state.Status != "Running" {
			state.Status = "Running"
			_ = s.store.SaveServiceState(name, state)
		} else if !running && state.Status == "Running" {
			state.Status = "Stopped"
			_ = s.store.SaveServiceState(name, state)
		}
	}

	return state, nil
}

// ServiceRuntimeConfig defines the runtime container options for a service.
type ServiceRuntimeConfig struct {
	Type            string `json:"type"`
	Image           string `json:"image"`
	ContainerName   string `json:"container_name"`
	DefaultPort     int    `json:"default_port"`
	DefaultDatabase string `json:"default_database"`
	DefaultUser     string `json:"default_user"`
	DefaultDataDir  string `json:"default_data_dir"`
}

// ServiceJDBCConfig defines the JDBC driver coordinates and configuration.
type ServiceJDBCConfig struct {
	DriverClass              string `json:"driver_class"`
	RecommendedDriverVersion string `json:"recommended_driver_version"`
	MavenCoordinate          string `json:"maven_coordinate"`
}

// ServiceConfigDef maps the schema of config/services.json for a service.
type ServiceConfigDef struct {
	Name        string               `json:"name"`
	Description string               `json:"description"`
	Version     string               `json:"version"`
	Runtime     ServiceRuntimeConfig `json:"runtime"`
	JDBC        ServiceJDBCConfig    `json:"jdbc"`
	Extensions  map[string]any       `json:"extensions"`
}

// loadServiceConfigDef searches and parses config/services.json.
func loadServiceConfigDef(serviceKey string) (*ServiceConfigDef, error) {
	pathsToTry := []string{
		"config/services.json",
		filepath.Join(".", "config", "services.json"),
	}
	if home, err := os.UserHomeDir(); err == nil {
		pathsToTry = append(pathsToTry, filepath.Join(home, ".deloc", "config", "services.json"))
	}

	var data []byte
	var readErr error
	for _, p := range pathsToTry {
		data, readErr = os.ReadFile(p)
		if readErr == nil && len(data) > 0 {
			break
		}
	}

	if len(data) == 0 {
		return nil, fmt.Errorf("could not read config/services.json from any known path: %w", readErr)
	}

	var allConfigs map[string]ServiceConfigDef
	if err := json.Unmarshal(data, &allConfigs); err != nil {
		return nil, fmt.Errorf("failed to parse config/services.json: %w", err)
	}

	key := strings.ToLower(strings.TrimSpace(serviceKey))
	cfg, ok := allConfigs[key]
	if !ok && key == "postgres" {
		cfg, ok = allConfigs["postgresql"]
	}
	if !ok && key == "mongo" {
		cfg, ok = allConfigs["mongodb"]
	}
	if !ok {
		return nil, fmt.Errorf("service '%s' not found in config/services.json", serviceKey)
	}

	// Substitute dynamic placeholders like <username>
	currentUser := "user"
	if u, err := user.Current(); err == nil && u.Username != "" {
		currentUser = u.Username
	}
	cfg.Runtime.ContainerName = strings.ReplaceAll(cfg.Runtime.ContainerName, "<username>", currentUser)

	return &cfg, nil
}

// checkImageExists verifies if a Docker image is locally present in the Docker daemon cache.
func checkImageExists(image string) bool {
	cmd := exec.Command("docker", "image", "inspect", image)
	return cmd.Run() == nil
}

// pullDockerImage pulls the specified Docker image from registry.
func pullDockerImage(ctx context.Context, image string) error {
	var cmd *exec.Cmd
	if ctx != nil {
		cmd = exec.CommandContext(ctx, "docker", "pull", image)
	} else {
		cmd = exec.Command("docker", "pull", image)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to pull docker image %s: %s (%w)", image, string(out), err)
	}
	return nil
}

// expandHomePath expands '~/' in a directory path to the user's home directory.
func expandHomePath(p string) string {
	if strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

// ensureDockerNetwork verifies that the dedicated DELoc bridge network exists, creating it if missing.
func ensureDockerNetwork(netName string) error {
	inspectCmd := exec.Command("docker", "network", "inspect", netName)
	if err := inspectCmd.Run(); err == nil {
		return nil
	}

	createCmd := exec.Command("docker", "network", "create",
		"--driver", "bridge",
		"--label", "com.deloc.managed=true",
		"--label", "com.deloc.description=DELoc dedicated bridge network for inter-service communication",
		netName,
	)
	if out, err := createCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to create docker network %s: %s (%w)", netName, strings.TrimSpace(string(out)), err)
	}
	return nil
}

// AutoConfigureService automatically applies recommended defaults from config/services.json and marks it configured in bbolt without starting the container.
func (s *Service) AutoConfigureService(serviceName string) (*states.ServiceState, error) {
	if s.store == nil {
		return nil, fmt.Errorf("persistent store not initialized")
	}

	name := strings.ToLower(strings.TrimSpace(serviceName))
	cfg, err := loadServiceConfigDef(name)
	if err != nil {
		return nil, fmt.Errorf("auto-configuration failed: %w", err)
	}

	// 1. Check if the image is available locally; if not, download it
	image := cfg.Runtime.Image
	if image == "" {
		image = "postgres:17-alpine"
	}
	if !checkImageExists(image) {
		if err := pullDockerImage(s.ctx, image); err != nil {
			return nil, fmt.Errorf("failed downloading docker image %s: %w", image, err)
		}
	}

	port := cfg.Runtime.DefaultPort
	if port == 0 {
		port = 5432
	}
	db := cfg.Runtime.DefaultDatabase
	if db == "" {
		db = "deloc_db"
	}
	dbUser := cfg.Runtime.DefaultUser
	if dbUser == "" {
		dbUser = "postgres"
	}
	// Resolve volume path under RootVolumePath: <rootVolumePath>/<serviceName>/
	appSettings, _ := s.store.GetAppSettings()
	rootVolume := "~/.deloc/data"
	if appSettings != nil && strings.TrimSpace(appSettings.RootVolumePath) != "" {
		rootVolume = strings.TrimSpace(appSettings.RootVolumePath)
	}
	dataDir := filepath.Join(rootVolume, name)

	// 2. Insert the record in bbolt, but DO NOT start the container (status: Stopped)
	state := states.ServiceState{
		Configured:   true,
		ConfigType:   "auto",
		ContainerID:  "",
		Status:       "Stopped",
		Port:         port,
		Database:     db,
		User:         dbUser,
		DataDir:      dataDir,
		ConfiguredAt: time.Now().Unix(),
		Config: map[string]any{
			"image":         image,
			"containerName": cfg.Runtime.ContainerName,
			"version":       cfg.Version,
			"extensions":    cfg.Extensions,
			"jdbc":          cfg.JDBC,
		},
	}

	if err := s.store.SaveServiceState(name, &state); err != nil {
		return nil, fmt.Errorf("failed to save state: %w", err)
	}

	return &state, nil
}

// StartService starts the Docker container for a configured service and updates bbolt to Running.
func (s *Service) StartService(serviceName string) (*states.ServiceState, error) {
	if s.store == nil {
		return nil, fmt.Errorf("persistent store not initialized")
	}

	name := strings.ToLower(strings.TrimSpace(serviceName))
	state, err := s.store.GetServiceState(name)
	if err != nil || state == nil || !state.Configured {
		return nil, fmt.Errorf("service '%s' is not configured yet. Please configure it first.", serviceName)
	}

	containerName := ""
	image := ""
	if state.Config != nil {
		if c, ok := state.Config["containerName"].(string); ok && c != "" {
			containerName = c
		}
		if img, ok := state.Config["image"].(string); ok && img != "" {
			image = img
		}
	}
	if image == "" {
		if name == "mongodb" || name == "mongo" {
			image = "mongo:8.0"
		} else {
			image = "postgres:17-alpine"
		}
	}
	if containerName == "" {
		currentUser := "user"
		if u, err := user.Current(); err == nil && u.Username != "" {
			currentUser = u.Username
		}
		containerName = fmt.Sprintf("deloc-%s-%s", name, currentUser)
	}

	// 1. If container is already running, return immediately
	if isContainerRunning(containerName) {
		state.Status = "Running"
		_ = s.store.SaveServiceState(name, state)
		return state, nil
	}

	port := state.Port
	if port == 0 {
		if name == "mongodb" || name == "mongo" {
			port = 27017
		} else {
			port = 5432
		}
	}

	// 2. Check if host port is already allocated by another container
	conflictCmd := exec.Command("docker", "ps", "--filter", fmt.Sprintf("publish=%d", port), "--format", "{{.Names}}")
	if conflictOut, err := conflictCmd.Output(); err == nil {
		conflictNames := strings.TrimSpace(string(conflictOut))
		if conflictNames != "" && conflictNames != containerName {
			return nil, fmt.Errorf("Port %d is already in use by container '%s'. Please stop that container or update default_port in Configuration Center.", port, conflictNames)
		}
	}

	// 3. Check if container already exists
	checkCmd := exec.Command("docker", "ps", "-a", "--filter", fmt.Sprintf("name=^/%s$", containerName), "--format", "{{.ID}}")
	existingOut, _ := checkCmd.Output()
	existingID := strings.TrimSpace(string(existingOut))

	if existingID != "" {
		// Existing container found: start it
		_ = ensureDockerNetwork("deloc-net")
		_ = exec.Command("docker", "network", "connect", "deloc-net", containerName).Run()

		startCmd := exec.Command("docker", "start", containerName)
		startOut, startErr := startCmd.CombinedOutput()
		if startErr != nil {
			return nil, fmt.Errorf("Docker start error for %s: %s", containerName, strings.TrimSpace(string(startOut)))
		}
		state.ContainerID = existingID
	} else {
		// New container: ensure data directory exists on host
		hostDataDir := expandHomePath(state.DataDir)
		if err := os.MkdirAll(hostDataDir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create host data directory %s: %w", hostDataDir, err)
		}

		// Ensure DELoc bridge network exists
		_ = ensureDockerNetwork("deloc-net")

		db := state.Database
		if db == "" {
			db = "deloc_db"
		}
		dbUser := state.User
		dbPass := ""
		if state.Config != nil {
			if pw, ok := state.Config["password"].(string); ok && pw != "" {
				dbPass = pw
			}
		}

		var args []string
		if name == "mongodb" || name == "mongo" {
			if dbUser == "" {
				dbUser = "mongo"
			}
			if dbPass == "" {
				dbPass = "mongo"
			}
			args = []string{
				"run", "-d",
				"--name", containerName,
				"--network", "deloc-net",
				"--network-alias", "deloc-mongodb",
				"-p", fmt.Sprintf("%d:27017", port),
				"-e", fmt.Sprintf("MONGO_INITDB_ROOT_USERNAME=%s", dbUser),
				"-e", fmt.Sprintf("MONGO_INITDB_ROOT_PASSWORD=%s", dbPass),
				"-e", fmt.Sprintf("MONGO_INITDB_DATABASE=%s", db),
				"-v", fmt.Sprintf("%s:/data/db", hostDataDir),
				image,
			}
		} else {
			if dbUser == "" {
				dbUser = "postgres"
			}
			if dbPass == "" {
				dbPass = "postgres"
			}
			args = []string{
				"run", "-d",
				"--name", containerName,
				"--network", "deloc-net",
				"--network-alias", "deloc-postgres",
				"-p", fmt.Sprintf("%d:5432", port),
				"-e", fmt.Sprintf("POSTGRES_DB=%s", db),
				"-e", fmt.Sprintf("POSTGRES_USER=%s", dbUser),
				"-e", fmt.Sprintf("POSTGRES_PASSWORD=%s", dbPass),
				"-v", fmt.Sprintf("%s:/var/lib/postgresql/data", hostDataDir),
				image,
			}
		}

		runCmd := exec.Command("docker", args...)
		runOut, err := runCmd.CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("Docker run error for %s: %s", containerName, strings.TrimSpace(string(runOut)))
		}
		state.ContainerID = strings.TrimSpace(string(runOut))
	}

	// 4. Verify that the container is genuinely running (poll up to 3 seconds)
	started := false
	for i := 0; i < 15; i++ {
		time.Sleep(200 * time.Millisecond)
		if isContainerRunning(containerName) {
			started = true
			break
		}
	}

	if !started {
		// Container did not start or crashed immediately; grab tail of logs
		logsCmd := exec.Command("docker", "logs", "--tail", "15", containerName)
		logsOut, _ := logsCmd.CombinedOutput()
		logsMsg := strings.TrimSpace(string(logsOut))
		if logsMsg != "" {
			return nil, fmt.Errorf("Container %s exited immediately. Logs: %s", containerName, logsMsg)
		}
		return nil, fmt.Errorf("Container %s failed to enter running state within 3 seconds", containerName)
	}

	// 5. Container verified running: update bbolt
	state.Status = "Running"
	state.StartedAt = time.Now().Unix()
	if err := s.store.SaveServiceState(name, state); err != nil {
		return nil, fmt.Errorf("failed to update state in bbolt: %w", err)
	}

	return state, nil
}

// StopService stops the running Docker container for a service and updates bbolt to Stopped.
func (s *Service) StopService(serviceName string) (*states.ServiceState, error) {
	if s.store == nil {
		return nil, fmt.Errorf("persistent store not initialized")
	}

	name := strings.ToLower(strings.TrimSpace(serviceName))
	state, err := s.store.GetServiceState(name)
	if err != nil || state == nil {
		return nil, fmt.Errorf("service %s not found", serviceName)
	}

	containerTarget := state.ContainerID
	if state.Config != nil {
		if c, ok := state.Config["containerName"].(string); ok && c != "" {
			containerTarget = c
		}
	}
	if containerTarget == "" {
		containerTarget = fmt.Sprintf("deloc-%s", name)
	}

	stopCmd := exec.Command("docker", "stop", containerTarget)
	_ = stopCmd.Run()

	// Wait up to 3 seconds for container to stop
	for i := 0; i < 15; i++ {
		if !isContainerRunning(containerTarget) {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}

	state.Status = "Stopped"
	if err := s.store.SaveServiceState(name, state); err != nil {
		return nil, fmt.Errorf("failed to update state in bbolt: %w", err)
	}

	return state, nil
}

// DisableService stops and removes the container for a service, optionally deletes the Docker image,
// and resets the service's state in bbolt to unconfigured.
func (s *Service) DisableService(serviceName string, deleteImage bool) (*states.ServiceState, error) {
	if s.store == nil {
		return nil, fmt.Errorf("persistent store not initialized")
	}

	name := strings.ToLower(strings.TrimSpace(serviceName))
	state, _ := s.store.GetServiceState(name)

	containerName := ""
	image := ""
	if state != nil && state.Config != nil {
		if c, ok := state.Config["containerName"].(string); ok && c != "" {
			containerName = c
		}
		if img, ok := state.Config["image"].(string); ok && img != "" {
			image = img
		}
	}
	if containerName == "" {
		currentUser := "user"
		if u, err := user.Current(); err == nil && u.Username != "" {
			currentUser = u.Username
		}
		containerName = fmt.Sprintf("deloc-%s-%s", name, currentUser)
	}

	// 1. Stop container if running
	_ = exec.Command("docker", "stop", "-t", "5", containerName).Run()
	_ = exec.Command("docker", "stop", "-t", "5", fmt.Sprintf("deloc-%s", name)).Run()

	// 2. Remove container
	_ = exec.Command("docker", "rm", "-f", containerName).Run()
	_ = exec.Command("docker", "rm", "-f", fmt.Sprintf("deloc-%s", name)).Run()

	// 3. Delete Docker image if requested
	if deleteImage && image != "" {
		_ = exec.Command("docker", "rmi", "-f", image).Run()
	}

	// 4. Reset state in bbolt
	newState := states.ServiceState{
		Configured: false,
		Status:     "Unconfigured",
	}
	if err := s.store.SaveServiceState(name, &newState); err != nil {
		return nil, fmt.Errorf("failed to reset service state in store: %w", err)
	}

	if s.ctx != nil {
		wailsRuntime.EventsEmit(s.ctx, "service:disabled", name)
	}

	return &newState, nil
}

// GetServiceDefinition returns the definition from config/services.json for a given service.
func (s *Service) GetServiceDefinition(serviceName string) (*ServiceConfigDef, error) {
	return loadServiceConfigDef(serviceName)
}

// SaveServiceState persists custom service configuration to bbolt.
func (s *Service) SaveServiceState(serviceName string, state states.ServiceState) error {
	if s.store == nil {
		return fmt.Errorf("persistent store not initialized")
	}
	name := strings.ToLower(strings.TrimSpace(serviceName))
	state.Configured = true
	if state.ConfigType == "" {
		state.ConfigType = "manual"
	}
	if state.ConfiguredAt == 0 {
		state.ConfiguredAt = time.Now().Unix()
	}
	return s.store.SaveServiceState(name, &state)
}

// ConfigFileInfo represents metadata about an available configuration file.
type ConfigFileInfo struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Description string `json:"description"`
}

// ListConfigFiles returns the list of managed configuration JSON files in config/.
func (s *Service) ListConfigFiles() ([]ConfigFileInfo, error) {
	configs := []ConfigFileInfo{
		{Name: "services.json", Path: "config/services.json", Description: "Database & infrastructure services (PostgreSQL, versions, containers)"},
		{Name: "network.json", Path: "config/network.json", Description: "Docker bridge network, subnets, and DNS service aliases"},
		{Name: "python.json", Path: "config/python.json", Description: "Python runtime, virtualenv settings, and Data Engineering packages"},
		{Name: "java.json", Path: "config/java.json", Description: "Java OpenJDK versions, runtime compatibility, and JVM options"},
		{Name: "scala.json", Path: "config/scala.json", Description: "Scala language versions and SBT build tool matrix"},
		{Name: "notebook.json", Path: "config/notebook.json", Description: "JupyterLab and Apache Zeppelin versions and extensions"},
	}
	return configs, nil
}

// GetConfigFile reads and returns the raw JSON string of a configuration file.
func (s *Service) GetConfigFile(filename string) (string, error) {
	clean := filepath.Base(filepath.Clean(filename))
	if !strings.HasSuffix(clean, ".json") {
		return "", fmt.Errorf("invalid config file extension, must be .json")
	}

	pathsToTry := []string{
		filepath.Join("config", clean),
		filepath.Join(".", "config", clean),
	}
	if home, err := os.UserHomeDir(); err == nil {
		pathsToTry = append(pathsToTry, filepath.Join(home, ".deloc", "config", clean))
	}

	for _, p := range pathsToTry {
		data, err := os.ReadFile(p)
		if err == nil {
			return string(data), nil
		}
	}

	return "", fmt.Errorf("config file '%s' not found", clean)
}

// SaveConfigFile validates and writes raw JSON content back to a configuration file.
func (s *Service) SaveConfigFile(filename string, content string) error {
	clean := filepath.Base(filepath.Clean(filename))
	if !strings.HasSuffix(clean, ".json") {
		return fmt.Errorf("invalid config file extension, must be .json")
	}

	// Validate that content is valid JSON before writing
	var js any
	if err := json.Unmarshal([]byte(content), &js); err != nil {
		return fmt.Errorf("invalid JSON syntax: %w", err)
	}

	// Format nicely
	prettyJSON, err := json.MarshalIndent(js, "", "  ")
	if err != nil {
		prettyJSON = []byte(content)
	}

	targetPath := filepath.Join("config", clean)
	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	return os.WriteFile(targetPath, prettyJSON, 0644)
}

// GetAppSettings returns the stored global application settings.
func (s *Service) GetAppSettings() (*states.AppSettings, error) {
	if s.store == nil {
		return nil, fmt.Errorf("persistent store not initialized")
	}
	return s.store.GetAppSettings()
}

// syncRootVolumePathToConfigs scans config JSON files and updates default_data_dir
// so that all services dynamically reflect the configured root volume path: <rootVolumePath>/<serviceName>
func syncRootVolumePathToConfigs(rootVolumePath string) error {
	cleanRoot := strings.TrimSpace(rootVolumePath)
	if cleanRoot == "" {
		cleanRoot = "~/.deloc/data"
	}

	configDirs := []string{"config"}
	if home, err := os.UserHomeDir(); err == nil {
		configDirs = append(configDirs, filepath.Join(home, ".deloc", "config"))
	}

	for _, dir := range configDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
				continue
			}

			filePath := filepath.Join(dir, entry.Name())
			data, err := os.ReadFile(filePath)
			if err != nil || len(data) == 0 {
				continue
			}

			var rootMap map[string]any
			if err := json.Unmarshal(data, &rootMap); err != nil {
				continue
			}

			changed := false
			for svcKey, svcVal := range rootMap {
				svcMap, ok := svcVal.(map[string]any)
				if !ok {
					continue
				}
				runtimeMap, ok := svcMap["runtime"].(map[string]any)
				if !ok {
					continue
				}

				if currentDir, exists := runtimeMap["default_data_dir"]; exists {
					subFolder := svcKey
					if currentStr, ok := currentDir.(string); ok && currentStr != "" {
						base := filepath.Base(currentStr)
						if base != "" && base != "." && base != "/" {
							subFolder = base
						}
					}

					newDir := filepath.ToSlash(filepath.Join(cleanRoot, subFolder))
					if currentStr, ok := currentDir.(string); !ok || currentStr != newDir {
						runtimeMap["default_data_dir"] = newDir
						changed = true
					}
				}
			}

			// Also sync python.json venv_path to <cleanRoot>/python/deloc-env
			if entry.Name() == "python.json" {
				if envMap, ok := rootMap["environment"].(map[string]any); ok {
					targetVenv := filepath.ToSlash(filepath.Join(cleanRoot, "python", "deloc-env"))
					if curVenv, ok := envMap["venv_path"].(string); !ok || curVenv != targetVenv {
						envMap["venv_path"] = targetVenv
						changed = true
					}
				}
			}

			// Also sync java.json default_install_dir to <cleanRoot>/java
			if entry.Name() == "java.json" {
				if envMap, ok := rootMap["environment"].(map[string]any); ok {
					targetJavaDir := filepath.ToSlash(filepath.Join(cleanRoot, "java"))
					if curDir, ok := envMap["default_install_dir"].(string); !ok || curDir != targetJavaDir {
						envMap["default_install_dir"] = targetJavaDir
						changed = true
					}
				}
			}

			// Also sync scala.json default_install_dir to <cleanRoot>/scala and sbt to <cleanRoot>/scala/sbt
			if entry.Name() == "scala.json" {
				if envMap, ok := rootMap["environment"].(map[string]any); ok {
					targetScalaDir := filepath.ToSlash(filepath.Join(cleanRoot, "scala"))
					if curDir, ok := envMap["default_install_dir"].(string); !ok || curDir != targetScalaDir {
						envMap["default_install_dir"] = targetScalaDir
						changed = true
					}
				}
				if btMap, ok := rootMap["build_tool"].(map[string]any); ok {
					targetSbtDir := filepath.ToSlash(filepath.Join(cleanRoot, "scala", "sbt"))
					if curDir, ok := btMap["default_install_dir"].(string); !ok || curDir != targetSbtDir {
						btMap["default_install_dir"] = targetSbtDir
						changed = true
					}
				}
			}

			if changed {
				prettyJSON, err := json.MarshalIndent(rootMap, "", "  ")
				if err == nil {
					_ = os.WriteFile(filePath, append(prettyJSON, '\n'), 0644)
				}
			}
		}
	}

	return nil
}

// SaveAppSettings updates and stores global application settings in bbolt and syncs to config files.
func (s *Service) SaveAppSettings(settings states.AppSettings) error {
	if s.store == nil {
		return fmt.Errorf("persistent store not initialized")
	}
	if err := s.store.SaveAppSettings(&settings); err != nil {
		return err
	}

	// Update service JSON config files so default_data_dir reflects the root volume path
	_ = syncRootVolumePathToConfigs(settings.RootVolumePath)

	// Sync unstarted/auto services dataDir in bbolt
	cleanRoot := strings.TrimSpace(settings.RootVolumePath)
	if cleanRoot == "" {
		cleanRoot = "~/.deloc/data"
	}
	if state, err := s.store.GetServiceState("postgresql"); err == nil && state != nil {
		if state.Status != "Running" {
			state.DataDir = filepath.Join(cleanRoot, "postgres")
			_ = s.store.SaveServiceState("postgresql", state)
		}
	}
	if state, err := s.store.GetServiceState("mongodb"); err == nil && state != nil {
		if state.Status != "Running" {
			state.DataDir = filepath.Join(cleanRoot, "mongodb")
			_ = s.store.SaveServiceState("mongodb", state)
		}
	}

	// Update auto-configured python state to match new root volume path
	if pyState, err := s.store.GetPythonState(); err == nil && pyState != nil && pyState.ConfigType == "auto" {
		newVenv := filepath.Join(cleanRoot, "python", "deloc-env")
		pyState.ExecutablePath = filepath.Join(newVenv, "bin", "python")
		pyState.EnvPrefix = newVenv
		_ = s.store.SavePythonState(pyState)
		if s.ctx != nil {
			wailsRuntime.EventsEmit(s.ctx, "plugins:python:updated", pyState)
		}
	}

	// Update auto-configured scala state to match new root volume path
	if scState, err := s.store.GetScalaState(); err == nil && scState != nil && scState.ConfigType == "auto" {
		scState.InstallDir = filepath.Join(cleanRoot, "scala")
		_ = s.store.SaveScalaState(scState)
		if s.ctx != nil {
			wailsRuntime.EventsEmit(s.ctx, "plugins:scala:updated", scState)
		}
	}

	if s.ctx != nil {
		wailsRuntime.EventsEmit(s.ctx, "settings:updated", settings)
	}

	return nil
}

// EngineHealthStatus summarizes live local engine, network, state DB, and volume diagnostics.
type EngineHealthStatus struct {
	DockerConnected    bool   `json:"dockerConnected"`
	DockerVersion      string `json:"dockerVersion"`
	NetworkActive      bool   `json:"networkActive"`
	NetworkName        string `json:"networkName"`
	StateDBHealthy     bool   `json:"stateDbHealthy"`
	StateDBPath        string `json:"stateDbPath"`
	RootVolumeWritable bool   `json:"rootVolumeWritable"`
	RootVolumeSize     string `json:"rootVolumeSize"`
	RunningServices    int    `json:"runningServices"`
}

func formatByteSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func computeDirSize(root string) int64 {
	var total int64
	_ = filepath.Walk(root, func(_ string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		total += info.Size()
		return nil
	})
	return total
}

func checkDirWritable(dir string) bool {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return false
	}
	tmpFile := filepath.Join(dir, ".deloc_write_test")
	f, err := os.Create(tmpFile)
	if err != nil {
		return false
	}
	_ = f.Close()
	_ = os.Remove(tmpFile)
	return true
}

// GetEngineHealth performs live checks against Docker daemon, deloc-net, state.db, and root volume.
func (s *Service) GetEngineHealth() (*EngineHealthStatus, error) {
	status := &EngineHealthStatus{
		NetworkName: "deloc-net",
	}

	// 1. Docker Engine check
	if out, err := exec.Command("docker", "info", "--format", "{{.ServerVersion}}").Output(); err == nil {
		ver := strings.TrimSpace(string(out))
		if ver != "" {
			status.DockerConnected = true
			status.DockerVersion = ver
		}
	}

	// 2. DELoc bridge network check
	if status.DockerConnected {
		if err := exec.Command("docker", "network", "inspect", "deloc-net").Run(); err == nil {
			status.NetworkActive = true
		}
		// Count running DELoc containers
		if out, err := exec.Command("docker", "ps", "--filter", "name=deloc-", "--format", "{{.Names}}").Output(); err == nil {
			lines := strings.Split(strings.TrimSpace(string(out)), "\n")
			for _, l := range lines {
				if strings.TrimSpace(l) != "" {
					status.RunningServices++
				}
			}
		}
	}

	// 3. State DB check
	if home, err := os.UserHomeDir(); err == nil {
		dbPath := filepath.Join(home, ".deloc", states.DBFileName)
		status.StateDBPath = dbPath
		if fi, err := os.Stat(dbPath); err == nil && !fi.IsDir() {
			status.StateDBHealthy = true
		}
	}

	// 4. Root volume writability & disk usage
	rootVol := "~/.deloc/data"
	if s.store != nil {
		if settings, err := s.store.GetAppSettings(); err == nil && settings != nil && strings.TrimSpace(settings.RootVolumePath) != "" {
			rootVol = strings.TrimSpace(settings.RootVolumePath)
		}
	}
	expandedRoot := expandHomePath(rootVol)
	status.RootVolumeWritable = checkDirWritable(expandedRoot)
	status.RootVolumeSize = formatByteSize(computeDirSize(expandedRoot))

	return status, nil
}

// OpenFolder opens a host directory in the system's native file manager.
func (s *Service) OpenFolder(targetPath string) error {
	clean := strings.TrimSpace(targetPath)
	if clean == "" {
		clean = "~/.deloc"
	}
	expanded := expandHomePath(clean)
	if err := os.MkdirAll(expanded, 0755); err != nil {
		return fmt.Errorf("failed to access folder '%s': %w", expanded, err)
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", expanded)
	case "windows":
		cmd = exec.Command("explorer", expanded)
	default:
		cmd = exec.Command("xdg-open", expanded)
	}
	return cmd.Start()
}

// ResetAppCache clears in-memory registry/tag caches cleanly without touching persisted user data.
func (s *Service) ResetAppCache() error {
	s.mu.Lock()
	s.cache = make(map[string][]string)
	s.mu.Unlock()
	return nil
}

// ShutdownHook stops running DELoc service containers on app exit if StopContainersOnExit is enabled.
func (s *Service) ShutdownHook() {
	if s.store == nil {
		return
	}
	settings, err := s.store.GetAppSettings()
	if err != nil || settings == nil || !settings.StopContainersOnExit {
		return
	}
	for _, svc := range []string{"postgresql", "mongodb"} {
		if state, err := s.store.GetServiceState(svc); err == nil && state != nil && state.Status == "Running" {
			_, _ = s.StopService(svc)
		}
	}
}
