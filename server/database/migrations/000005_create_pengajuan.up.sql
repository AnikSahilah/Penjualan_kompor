CREATE TABLE pengajuan (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    branch_id BIGINT UNSIGNED NULL,
    region_id BIGINT UNSIGNED NULL,
    submitted_by BIGINT UNSIGNED NOT NULL,
    type ENUM('service_mobil','kas','inslang','barang','bonus_resign','gaji_resign','uang_dinas','lainnya') NOT NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT NULL,
    amount DECIMAL(15,2) DEFAULT 0,
    status ENUM('pending','approved_wilayah','approved_pusat','rejected') DEFAULT 'pending',
    approved_by_wilayah BIGINT UNSIGNED NULL,
    approved_by_pusat BIGINT UNSIGNED NULL,
    notes TEXT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (branch_id) REFERENCES branches(id) ON DELETE CASCADE,
    FOREIGN KEY (region_id) REFERENCES regions(id) ON DELETE CASCADE,
    FOREIGN KEY (submitted_by) REFERENCES users(id),
    FOREIGN KEY (approved_by_wilayah) REFERENCES users(id) ON DELETE SET NULL,
    FOREIGN KEY (approved_by_pusat) REFERENCES users(id) ON DELETE SET NULL
);

CREATE TABLE pengajuan_items (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    pengajuan_id BIGINT UNSIGNED NOT NULL,
    item_name VARCHAR(200) NOT NULL,
    quantity INT DEFAULT 1,
    price DECIMAL(15,2) DEFAULT 0,
    total DECIMAL(15,2) DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (pengajuan_id) REFERENCES pengajuan(id) ON DELETE CASCADE
);
