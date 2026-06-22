CREATE TABLE setoran (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    branch_id BIGINT UNSIGNED NOT NULL,
    type ENUM('penjualan','tagihan') NOT NULL,
    setoran_date DATE NOT NULL,
    amount DECIMAL(15,2) NOT NULL,
    status ENUM('submitted','verified','rejected') DEFAULT 'submitted',
    submitted_by BIGINT UNSIGNED NOT NULL,
    verified_by BIGINT UNSIGNED NULL,
    notes TEXT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (branch_id) REFERENCES branches(id),
    FOREIGN KEY (submitted_by) REFERENCES users(id),
    FOREIGN KEY (verified_by) REFERENCES users(id) ON DELETE SET NULL
);

CREATE TABLE setoran_files (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    setoran_id BIGINT UNSIGNED NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    file_path VARCHAR(500) NOT NULL,
    file_type ENUM('slip','nota') NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (setoran_id) REFERENCES setoran(id) ON DELETE CASCADE
);

CREATE TABLE gudang (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    level ENUM('pusat','wilayah','cabang') NOT NULL,
    type ENUM('ready','tarikan') NOT NULL,
    name VARCHAR(100) NOT NULL,
    region_id BIGINT UNSIGNED NULL,
    branch_id BIGINT UNSIGNED NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (region_id) REFERENCES regions(id) ON DELETE CASCADE,
    FOREIGN KEY (branch_id) REFERENCES branches(id) ON DELETE CASCADE
);

CREATE TABLE gudang_stock (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    gudang_id BIGINT UNSIGNED NOT NULL,
    product_name VARCHAR(200) NOT NULL,
    product_code VARCHAR(50) NULL,
    quantity INT NOT NULL DEFAULT 0,
    `condition` ENUM('baik','jelek','rekondisi') DEFAULT 'baik',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (gudang_id) REFERENCES gudang(id) ON DELETE CASCADE
);

CREATE TABLE gudang_mutations (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    from_gudang_id BIGINT UNSIGNED NOT NULL,
    to_gudang_id BIGINT UNSIGNED NOT NULL,
    product_name VARCHAR(200) NOT NULL,
    quantity INT NOT NULL DEFAULT 1,
    type ENUM('kirim','retur','rekondisi') NOT NULL,
    status ENUM('pending','approved','completed','rejected') DEFAULT 'pending',
    approved_by BIGINT UNSIGNED NULL,
    created_by BIGINT UNSIGNED NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (from_gudang_id) REFERENCES gudang(id),
    FOREIGN KEY (to_gudang_id) REFERENCES gudang(id),
    FOREIGN KEY (approved_by) REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
);
