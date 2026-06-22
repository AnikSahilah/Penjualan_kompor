package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"penjualan_kompor/server/models"
	"penjualan_kompor/server/utils"
)

type EmployeeHandler struct {
	DB *sql.DB
}

func NewEmployeeHandler(db *sql.DB) *EmployeeHandler {
	return &EmployeeHandler{DB: db}
}

func (h *EmployeeHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(`
		SELECT e.id, e.employee_id_number, COALESCE(e.user_id,0),
		       e.branch_id, e.position_id, e.full_name,
		       COALESCE(e.phone,''), COALESCE(e.address,''),
		       COALESCE(e.bank_name,''), COALESCE(e.bank_account,''),
		       e.salary, e.hire_date, COALESCE(e.resign_date,''),
		       e.is_active, e.created_at, e.updated_at
		FROM employees e ORDER BY e.id`)
	if err != nil {
		utils.InternalError(w, "Failed to fetch employees")
		return
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var emp models.Employee
		var phone, address, bankName, bankAccount, resignDate string
		var userID uint
		rows.Scan(&emp.ID, &emp.EmployeeIDNumber, &userID,
			&emp.BranchID, &emp.PositionID, &emp.FullName,
			&phone, &address, &bankName, &bankAccount,
			&emp.Salary, &emp.HireDate, &resignDate,
			&emp.IsActive, &emp.CreatedAt, &emp.UpdatedAt)
		if userID > 0 {
			emp.UserID = &userID
		}
		if phone != "" {
			emp.Phone = &phone
		}
		if address != "" {
			emp.Address = &address
		}
		if bankName != "" {
			emp.BankName = &bankName
		}
		if bankAccount != "" {
			emp.BankAccount = &bankAccount
		}
		if resignDate != "" {
			emp.ResignDate = &resignDate
		}
		employees = append(employees, emp)
	}
	if employees == nil {
		employees = []models.Employee{}
	}
	utils.Success(w, employees, "")
}

func (h *EmployeeHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		utils.BadRequest(w, "Invalid employee ID")
		return
	}

	var emp models.Employee
	var phone, address, bankName, bankAccount, resignDate string
	var userID uint
	err = h.DB.QueryRow(`
		SELECT e.id, e.employee_id_number, COALESCE(e.user_id,0),
		       e.branch_id, e.position_id, e.full_name,
		       COALESCE(e.phone,''), COALESCE(e.address,''),
		       COALESCE(e.bank_name,''), COALESCE(e.bank_account,''),
		       e.salary, e.hire_date, COALESCE(e.resign_date,''),
		       e.is_active, e.created_at, e.updated_at
		FROM employees e WHERE e.id = ?`, id,
	).Scan(&emp.ID, &emp.EmployeeIDNumber, &userID,
		&emp.BranchID, &emp.PositionID, &emp.FullName,
		&phone, &address, &bankName, &bankAccount,
		&emp.Salary, &emp.HireDate, &resignDate,
		&emp.IsActive, &emp.CreatedAt, &emp.UpdatedAt)

	if err == sql.ErrNoRows {
		utils.NotFound(w, "Employee not found")
		return
	}
	if err != nil {
		utils.InternalError(w, "Database error")
		return
	}
	if userID > 0 {
		emp.UserID = &userID
	}
	if phone != "" { emp.Phone = &phone }
	if address != "" { emp.Address = &address }
	if bankName != "" { emp.BankName = &bankName }
	if bankAccount != "" { emp.BankAccount = &bankAccount }
	if resignDate != "" { emp.ResignDate = &resignDate }
	utils.Success(w, emp, "")
}

func (h *EmployeeHandler) Create(w http.ResponseWriter, r *http.Request) {
	var emp models.Employee
	if err := json.NewDecoder(r.Body).Decode(&emp); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	if emp.EmployeeIDNumber == "" || emp.FullName == "" {
		utils.BadRequest(w, "Employee ID number and full name are required")
		return
	}

	result, err := h.DB.Exec(`
		INSERT INTO employees (employee_id_number, user_id, branch_id, position_id, full_name,
		                       phone, address, bank_name, bank_account, salary, hire_date, is_active)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		emp.EmployeeIDNumber, emp.UserID, emp.BranchID, emp.PositionID, emp.FullName,
		emp.Phone, emp.Address, emp.BankName, emp.BankAccount,
		emp.Salary, emp.HireDate, true,
	)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate") {
			utils.BadRequest(w, "Employee ID number already exists")
			return
		}
		utils.InternalError(w, "Failed to create employee")
		return
	}

	id, _ := result.LastInsertId()
	emp.ID = uint(id)
	emp.IsActive = true
	utils.Created(w, emp, "Employee created")
}

func (h *EmployeeHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		utils.BadRequest(w, "Invalid employee ID")
		return
	}

	var emp models.Employee
	if err := json.NewDecoder(r.Body).Decode(&emp); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}

	_, err = h.DB.Exec(`
		UPDATE employees SET employee_id_number=?, user_id=?, branch_id=?, position_id=?,
		       full_name=?, phone=?, address=?, bank_name=?, bank_account=?,
		       salary=?, hire_date=?, resign_date=?, is_active=?
		WHERE id=?`,
		emp.EmployeeIDNumber, emp.UserID, emp.BranchID, emp.PositionID,
		emp.FullName, emp.Phone, emp.Address, emp.BankName, emp.BankAccount,
		emp.Salary, emp.HireDate, emp.ResignDate, emp.IsActive, id,
	)
	if err != nil {
		utils.InternalError(w, "Failed to update employee")
		return
	}
	utils.Success(w, nil, "Employee updated")
}

func (h *EmployeeHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		utils.BadRequest(w, "Invalid employee ID")
		return
	}
	_, err = h.DB.Exec("DELETE FROM employees WHERE id = ?", id)
	if err != nil {
		utils.InternalError(w, "Failed to delete employee")
		return
	}
	utils.Success(w, nil, "Employee deleted")
}

// Position helpers
func (h *EmployeeHandler) ListPositions(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query("SELECT id, name, description FROM employee_positions ORDER BY id")
	if err != nil {
		utils.InternalError(w, "Failed to fetch positions")
		return
	}
	defer rows.Close()

	var positions []models.EmployeePosition
	for rows.Next() {
		var p models.EmployeePosition
		rows.Scan(&p.ID, &p.Name, &p.Description)
		positions = append(positions, p)
	}
	if positions == nil {
		positions = []models.EmployeePosition{}
	}
	utils.Success(w, positions, "")
}
