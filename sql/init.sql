-- AI Serving Platform - Database Schema
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE tenants (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    code VARCHAR(50) UNIQUE NOT NULL,
    plan VARCHAR(20) DEFAULT 'free',
    max_models INT DEFAULT 10,
    max_requests_per_day BIGINT DEFAULT 10000,
    max_gpu_hours INT DEFAULT 0,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    username VARCHAR(50) NOT NULL,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(100), email VARCHAR(100), phone VARCHAR(30),
    role VARCHAR(20) DEFAULT 'developer',
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, username)
);

-- AI模型
CREATE TABLE models (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    name VARCHAR(200) NOT NULL,
    version VARCHAR(50) NOT NULL,
    framework VARCHAR(30) NOT NULL CHECK (framework IN ('pytorch','tensorflow','onnx','tensorrt','openvino','tflite','custom')),
    task_type VARCHAR(30) NOT NULL CHECK (task_type IN ('text_generation','text_classification','text_embedding','image_classification','image_generation','object_detection','speech_recognition','translation','summarization','question_answering','ner','sentiment','custom')),
    model_path VARCHAR(500),
    config JSONB,
    input_schema JSONB,
    output_schema JSONB,
    description TEXT,
    tags JSONB,
    size_bytes BIGINT DEFAULT 0,
    status VARCHAR(20) DEFAULT 'registered' CHECK (status IN ('registered','loading','ready','unloading','error','deprecated')),
    created_by BIGINT REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, name, version)
);

-- 模型部署 (运行实例)
CREATE TABLE deployments (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    model_id BIGINT NOT NULL REFERENCES models(id),
    name VARCHAR(200) NOT NULL,
    endpoint VARCHAR(500),
    replicas INT DEFAULT 1,
    min_replicas INT DEFAULT 1,
    max_replicas INT DEFAULT 5,
    resource_config JSONB,
    autoscale_config JSONB,
    environment JSONB,
    status VARCHAR(20) DEFAULT 'stopped' CHECK (status IN ('stopped','deploying','running','scaling','error','terminated')),
    health_status VARCHAR(20) DEFAULT 'unknown',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, name)
);
CREATE INDEX idx_deployments_model ON deployments(model_id);
CREATE INDEX idx_deployments_status ON deployments(status);

-- 部署实例
CREATE TABLE deployment_instances (
    id BIGSERIAL PRIMARY KEY,
    deployment_id BIGINT NOT NULL REFERENCES deployments(id) ON DELETE CASCADE,
    instance_id VARCHAR(100) NOT NULL,
    host VARCHAR(200),
    port INT,
    status VARCHAR(20) DEFAULT 'starting',
    gpu_type VARCHAR(50),
    gpu_count INT DEFAULT 0,
    memory_mb INT DEFAULT 0,
    cpu_cores DECIMAL(5,2) DEFAULT 0,
    requests_served BIGINT DEFAULT 0,
    avg_latency_ms DECIMAL(10,2) DEFAULT 0,
    last_health_check TIMESTAMP,
    started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(deployment_id, instance_id)
);

-- 推理请求日志
CREATE TABLE inference_logs (
    id BIGSERIAL BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    deployment_id BIGINT REFERENCES deployments(id),
    model_id BIGINT REFERENCES models(id),
    request_id VARCHAR(64) NOT NULL,
    endpoint VARCHAR(500),
    input_tokens INT DEFAULT 0,
    output_tokens INT DEFAULT 0,
    input_size_bytes BIGINT DEFAULT 0,
    output_size_bytes BIGINT DEFAULT 0,
    latency_ms DECIMAL(10,2),
    prefill_latency_ms DECIMAL(10,2),
    decode_latency_ms DECIMAL(10,2),
    status_code INT NOT NULL,
    error_message TEXT,
    cache_hit BOOLEAN DEFAULT FALSE,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_inference_logs_time ON inference_logs(created_at);
CREATE INDEX idx_inference_logs_tenant ON inference_logs(tenant_id);
CREATE INDEX idx_inference_logs_model ON inference_logs(model_id);

-- 模型评估
CREATE TABLE evaluations (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    model_id BIGINT NOT NULL REFERENCES models(id),
    name VARCHAR(200) NOT NULL,
    dataset VARCHAR(200),
    metrics JSONB,
    benchmark_config JSONB,
    results JSONB,
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending','running','completed','failed')),
    started_at TIMESTAMP,
    finished_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_evals_model ON evaluations(model_id);

-- A/B测试
CREATE TABLE ab_tests (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    name VARCHAR(200) NOT NULL,
    description TEXT,
    control_deployment_id BIGINT REFERENCES deployments(id),
    variant_deployment_id BIGINT REFERENCES deployments(id),
    traffic_split DECIMAL(5,2) DEFAULT 50.00,
    metric VARCHAR(50) DEFAULT 'latency',
    status VARCHAR(20) DEFAULT 'draft' CHECK (status IN ('draft','running','completed','cancelled')),
    winner VARCHAR(20),
    started_at TIMESTAMP,
    ended_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- API密钥
CREATE TABLE api_keys (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    name VARCHAR(200) NOT NULL,
    api_key VARCHAR(64) UNIQUE NOT NULL,
    allowed_deployments JSONB,
    rate_limit INT DEFAULT 100,
    daily_quota BIGINT DEFAULT 10000,
    expires_at TIMESTAMP,
    status VARCHAR(20) DEFAULT 'active',
    last_used_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_api_keys_key ON api_keys(api_key);

-- 使用量统计 (按小时)
CREATE TABLE usage_hourly (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    model_id BIGINT REFERENCES models(id),
    deployment_id BIGINT REFERENCES deployments(id),
    hour TIMESTAMP NOT NULL,
    total_requests BIGINT DEFAULT 0,
    success_requests BIGINT DEFAULT 0,
    error_requests BIGINT DEFAULT 0,
    total_input_tokens BIGINT DEFAULT 0,
    total_output_tokens BIGINT DEFAULT 0,
    total_latency_ms BIGINT DEFAULT 0,
    avg_latency_ms DECIMAL(10,2),
    p95_latency_ms DECIMAL(10,2),
    p99_latency_ms DECIMAL(10,2),
    cache_hits BIGINT DEFAULT 0,
    total_input_bytes BIGINT DEFAULT 0,
    total_output_bytes BIGINT DEFAULT 0,
    gpu_seconds DECIMAL(10,2) DEFAULT 0,
    UNIQUE(tenant_id, model_id, deployment_id, hour)
);
CREATE INDEX idx_usage_hour ON usage_hourly(hour);

-- 告警规则
CREATE TABLE alert_rules (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES tenants(id),
    deployment_id BIGINT REFERENCES deployments(id),
    name VARCHAR(200) NOT NULL,
    metric VARCHAR(50) NOT NULL CHECK (metric IN ('latency_p99','error_rate','throughput','gpu_utilization','memory_usage','queue_depth')),
    condition VARCHAR(10) NOT NULL,
    threshold DECIMAL(15,2) NOT NULL,
    window_minutes INT DEFAULT 5,
    channels JSONB,
    enabled BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
