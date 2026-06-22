package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"penjualan_kompor/server/models"
	"penjualan_kompor/server/utils"
)

type PenggajianHandler struct {
	DB *sql.DB
}

func NewPenggajianHandler(db *sql.DB) *PenggajianHandler {
	return &PenggajianHandler{DB: db}
}

func (h *PenggajianHandler) List(w http.ResponseWriter, r *http.Request) {
	query := `SELECT p.id, p.employee_id, p.branch_id, p.period_month, p.period_year,
	       p.base_salary, COALESCE(p.bonus,0), COALESCE(p.deductions,0), p.net_salary,
	       p.status, COALESCE(p.approved_by,0), COALESCE(p.notes,''),
	       p.created_at, p.updated_at
	FROM penggajian p WHERE 1=1`
	var args []interface{}

	if b := r.URL.Query().Get("branch_id"); b != "" {
		query += " AND p.branch_id = ?"; args = append(args, b)
	}
	if s := r.URL.Query().Get("status"); s != "" {
		query += " AND p.status = ?"; args = append(args, s)
	}
	if m := r.URL.Query().Get("month"); m != "" {
		query += " AND p.period_month = ?"; args = append(args, m)
	}
	if y := r.URL.Query().Get("year"); y != "" {
		query += " AND p.period_year = ?"; args = append(args, y)
	}
	query += " ORDER BY p.period_year DESC, p.period_month DESC, p.id"

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		utils.InternalError(w, "Failed to fetch penggajian")
		return
	}
	defer rows.Close()

	var list []models.Penggajian
	for rows.Next() {
		var p models.Penggajian
		rows.Scan(&p.ID, &p.EmployeeID, &p.BranchID, &p.PeriodMonth, &p.PeriodYear,
			&p.BaseSalary, &p.Bonus, &p.Deductions, &p.NetSalary,
			&p.Status, &p.ApprovedBy, &p.Notes,
			&p.CreatedAt, &p.UpdatedAt)
		list = append(list, p)
	}
	if list == nil {
		list = []models.Penggajian{}
	}
	utils.Success(w, list, "")
}

func (h *PenggajianHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	var p models.Penggajian
	err := h.DB.QueryRow(
		`SELECT id, employee_id, branch_id, period_month, period_year,
		        base_salary, COALESCE(bonus,0), COALESCE(deductions,0), net_salary,
		        status, COALESCE(approved_by,0), COALESCE(notes,''),
		        created_at, updated_at
		 FROM penggajian WHERE id=?`, id,
	).Scan(&p.ID, &p.EmployeeID, &p.BranchID, &p.PeriodMonth, &p.PeriodYear,
		&p.BaseSalary, &p.Bonus, &p.Deductions, &p.NetSalary,
		&p.Status, &p.ApprovedBy, &p.Notes,
		&p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		utils.NotFound(w, "Penggajian not found")
		return
	}
	if err != nil {
		utils.InternalError(w, "Database error")
		return
	}
	utils.Success(w, p, "")
}

func (h *PenggajianHandler) Create(w http.ResponseWriter, r *http.Request) {
	var p models.Penggajian
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	if p.EmployeeID == 0 || p.PeriodMonth == 0 || p.PeriodYear == 0 {
		utils.BadRequest(w, "Employee ID, month, and year are required")
		return
	}
	p.Status = "draft"

	res, err := h.DB.Exec(
		`INSERT INTO penggajian (employee_id, branch_id, period_month, period_year, base_salary, bonus, deductions, status, notes)
		 VALUES (?,?,?,?,?,?,?,?,?)`,
		p.EmployeeID, p.BranchID, p.PeriodMonth, p.PeriodYear, p.BaseSalary, p.Bonus, p.Deductions, p.Status, p.Notes)
	if err != nil {
		utils.InternalError(w, "Failed to create penggajian")
		return
	}
	id, _ := res.LastInsertId()
	p.ID = uint(id)
	p.NetSalary = p.BaseSalary + p.Bonus - p.Deductions
	utils.Created(w, p, "Penggajian created")
}

func (h *PenggajianHandler) GenerateBatch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BranchID     uint `json:"branch_id"`
		PeriodMonth  int  `json:"period_month"`
		PeriodYear   int  `json:"period_year"`
		Bonus        float64 `json:"bonus"`
		Deductions   float64 `json:"deductions"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}

	// Get active employees for this branch
	rows, err := h.DB.Query(
		"SELECT id, COALESCE(user_id,0), branch_id, salary FROM employees WHERE branch_id=? AND is_active=1",
		req.BranchID)
	if err != nil {
		utils.InternalError(w, "Failed to fetch employees")
		return
	}
	defer rows.Close()

	type empData struct {
		ID       uint
		Salary   float64
	}
	var employees []empData
	for rows.Next() {
		var e empData
		var userID uint
		rows.Scan(&e.ID, &userID, &req.BranchID, &e.Salary)
		_ = userID
		employees = append(employees, e)
	}

	if len(employees) == 0 {
		utils.BadRequest(w, "No active employees found for this branch")
		return
	}

	created := 0
	for _, e := range employees {
		_, err := h.DB.Exec(
			`INSERT INTO penggajian (employee_id, branch_id, period_month, period_year, base_salary, bonus, deductions, status)
			 VALUES (?,?,?,?,?,?,?,'draft')`,
			e.ID, req.BranchID, req.PeriodMonth, req.PeriodYear, e.Salary, req.Bonus, req.Deductions)
		if err == nil {
			created++
		}
	}

	utils.Created(w, map[string]interface{}{
		"total_employees": len(employees),
		"created":         created,
	}, "Batch payroll generated")
}

func (h *PenggajianHandler) Approve(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)

	var status string
	h.DB.QueryRow("SELECT status FROM penggajian WHERE id=?", id).Scan(&status)
	if status == "" {
		utils.NotFound(w, "Penggajian not found")
		return
	}
	if status != "draft" {
		utils.BadRequest(w, "Already "+status)
		return
	}

	claims := r.Context().Value("userClaims").(map[string]interface{})
	userID := claims["user_id"].(uint)

	_, err := h.DB.Exec("UPDATE penggajian SET status='approved', approved_by=? WHERE id=?", userID, id)
	if err != nil {
		utils.InternalError(w, "Failed to approve")
		return
	}
	utils.Success(w, nil, "Penggajian approved")
}

func (h *PenggajianHandler) MarkPaid(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)

	var status string
	h.DB.QueryRow("SELECT status FROM penggajian WHERE id=?", id).Scan(&status)
	if status == "" {
		utils.NotFound(w, "Penggajian not found")
		return
	}
	if status != "approved" {
		utils.BadRequest(w, "Must be approved first")
		return
	}

	now := time.Now()
	_, err := h.DB.Exec("UPDATE penggajian SET status='paid', paid_at=? WHERE id=?", now, id)
	if err != nil {
		utils.InternalError(w, "Failed to mark as paid")
		return
	}
	utils.Success(w, nil, "Penggajian marked as paid")
}

func (h *PenggajianHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	_, err := h.DB.Exec("DELETE FROM penggajian WHERE id=? AND status='draft'", id)
	if err != nil {
		utils.InternalError(w, "Failed to delete penggajian")
		return
	}
	utils.Success(w, nil, "Penggajian deleted")
}
