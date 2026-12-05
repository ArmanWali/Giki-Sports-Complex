-- +goose Up
-- Module 5 (FR-05, QR-02): Explicit financial permissions (cashier authority)
-- modeled separately from general roles so sports_director/super_admin do not
-- automatically inherit cash-collection authority.

CREATE TABLE IF NOT EXISTS giki_sports.user_permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    permission VARCHAR(64) NOT NULL,
    granted_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT fk_user_permissions_user FOREIGN KEY (user_id) REFERENCES giki_sports.users(id) ON DELETE RESTRICT,
    CONSTRAINT fk_user_permissions_granted_by FOREIGN KEY (granted_by) REFERENCES giki_sports.users(id) ON DELETE SET NULL,
    CONSTRAINT uq_user_permissions_user_perm UNIQUE (user_id, permission),
    CONSTRAINT chk_user_permissions_valid CHECK (permission IN ('cashier'))
);

CREATE INDEX IF NOT EXISTS idx_user_permissions_user_id
    ON giki_sports.user_permissions(user_id);

-- +goose Down
DROP TABLE IF EXISTS giki_sports.user_permissions RESTRICT;
