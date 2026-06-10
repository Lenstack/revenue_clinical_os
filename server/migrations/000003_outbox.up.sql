-- =============================================================================
-- Migration 000003: Transactional Outbox for Event-Driven Architecture
-- =============================================================================

CREATE TABLE outbox_events (
    id             UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id      UUID,
    aggregate_type VARCHAR(100)  NOT NULL,
    aggregate_id   UUID          NOT NULL,
    event_type     VARCHAR(200)  NOT NULL,
    payload        JSONB         NOT NULL,
    headers        JSONB         NOT NULL DEFAULT '{}',
    status         outbox_status NOT NULL DEFAULT 'PENDING',
    attempts       INT           NOT NULL DEFAULT 0,
    next_retry_at  TIMESTAMPTZ,
    processed_at   TIMESTAMPTZ,
    created_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_outbox_pending ON outbox_events(status, next_retry_at)
    WHERE status = 'PENDING';
