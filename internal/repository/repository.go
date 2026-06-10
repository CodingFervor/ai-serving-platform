package repository

import (
	"database/sql"
	"github.com/CodingFervor/ai-serving-platform/internal/model"
)

type Repository struct{ db *sql.DB }
func New(db *sql.DB) *Repository { return &Repository{db: db} }

func (r *Repository) ListModels(tenantID int64) ([]model.Model, error) {
	rows, err := r.db.Query("SELECT id,tenant_id,name,version,framework,task_type,description,size_bytes,status,created_at FROM models WHERE tenant_id=$1 ORDER BY id", tenantID)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.Model
	for rows.Next() {
		var m model.Model
		rows.Scan(&m.ID, &m.TenantID, &m.Name, &m.Version, &m.Framework, &m.TaskType, &m.Description, &m.SizeBytes, &m.Status, &m.CreatedAt)
		items = append(items, m)
	}
	return items, nil
}

func (r *Repository) CreateModel(m *model.Model) error {
	return r.db.QueryRow("INSERT INTO models (tenant_id,name,version,framework,task_type,model_path,config,input_schema,output_schema,description,tags) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id",
		m.TenantID, m.Name, m.Version, m.Framework, m.TaskType, m.ModelPath, m.Config, m.InputSchema, m.OutputSchema, m.Description, m.Tags).Scan(&m.ID)
}

func (r *Repository) GetModel(id int64) (*model.Model, error) {
	m := &model.Model{}
	err := r.db.QueryRow("SELECT id,tenant_id,name,version,framework,task_type,model_path,config,input_schema,output_schema,description,tags,size_bytes,status,created_at FROM models WHERE id=$1", id).
		Scan(&m.ID, &m.TenantID, &m.Name, &m.Version, &m.Framework, &m.TaskType, &m.ModelPath, &m.Config, &m.InputSchema, &m.OutputSchema, &m.Description, &m.Tags, &m.SizeBytes, &m.Status, &m.CreatedAt)
	return m, err
}

func (r *Repository) UpdateModelStatus(id int64, status string) error {
	_, err := r.db.Exec("UPDATE models SET status=$1, updated_at=NOW() WHERE id=$2", status, id)
	return err
}

func (r *Repository) DeleteModel(id int64) error {
	_, err := r.db.Exec("DELETE FROM models WHERE id=$1", id)
	return err
}

func (r *Repository) ListDeployments(tenantID int64) ([]model.Deployment, error) {
	rows, err := r.db.Query("SELECT id,tenant_id,model_id,name,endpoint,replicas,min_replicas,max_replicas,status,health_status,created_at FROM deployments WHERE tenant_id=$1 ORDER BY id", tenantID)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.Deployment
	for rows.Next() {
		var d model.Deployment
		rows.Scan(&d.ID, &d.TenantID, &d.ModelID, &d.Name, &d.Endpoint, &d.Replicas, &d.MinReplicas, &d.MaxReplicas, &d.Status, &d.HealthStatus, &d.CreatedAt)
		items = append(items, d)
	}
	return items, nil
}

func (r *Repository) CreateDeployment(d *model.Deployment) error {
	return r.db.QueryRow("INSERT INTO deployments (tenant_id,model_id,name,endpoint,replicas,min_replicas,max_replicas,resource_config,autoscale_config) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id",
		d.TenantID, d.ModelID, d.Name, d.Endpoint, d.Replicas, d.MinReplicas, d.MaxReplicas, d.ResourceConfig, d.AutoscaleConfig).Scan(&d.ID)
}

func (r *Repository) GetDeployment(id int64) (*model.Deployment, error) {
	d := &model.Deployment{}
	err := r.db.QueryRow("SELECT id,tenant_id,model_id,name,endpoint,replicas,min_replicas,max_replicas,resource_config,status,health_status,created_at FROM deployments WHERE id=$1", id).
		Scan(&d.ID, &d.TenantID, &d.ModelID, &d.Name, &d.Endpoint, &d.Replicas, &d.MinReplicas, &d.MaxReplicas, &d.ResourceConfig, &d.Status, &d.HealthStatus, &d.CreatedAt)
	return d, err
}

func (r *Repository) UpdateDeploymentStatus(id int64, status string) error {
	_, err := r.db.Exec("UPDATE deployments SET status=$1, updated_at=NOW() WHERE id=$2", status, id)
	return err
}

func (r *Repository) DeleteDeployment(id int64) error {
	_, err := r.db.Exec("DELETE FROM deployments WHERE id=$1", id)
	return err
}

func (r *Repository) ListDeploymentInstances(deploymentID int64) ([]model.DeploymentInstance, error) {
	rows, err := r.db.Query("SELECT id,deployment_id,instance_id,host,port,status,gpu_type,gpu_count,memory_mb,cpu_cores,requests_served,avg_latency_ms FROM deployment_instances WHERE deployment_id=$1", deploymentID)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.DeploymentInstance
	for rows.Next() {
		var i model.DeploymentInstance
		rows.Scan(&i.ID, &i.DeploymentID, &i.InstanceID, &i.Host, &i.Port, &i.Status, &i.GPUType, &i.GPUCount, &i.MemoryMB, &i.CPUCores, &i.RequestsServed, &i.AvgLatencyMs)
		items = append(items, i)
	}
	return items, nil
}

func (r *Repository) ListInferenceLogs(tenantID int64, limit int) ([]model.InferenceLog, error) {
	if limit <= 0 { limit = 100 }
	rows, err := r.db.Query("SELECT id,tenant_id,deployment_id,model_id,request_id,endpoint,input_tokens,output_tokens,latency_ms,status_code,cache_hit,created_at FROM inference_logs WHERE tenant_id=$1 ORDER BY id DESC LIMIT $2", tenantID, limit)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.InferenceLog
	for rows.Next() {
		var l model.InferenceLog
		rows.Scan(&l.ID, &l.TenantID, &l.DeploymentID, &l.ModelID, &l.RequestID, &l.Endpoint, &l.InputTokens, &l.OutputTokens, &l.LatencyMs, &l.StatusCode, &l.CacheHit, &l.CreatedAt)
		items = append(items, l)
	}
	return items, nil
}

func (r *Repository) ListEvaluations(tenantID int64) ([]model.Evaluation, error) {
	rows, err := r.db.Query("SELECT id,tenant_id,model_id,name,dataset,status,started_at,finished_at,created_at FROM evaluations WHERE tenant_id=$1 ORDER BY id DESC", tenantID)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.Evaluation
	for rows.Next() {
		var e model.Evaluation
		rows.Scan(&e.ID, &e.TenantID, &e.ModelID, &e.Name, &e.Dataset, &e.Status, &e.StartedAt, &e.FinishedAt, &e.CreatedAt)
		items = append(items, e)
	}
	return items, nil
}

func (r *Repository) CreateEvaluation(e *model.Evaluation) error {
	return r.db.QueryRow("INSERT INTO evaluations (tenant_id,model_id,name,dataset,benchmark_config) VALUES ($1,$2,$3,$4,$5) RETURNING id",
		e.TenantID, e.ModelID, e.Name, e.Dataset, e.Metrics).Scan(&e.ID)
}

func (r *Repository) ListABTests(tenantID int64) ([]model.ABTest, error) {
	rows, err := r.db.Query("SELECT id,tenant_id,name,description,control_deployment_id,variant_deployment_id,traffic_split,metric,status,winner,created_at FROM ab_tests WHERE tenant_id=$1 ORDER BY id", tenantID)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.ABTest
	for rows.Next() {
		var ab model.ABTest
		rows.Scan(&ab.ID, &ab.TenantID, &ab.Name, &ab.Description, &ab.ControlDeploymentID, &ab.VariantDeploymentID, &ab.TrafficSplit, &ab.Metric, &ab.Status, &ab.Winner, &ab.CreatedAt)
		items = append(items, ab)
	}
	return items, nil
}

func (r *Repository) CreateABTest(ab *model.ABTest) error {
	return r.db.QueryRow("INSERT INTO ab_tests (tenant_id,name,description,control_deployment_id,variant_deployment_id,traffic_split,metric) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id",
		ab.TenantID, ab.Name, ab.Description, ab.ControlDeploymentID, ab.VariantDeploymentID, ab.TrafficSplit, ab.Metric).Scan(&ab.ID)
}

func (r *Repository) ListAPIKeys(tenantID int64) ([]model.APIKey, error) {
	rows, err := r.db.Query("SELECT id,tenant_id,name,api_key,rate_limit,daily_quota,status,last_used_at,created_at FROM api_keys WHERE tenant_id=$1 ORDER BY id", tenantID)
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.APIKey
	for rows.Next() {
		var k model.APIKey
		rows.Scan(&k.ID, &k.TenantID, &k.Name, &k.APIKey, &k.RateLimit, &k.DailyQuota, &k.Status, &k.LastUsedAt, &k.CreatedAt)
		items = append(items, k)
	}
	return items, nil
}

func (r *Repository) CreateAPIKey(k *model.APIKey) error {
	return r.db.QueryRow("INSERT INTO api_keys (tenant_id,name,api_key,rate_limit,daily_quota,expires_at) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id",
		k.TenantID, k.Name, k.APIKey, k.RateLimit, k.DailyQuota, k.ExpiresAt).Scan(&k.ID)
}

func (r *Repository) ListTenants() ([]model.Tenant, error) {
	rows, err := r.db.Query("SELECT id,name,code,plan,max_models,max_requests_per_day,max_gpu_hours,status FROM tenants ORDER BY id")
	if err != nil { return nil, err }
	defer rows.Close()
	var items []model.Tenant
	for rows.Next() {
		var t model.Tenant
		rows.Scan(&t.ID, &t.Name, &t.Code, &t.Plan, &t.MaxModels, &t.MaxRequestsPerDay, &t.MaxGPUHours, &t.Status)
		items = append(items, t)
	}
	return items, nil
}
