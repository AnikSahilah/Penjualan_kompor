-- ==========================================
-- SEEDER: Roles
-- ==========================================
INSERT INTO roles (name, description) VALUES
('owner', 'Owner / Pemilik'),
('admin_pusat', 'Admin KPO Pusat'),
('admin_wilayah', 'Admin KPO Wilayah'),
('head_admin', 'Head Admin Cabang'),
('admin_coll', 'Admin Collection Cabang'),
('admin_user', 'Admin khusus kelola user');

-- ==========================================
-- SEEDER: Employee Positions
-- ==========================================
INSERT INTO employee_positions (name, description) VALUES
('sales', 'Sales'),
('driver', 'Driver'),
('demo_boker', 'Demo Boker'),
('supervisor_sales', 'Supervisor Sales'),
('credit_control', 'Credit Control'),
('collector', 'Collector'),
('ob', 'Office Boy'),
('head_admin', 'Head Admin'),
('admin_coll', 'Admin Collection'),
('kepala_cabang', 'Kepala Cabang');

-- ==========================================
-- SEEDER: Example Region (Jawa Timur)
-- ==========================================
INSERT INTO regions (name, code) VALUES
('Jawa Timur', 'JTM');

-- ==========================================
-- SEEDER: Example Branches
-- ==========================================
INSERT INTO branches (name, code, region_id, address) VALUES
('Cabang Surabaya Pusat', 'SBY-PST', 1, 'Jl. Pemuda No. 1, Surabaya'),
('Cabang Surabaya Timur', 'SBY-TIM', 1, 'Jl. Raya Manyar No. 10, Surabaya'),
('Cabang Malang', 'MLG', 1, 'Jl. Ijen No. 25, Malang');

-- ==========================================
-- SEEDER: Default Users (password: admin123)
-- ==========================================
-- Password hash untuk "admin123" (bcrypt)
INSERT INTO users (username, password, full_name, role_id, region_id, branch_id) VALUES
('owner', '$2a$10$DRV2PXgvUa9Vm/5RbjIuaOu3UQyU6VcanO3IAxoQRGoCSwM/TgeN.', 'Owner', 1, NULL, NULL),
('pusat1', '$2a$10$DRV2PXgvUa9Vm/5RbjIuaOu3UQyU6VcanO3IAxoQRGoCSwM/TgeN.', 'Admin Pusat 1', 2, NULL, NULL),
('wilayah_jtm', '$2a$10$DRV2PXgvUa9Vm/5RbjIuaOu3UQyU6VcanO3IAxoQRGoCSwM/TgeN.', 'Admin Wilayah Jatim', 3, 1, NULL),
('head_sby_pst', '$2a$10$DRV2PXgvUa9Vm/5RbjIuaOu3UQyU6VcanO3IAxoQRGoCSwM/TgeN.', 'Head Admin SBY Pusat', 4, NULL, 1),
('coll_sby_pst', '$2a$10$DRV2PXgvUa9Vm/5RbjIuaOu3UQyU6VcanO3IAxoQRGoCSwM/TgeN.', 'Admin Coll SBY Pusat', 5, NULL, 1),
('admin_user', '$2a$10$DRV2PXgvUa9Vm/5RbjIuaOu3UQyU6VcanO3IAxoQRGoCSwM/TgeN.', 'Admin User', 6, NULL, NULL);

-- ==========================================
-- SEEDER: Kas Accounts
-- ==========================================
INSERT INTO kas (level, name, region_id, branch_id, balance) VALUES
('pusat', 'Kas Pusat', NULL, NULL, 100000000.00),
('wilayah', 'Kas Wilayah Jatim', 1, NULL, 50000000.00),
('cabang', 'Kas Cabang SBY Pusat', NULL, 1, 10000000.00),
('cabang', 'Kas Cabang SBY Timur', NULL, 2, 10000000.00),
('cabang', 'Kas Cabang Malang', NULL, 3, 10000000.00);

-- ==========================================
-- SEEDER: Gudang
-- ==========================================
INSERT INTO gudang (level, type, name, region_id, branch_id) VALUES
('pusat', 'ready', 'Gudang Ready Pusat', NULL, NULL),
('pusat', 'tarikan', 'Gudang Tarikan Pusat', NULL, NULL),
('wilayah', 'ready', 'Gudang Ready Wilayah Jatim', 1, NULL),
('wilayah', 'tarikan', 'Gudang Tarikan Wilayah Jatim', 1, NULL),
('cabang', 'ready', 'Gudang Ready SBY Pusat', NULL, 1),
('cabang', 'tarikan', 'Gudang Tarikan SBY Pusat', NULL, 1);
