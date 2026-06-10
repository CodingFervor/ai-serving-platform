package model

import "time"

type Tenant struct {
	ID               int64     `json:"id"`
	Name             string    `json:"name"`
	Code             string    `json:"code"`
	Plan             string    `json:"plan"`
	MaxModels        int       `json:"max_models"`
	MaxRequestsPerDay int64    `json:"max_requests_per_day"`
	MaxGPUHours      int       `json:"max_gpu_hours"`
	Status           string    `json:"status"`
}

type User struct {
	ID int64 `json:"id"`; TenantID int64 `json:"tenant_id"`; Username string `json:"username"`
	Password string `json:"-"`; Name string `json:"name"`; Role string `json:"role"`; Status string `json:"status"`
}

type Model struct {
	ID           int64     `json:"id"`
	TenantID     int64     `json:"tenant_id"`
	Name         string    `json:"name"`
	Version      string    `json:"version"`
	Framework    string    `json:"framework"`
	TaskType     string    `json:"task_type"`
	ModelPath    string    `json:"model_path"`
	Config       string    `json:"config"`
	InputSchema  string    `json:"input_schema"`
	OutputSchema string    `json:"output_schema"`
	Description  string    `json:"description"`
	Tags         string    `json:"tags"`
	SizeBytes    int64     `json:"size_bytes"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type Deployment struct {
	ID              int64     `json:"id"`
	TenantID        int64     `json:"tenant_id"`
	ModelID         int64     `json:"model_id"`
	Name            string    `json:"name"`
	Endpoint        string    `json:"endpoint"`
	Replicas        int       `json:"replicas"`
	MinReplicas     int       `json:"min_replicas"`
	MaxReplicas     int       `json:"max_replicas"`
	ResourceConfig  string    `json:"resource_config"`
	AutoscaleConfig string    `json:"autoscale_config"`
	Status          string    `json:"status"`
	HealthStatus    string    `json:"health_status"`
	CreatedAt       time.Time `json:"created_at"`
}

type DeploymentInstance struct {
	ID            int64      `json:"id"`
	DeploymentID  int64      `json:"deployment_id"`
	InstanceID    string     `json:"instance_id"`
	Host          string     `json:"host"`
	Port          int        `json:"port"`
	Status        string     `json:"status"`
	GPUType       string     `json:"gpu_type"`
	GPUCount      int        `json:"gpu_count"`
	MemoryMB      int        `json:"memory_mb"`
	CPUCores      float64    `json:"cpu_cores"`
	RequestsServed int64     `json:"requests_served"`
	AvgLatencyMs  float64    `json:"avg_latency_ms"`
}

type InferenceLog struct {
	ID              int64     `json:"id"`
	TenantID        int64     `json:"tenant_id"`
	DeploymentID    *int64    `json:"deployment_id"`
	ModelID         *int64    `json:"model_id"`
	RequestID       string    `json:"request_id"`
	Endpoint        string    `json:"endpoint"`
	InputTokens     int       `json:"input_tokens"`
	OutputTokens    int       `json:"output_tokens"`
	LatencyMs       float64   `json:"latency_ms"`
	StatusCode      int       `json:"status_code"`
	ErrorMessage    string    `json:"error_message"`
	CacheHit        bool      `json:"cache_hit"`
	CreatedAt       time.Time `json:"created_at"`
}

type Evaluation struct {
	ID         int64      `json:"id"`
	TenantID   int64      `json:"tenant_id"`
	ModelID    int64      `json:"model_id"`
	Name       string     `json:"name"`
	Dataset    string     `json:"dataset"`
	Metrics    string     `json:"metrics"`
	Results    string     `json:"results"`
	Status     string     `json:"status"`
	StartedAt  *time.Time `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

type ABTest struct {
	ID                   int64      `json:"id"`
	TenantID             int64      `json:"tenant_id"`
	Name                 string     `json:"name"`
	Description          string     `json:"description"`
	ControlDeploymentID  int64      `json:"control_deployment_id"`
	VariantDeploymentID  int64      `json:"variant_deployment_id"`
	TrafficSplit         float64    `json:"traffic_split"`
	Metric               string     `json:"metric"`
	Status               string     `json:"status"`
	Winner               string     `json:"winner"`
	StartedAt            *time.Time `json:"started_at"`
	EndedAt              *time.Time `json:"ended_at"`
	CreatedAt            time.Time  `json:"created_at"`
}

type APIKey struct {
	ID         int64      `json:"id"`
	TenantID   int64      `json:"tenant_id"`
	Name       string     `json:"name"`
	APIKey     string     `json:"api_key"`
	RateLimit  int        `json:"rate_limit"`
	DailyQuota int64      `json:"daily_quota"`
	ExpiresAt  *time.Time `json:"expires_at"`
	Status     string     `json:"status"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
}
