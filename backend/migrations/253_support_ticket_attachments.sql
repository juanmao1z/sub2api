CREATE TABLE IF NOT EXISTS support_ticket_attachments (
    id BIGSERIAL PRIMARY KEY,
    uploader_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    uploader_role VARCHAR(16) NOT NULL CHECK (uploader_role IN ('user', 'admin')),
    ticket_id BIGINT NULL REFERENCES support_tickets(id) ON DELETE CASCADE,
    message_id BIGINT NULL REFERENCES support_ticket_messages(id) ON DELETE CASCADE,
    file_name VARCHAR(255) NOT NULL,
    mime_type VARCHAR(64) NOT NULL,
    size_bytes BIGINT NOT NULL,
    width INT NOT NULL DEFAULT 0,
    height INT NOT NULL DEFAULT 0,
    content BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS support_ticket_attachments_ticket_msg_idx ON support_ticket_attachments (ticket_id, message_id);
CREATE INDEX IF NOT EXISTS support_ticket_attachments_pending_idx ON support_ticket_attachments (uploader_id, created_at) WHERE message_id IS NULL;
