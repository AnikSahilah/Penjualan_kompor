package models

import "time"

type User struct {
	ID        uint       `json:"id"`
	Username  string     `json:"username"`
	Password  string     `json:"-"`
	Email     *string    `json:"email,omitempty"`
	FullName  string     `json:"full_name"`
	RoleID    uint       `json:"role_id"`
	RegionID  *uint      `json:"region_id,omitempty"`
	BranchID  *uint      `json:"branch_id,omitempty"`
	IsActive  bool       `json:"is_active"`
	LastLogin *time.Time `json:"last_login,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type Role struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Region struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Branch struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	RegionID  uint      `json:"region_id"`
	Address   *string   `json:"address,omitempty"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Employee struct {
	ID               uint       `json:"id"`
	EmployeeIDNumber string     `json:"employee_id_number"`
	UserID           *uint      `json:"user_id,omitempty"`
	BranchID         uint       `json:"branch_id"`
	PositionID       uint       `json:"position_id"`
	FullName         string     `json:"full_name"`
	Phone            *string    `json:"phone,omitempty"`
	Address          *string    `json:"address,omitempty"`
	BankName         *string    `json:"bank_name,omitempty"`
	BankAccount      *string    `json:"bank_account,omitempty"`
	Salary           float64    `json:"salary"`
	HireDate         string     `json:"hire_date"`
	ResignDate       *string    `json:"resign_date,omitempty"`
	IsActive         bool       `json:"is_active"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type EmployeePosition struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Kas struct {
	ID        uint      `json:"id"`
	Level     string    `json:"level"`
	Name      string    `json:"name"`
	RegionID  *uint     `json:"region_id,omitempty"`
	BranchID  *uint     `json:"branch_id,omitempty"`
	Balance   float64   `json:"balance"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type KasTransaction struct {
	ID          uint      `json:"id"`
	KasID       uint      `json:"kas_id"`
	Type        string    `json:"type"`
	Amount      float64   `json:"amount"`
	Category    *string   `json:"category,omitempty"`
	Description *string   `json:"description,omitempty"`
	CreatedBy   *uint     `json:"created_by,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type KasMutation struct {
	ID         uint      `json:"id"`
	FromKasID  uint      `json:"from_kas_id"`
	ToKasID    uint      `json:"to_kas_id"`
	ToLevel    string    `json:"to_level"`
	Amount     float64   `json:"amount"`
	Status     string    `json:"status"`
	ApprovedBy *uint     `json:"approved_by,omitempty"`
	Notes      *string   `json:"notes,omitempty"`
	CreatedBy  *uint     `json:"created_by,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Pengajuan struct {
	ID               uint      `json:"id"`
	BranchID         *uint     `json:"branch_id,omitempty"`
	RegionID         *uint     `json:"region_id,omitempty"`
	SubmittedBy      uint      `json:"submitted_by"`
	Type             string    `json:"type"`
	Title            string    `json:"title"`
	Description      *string   `json:"description,omitempty"`
	Amount           float64   `json:"amount"`
	Status           string    `json:"status"`
	ApprovedByWilayah *uint    `json:"approved_by_wilayah,omitempty"`
	ApprovedByPusat  *uint     `json:"approved_by_pusat,omitempty"`
	ApprovedByOwner  *uint     `json:"approved_by_owner,omitempty"`
	Notes            *string   `json:"notes,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type PengajuanItem struct {
	ID          uint    `json:"id"`
	PengajuanID uint    `json:"pengajuan_id"`
	ItemName    string  `json:"item_name"`
	Quantity    int     `json:"quantity"`
	Price       float64 `json:"price"`
	Total       float64 `json:"total"`
}

type Penjualan struct {
	ID            uint      `json:"id"`
	BranchID      uint      `json:"branch_id"`
	InputBy       uint      `json:"input_by"`
	InvoiceNumber string    `json:"invoice_number"`
	CustomerName  string    `json:"customer_name"`
	CustomerPhone *string   `json:"customer_phone,omitempty"`
	ProductName   string    `json:"product_name"`
	Quantity      int       `json:"quantity"`
	Price         float64   `json:"price"`
	TotalAmount   float64   `json:"total_amount"`
	PaymentType   string    `json:"payment_type"`
	SaleDate      string    `json:"sale_date"`
	Notes         *string   `json:"notes,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Tagihan struct {
	ID            uint       `json:"id"`
	BranchID      uint       `json:"branch_id"`
	InputBy       uint       `json:"input_by"`
	InvoiceNumber string     `json:"invoice_number"`
	CustomerName  string     `json:"customer_name"`
	CustomerPhone *string    `json:"customer_phone,omitempty"`
	Amount        float64    `json:"amount"`
	DueDate       string     `json:"due_date"`
	Status        string     `json:"status"`
	PaidAt        *time.Time `json:"paid_at,omitempty"`
	Notes         *string    `json:"notes,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type Setoran struct {
	ID           uint      `json:"id"`
	BranchID     uint      `json:"branch_id"`
	Type         string    `json:"type"`
	SetoranDate  string    `json:"setoran_date"`
	Amount       float64   `json:"amount"`
	Status       string    `json:"status"`
	SubmittedBy  uint      `json:"submitted_by"`
	VerifiedBy   *uint     `json:"verified_by,omitempty"`
	Notes        *string   `json:"notes,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type SetoranFile struct {
	ID        uint      `json:"id"`
	SetoranID uint      `json:"setoran_id"`
	FileName  string    `json:"file_name"`
	FilePath  string    `json:"file_path"`
	FileType  string    `json:"file_type"`
	CreatedAt time.Time `json:"created_at"`
}

type Gudang struct {
	ID       uint      `json:"id"`
	Level    string    `json:"level"`
	Type     string    `json:"type"`
	Name     string    `json:"name"`
	RegionID *uint     `json:"region_id,omitempty"`
	BranchID *uint     `json:"branch_id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type GudangStock struct {
	ID          uint      `json:"id"`
	GudangID    uint      `json:"gudang_id"`
	ProductName string    `json:"product_name"`
	ProductCode *string   `json:"product_code,omitempty"`
	Quantity    int       `json:"quantity"`
	Condition   string    `json:"condition"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type GudangMutation struct {
	ID           uint      `json:"id"`
	FromGudangID uint      `json:"from_gudang_id"`
	ToGudangID   uint      `json:"to_gudang_id"`
	ProductName  string    `json:"product_name"`
	Quantity     int       `json:"quantity"`
	Type         string    `json:"type"`
	Status       string    `json:"status"`
	ApprovedBy   *uint     `json:"approved_by,omitempty"`
	CreatedBy    *uint     `json:"created_by,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Penggajian struct {
	ID         uint       `json:"id"`
	EmployeeID uint       `json:"employee_id"`
	BranchID   uint       `json:"branch_id"`
	PeriodMonth int       `json:"period_month"`
	PeriodYear int        `json:"period_year"`
	BaseSalary float64    `json:"base_salary"`
	Bonus      float64    `json:"bonus"`
	Deductions float64    `json:"deductions"`
	NetSalary  float64    `json:"net_salary"`
	Status     string     `json:"status"`
	ApprovedBy *uint      `json:"approved_by,omitempty"`
	PaidAt     *time.Time `json:"paid_at,omitempty"`
	Notes      *string    `json:"notes,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// Login & response types
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// JWT claims
type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	RoleID   uint   `json:"role_id"`
	FullName string `json:"full_name"`
}
