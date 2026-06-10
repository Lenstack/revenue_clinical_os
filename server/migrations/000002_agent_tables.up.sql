-- =============================================================================
-- Migration 000002: Agent Tables — agent_tasks, agent_memory, agent_memory_entries
-- =============================================================================

-- ── agent_tasks: Core task aggregate for all agents ─────────────────────────
CREATE TABLE agent_tasks (
    id              UUID              PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID              NOT NULL,
    agent_name      VARCHAR(50)       NOT NULL,
    task_type       VARCHAR(100)      NOT NULL,
    status          agent_task_status NOT NULL DEFAULT 'PENDING',
    priority        VARCHAR(20)       NOT NULL DEFAULT 'NORMAL',
    input           JSONB             NOT NULL,
    output          JSONB,
    execution_plan  JSONB,
    actions         JSONB             NOT NULL DEFAULT '[]',
    reflections     JSONB             NOT NULL DEFAULT '[]',
    escalation_info JSONB,
    retry_count     INT               NOT NULL DEFAULT 0,
    max_retries     INT               NOT NULL DEFAULT 3,
    tokens_used     INT               NOT NULL DEFAULT 0,
    cost_usd        DECIMAL(10,6),
    correlation_id  VARCHAR(100),
    scheduled_at    TIMESTAMPTZ,
    started_at      TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ,
    deadline        TIMESTAMPTZ,
    created_at      TIMESTAMPTZ       NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ       NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_agent_tasks_clinic_agent ON agent_tasks(clinic_id, agent_name);
CREATE INDEX idx_agent_tasks_status       ON agent_tasks(status, scheduled_at)
    WHERE status IN ('PENDING', 'QUEUED');
CREATE INDEX idx_agent_tasks_correlation  ON agent_tasks(correlation_id)
    WHERE correlation_id IS NOT NULL;

SELECT fn_create_updated_at_trigger('agent_tasks');

-- ── agent_memory: Per-agent, per-subject memory store ───────────────────────
CREATE TABLE agent_memory (
    id           UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id    UUID         NOT NULL,
    agent_name   VARCHAR(50)  NOT NULL,
    subject_id   VARCHAR(100) NOT NULL,
    subject_type VARCHAR(50)  NOT NULL,
    short_term   JSONB        NOT NULL DEFAULT '{}',
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, agent_name, subject_id, subject_type)
);

-- ── agent_memory_entries: Long-term memory with embeddings ──────────────────
CREATE TABLE agent_memory_entries (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    memory_id  UUID         NOT NULL REFERENCES agent_memory(id) ON DELETE CASCADE,
    content    TEXT         NOT NULL,
    embedding  vector(1536),
    metadata   JSONB        NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_agent_memory_ivf ON agent_memory_entries
    USING ivfflat(embedding vector_cosine_ops) WITH (lists = 100);
