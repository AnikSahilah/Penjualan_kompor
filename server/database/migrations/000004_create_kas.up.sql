CREATE TABLE kas (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    level ENUM('pusat','wilayah','cabang') NOT NULL,
    name VARCHAR(100) NOT NULL,
    region_id BIGINT UNSIGNED NULL,
    branch_id BIGINT UNSIGNED NULL,
    balance DECIMAL(15,2) DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (region_id) REFERENCES regions(id) ON DELETE CASCADE,
    FOREIGN KEY (branch_id) REFERENCES branches(id) ON DELETE CASCADE
);

CREATE TABLE kas_transactions (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    kas_id BIGINT UNSIGNED NOT NULL,
    type ENUM('in','out') NOT NULL,
    amount DECIMAL(15,2) NOT NULL,
    category VARCHAR(100) NULL,
    description TEXT NULL,
    created_by BIGINT UNSIGNED NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (kas_id) REFERENCES kas(id),
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
);

CREATE TABLE kas_mutations (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    from_kas_id BIGINT UNSIGNED NOT NULL,
    to_kas_id BIGINT UNSIGNED NOT NULL,
    to_level ENUM('wilayah','cabang') NOT NULL,
    amount DECIMAL(15,2) NOT NULL,
    status ENUM('pending','approved','rejected') DEFAULT 'pending',
    approved_by BIGINT UNSIGNED NULL,
    notes TEXT NULL,
    created_by BIGINT UNSIGNED NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (from_kas_id) REFERENCES kas(id),
    FOREIGN KEY (to_kas_id) REFERENCES kas(id),
    FOREIGN KEY (approved_by) REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
);
