CREATE TABLE shifts (
    id VARCHAR(36) NOT NULL,
    cashier_id VARCHAR(36) NOT NULL,
    opened_at DATETIME NOT NULL,
    closed_at DATETIME NULL,
    opening_cash BIGINT NOT NULL DEFAULT 0,
    closing_cash BIGINT NULL,
    total_transactions BIGINT NOT NULL DEFAULT 0,
    status ENUM('open','closed') NOT NULL DEFAULT 'open',
    notes TEXT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    FOREIGN KEY (cashier_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE INDEX idx_shifts_cashier_id ON shifts (cashier_id);
CREATE INDEX idx_shifts_status ON shifts (status);
