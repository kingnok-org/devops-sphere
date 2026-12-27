-- DevOps 平台初始化表结构（PostgreSQL）
-- 默认开发模式由 GORM AutoMigrate 自动建表；生产环境可使用 golang-migrate 执行本文件

CREATE TABLE IF NOT EXISTS users (
    id            BIGSERIAL PRIMARY KEY,
    username      VARCHAR(64) NOT NULL UNIQUE,
    email         VARCHAR(128),
    nickname      VARCHAR(64),
    password      VARCHAR(255) NOT NULL,
    status        INTEGER DEFAULT 1,
    last_login_at TIMESTAMPTZ,
    created_at    TIMESTAMPTZ DEFAULT now(),
    updated_at    TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_users_email ON users (email);

CREATE TABLE IF NOT EXISTS roles (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(64) NOT NULL,
    code        VARCHAR(64) NOT NULL UNIQUE,
    description VARCHAR(255),
    created_at  TIMESTAMPTZ DEFAULT now(),
    updated_at  TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE IF NOT EXISTS permissions (
    id         BIGSERIAL PRIMARY KEY,
    code       VARCHAR(64) NOT NULL UNIQUE,
    name       VARCHAR(64) NOT NULL,
    type       VARCHAR(16) DEFAULT 'api',
    path       VARCHAR(128),
    icon       VARCHAR(64),
    parent_id  BIGINT DEFAULT 0,
    sort       INTEGER DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE IF NOT EXISTS user_roles (
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role_id BIGINT NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id       BIGINT NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    permission_id BIGINT NOT NULL REFERENCES permissions (id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE IF NOT EXISTS projects (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(128) NOT NULL,
    key         VARCHAR(64) NOT NULL UNIQUE,
    description VARCHAR(512),
    git_url     VARCHAR(255),
    owner_id    BIGINT,
    created_at  TIMESTAMPTZ DEFAULT now(),
    updated_at  TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE IF NOT EXISTS project_members (
    id         BIGSERIAL PRIMARY KEY,
    project_id BIGINT NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    user_id    BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role       VARCHAR(32) DEFAULT 'developer',
    created_at TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_project_members_project_id ON project_members (project_id);
CREATE INDEX IF NOT EXISTS idx_project_members_user_id ON project_members (user_id);

CREATE TABLE IF NOT EXISTS environments (
    id          BIGSERIAL PRIMARY KEY,
    project_id  BIGINT NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    name        VARCHAR(64) NOT NULL,
    type        VARCHAR(16) DEFAULT 'dev',
    cluster     VARCHAR(128),
    namespace   VARCHAR(128),
    description VARCHAR(255),
    created_at  TIMESTAMPTZ DEFAULT now(),
    updated_at  TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_environments_project_id ON environments (project_id);

CREATE TABLE IF NOT EXISTS pipelines (
    id            BIGSERIAL PRIMARY KEY,
    project_id    BIGINT NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    name          VARCHAR(128) NOT NULL,
    description   VARCHAR(512),
    trigger_type  VARCHAR(16) DEFAULT 'manual',
    cron_expr     VARCHAR(64),
    webhook_token VARCHAR(64),
    enabled       BOOLEAN DEFAULT true,
    created_at    TIMESTAMPTZ DEFAULT now(),
    updated_at    TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_pipelines_project_id ON pipelines (project_id);

CREATE TABLE IF NOT EXISTS pipeline_stages (
    id          BIGSERIAL PRIMARY KEY,
    pipeline_id BIGINT NOT NULL REFERENCES pipelines (id) ON DELETE CASCADE,
    name        VARCHAR(64) NOT NULL,
    sort        INTEGER DEFAULT 0,
    parallel    BOOLEAN DEFAULT false
);
CREATE INDEX IF NOT EXISTS idx_pipeline_stages_pipeline_id ON pipeline_stages (pipeline_id);

CREATE TABLE IF NOT EXISTS pipeline_tasks (
    id            BIGSERIAL PRIMARY KEY,
    stage_id      BIGINT NOT NULL REFERENCES pipeline_stages (id) ON DELETE CASCADE,
    name          VARCHAR(64) NOT NULL,
    type          VARCHAR(32) DEFAULT 'shell',
    command       TEXT,
    work_dir      VARCHAR(255),
    image         VARCHAR(128),
    sort          INTEGER DEFAULT 0,
    allow_failure BOOLEAN DEFAULT false
);
CREATE INDEX IF NOT EXISTS idx_pipeline_tasks_stage_id ON pipeline_tasks (stage_id);

CREATE TABLE IF NOT EXISTS pipeline_runs (
    id           BIGSERIAL PRIMARY KEY,
    pipeline_id  BIGINT NOT NULL REFERENCES pipelines (id) ON DELETE CASCADE,
    project_id   BIGINT NOT NULL,
    number       INTEGER NOT NULL,
    status       VARCHAR(16) DEFAULT 'pending',
    trigger_type VARCHAR(16) DEFAULT 'manual',
    triggered_by VARCHAR(64),
    branch       VARCHAR(64),
    commit       VARCHAR(64),
    started_at   TIMESTAMPTZ,
    finished_at  TIMESTAMPTZ,
    duration_ms  BIGINT DEFAULT 0,
    created_at   TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_pipeline_runs_pipeline_id ON pipeline_runs (pipeline_id);
CREATE INDEX IF NOT EXISTS idx_pipeline_runs_project_id ON pipeline_runs (project_id);
CREATE INDEX IF NOT EXISTS idx_pipeline_runs_status ON pipeline_runs (status);

CREATE TABLE IF NOT EXISTS build_logs (
    id         BIGSERIAL PRIMARY KEY,
    run_id     BIGINT NOT NULL REFERENCES pipeline_runs (id) ON DELETE CASCADE,
    stage      VARCHAR(64),
    task       VARCHAR(64),
    stream     VARCHAR(16),
    content    TEXT,
    created_at TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_build_logs_run_id ON build_logs (run_id);

CREATE TABLE IF NOT EXISTS deployments (
    id              BIGSERIAL PRIMARY KEY,
    project_id      BIGINT NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    environment_id  BIGINT NOT NULL REFERENCES environments (id) ON DELETE CASCADE,
    pipeline_run_id BIGINT DEFAULT 0,
    artifact_id     BIGINT DEFAULT 0,
    version         VARCHAR(64) NOT NULL,
    deploy_type     VARCHAR(16) DEFAULT 'docker',
    status          VARCHAR(16) DEFAULT 'pending',
    operator_id     BIGINT DEFAULT 0,
    operator_name   VARCHAR(64),
    approver_id     BIGINT DEFAULT 0,
    approver_name   VARCHAR(64),
    approved_at     TIMESTAMPTZ,
    rollback_from   BIGINT DEFAULT 0,
    remark          VARCHAR(512),
    created_at      TIMESTAMPTZ DEFAULT now(),
    updated_at      TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_deployments_project_id ON deployments (project_id);
CREATE INDEX IF NOT EXISTS idx_deployments_environment_id ON deployments (environment_id);
CREATE INDEX IF NOT EXISTS idx_deployments_status ON deployments (status);

CREATE TABLE IF NOT EXISTS artifacts (
    id              BIGSERIAL PRIMARY KEY,
    project_id      BIGINT NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    pipeline_run_id BIGINT DEFAULT 0,
    name            VARCHAR(128) NOT NULL,
    version         VARCHAR(64),
    file_path       VARCHAR(255),
    size            BIGINT DEFAULT 0,
    checksum        VARCHAR(64),
    created_by      VARCHAR(64),
    created_at      TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_artifacts_project_id ON artifacts (project_id);

CREATE TABLE IF NOT EXISTS config_items (
    id             BIGSERIAL PRIMARY KEY,
    project_id     BIGINT NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    environment_id BIGINT DEFAULT 0,
    config_key     VARCHAR(128) NOT NULL,
    config_value   TEXT,
    is_secret      BOOLEAN DEFAULT true,
    description    VARCHAR(255),
    created_at     TIMESTAMPTZ DEFAULT now(),
    updated_at     TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_config_items_project_id ON config_items (project_id);
CREATE INDEX IF NOT EXISTS idx_config_items_environment_id ON config_items (environment_id);

CREATE TABLE IF NOT EXISTS alert_rules (
    id         BIGSERIAL PRIMARY KEY,
    project_id BIGINT NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    name       VARCHAR(128) NOT NULL,
    metric     VARCHAR(32) NOT NULL,
    operator   VARCHAR(8) DEFAULT 'gt',
    threshold  DOUBLE PRECISION DEFAULT 0,
    level      VARCHAR(16) DEFAULT 'warning',
    channels   VARCHAR(255),
    enabled    BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_alert_rules_project_id ON alert_rules (project_id);

CREATE TABLE IF NOT EXISTS alert_records (
    id          BIGSERIAL PRIMARY KEY,
    rule_id     BIGINT NOT NULL,
    project_id  BIGINT NOT NULL,
    rule_name   VARCHAR(128),
    metric      VARCHAR(32),
    level       VARCHAR(16),
    message     VARCHAR(512),
    value       DOUBLE PRECISION DEFAULT 0,
    status      VARCHAR(16) DEFAULT 'firing',
    fired_at    TIMESTAMPTZ DEFAULT now(),
    resolved_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_alert_records_rule_id ON alert_records (rule_id);
CREATE INDEX IF NOT EXISTS idx_alert_records_project_id ON alert_records (project_id);

-- 部署管理 → 镜像管理：项目镜像记录
CREATE TABLE IF NOT EXISTS project_images (
    id              BIGSERIAL PRIMARY KEY,
    project_id      BIGINT NOT NULL,
    pipeline_run_id BIGINT,
    name            VARCHAR(128) NOT NULL,
    repository      VARCHAR(255),
    tag             VARCHAR(64) NOT NULL,
    digest          VARCHAR(128),
    size            BIGINT DEFAULT 0,
    description     VARCHAR(255),
    created_by      VARCHAR(64),
    created_at      TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_project_images_project_id ON project_images (project_id);
