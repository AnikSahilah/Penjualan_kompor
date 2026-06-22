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

type TagihanHandler struct {
	DB *sql.DB
}

func NewTagihanHandler(db *sql.DB) *TagihanHandler {
	return &TagihanHandler{DB: db}
}

// ---------- TAGIHAN ----------

func (h *TagihanHandler) List(w http.ResponseWriter, r *http.Request) {
	query := `SELECT t.id, t.branch_id, t.input_by, t.invoice_number, t.customer_name,
	       COALESCE(t.customer_phone,''), t.amount, t.due_date, t.status,
	       COALESCE(t.notes,''), t.created_at, t.updated_at
	FROM tagihan t WHERE 1=1`
	var args []interface{}

	if b := r.URL.Query().Get("branch_id"); b != "" {
		query += " AND t.branch_id = ?"
		args = append(args, b)
	}
	if s := r.URL.Query().Get("status"); s != "" {
		query += " AND t.status = ?"
		args = append(args, s)
	}
	query += " ORDER BY t.created_at DESC"

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		utils.InternalError(w, "Failed to fetch tagihan")
		return
	}
	defer rows.Close()

	var list []models.Tagihan
	for rows.Next() {
		var t models.Tagihan
		rows.Scan(&t.ID, &t.BranchID, &t.InputBy, &t.InvoiceNumber, &t.CustomerName,
			&t.CustomerPhone, &t.Amount, &t.DueDate, &t.Status,
			&t.Notes, &t.CreatedAt, &t.UpdatedAt)
		list = append(list, t)
	}
	if list == nil {
		list = []models.Tagihan{}
	}
	utils.Success(w, list, "")
}

func (h *TagihanHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	var t models.Tagihan
	err := h.DB.QueryRow(
		`SELECT id, branch_id, input_by, invoice_number, customer_name,
		        COALESCE(customer_phone,''), amount, due_date, status,
		        COALESCE(notes,''), created_at, updated_at
		 FROM tagihan WHERE id=?`, id,
	).Scan(&t.ID, &t.BranchID, &t.InputBy, &t.InvoiceNumber, &t.CustomerName,
		&t.CustomerPhone, &t.Amount, &t.DueDate, &t.Status,
		&t.Notes, &t.CreatedAt, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		utils.NotFound(w, "Tagihan not found")
		return
	}
	if err != nil {
		utils.InternalError(w, "Database error")
		return
	}
	utils.Success(w, t, "")
}

func (h *TagihanHandler) Create(w http.ResponseWriter, r *http.Request) {
	var t models.Tagihan
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	if t.InvoiceNumber == "" || t.CustomerName == "" {
		utils.BadRequest(w, "Invoice number and customer name are required")
		return
	}
	t.Status = "unpaid"

	res, err := h.DB.Exec(
		`INSERT INTO tagihan (branch_id, input_by, invoice_number, customer_name, customer_phone,
		                      amount, due_date, status, notes)
		 VALUES (?,?,?,?,?,?,?,?,?)`,
		t.BranchID, t.InputBy, t.InvoiceNumber, t.CustomerName, t.CustomerPhone,
		t.Amount, t.DueDate, t.Status, t.Notes)
	if err != nil {
		utils.InternalError(w, "Failed to create tagihan")
		return
	}
	id, _ := res.LastInsertId()
	t.ID = uint(id)
	utils.Created(w, t, "Tagihan created")
}

func (h *TagihanHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	var t models.Tagihan
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	_, err := h.DB.Exec(
		`UPDATE tagihan SET invoice_number=?, customer_name=?, customer_phone=?,
		        amount=?, due_date=?, status=?, notes=? WHERE id=?`,
		t.InvoiceNumber, t.CustomerName, t.CustomerPhone,
		t.Amount, t.DueDate, t.Status, t.Notes, id)
	if err != nil {
		utils.InternalError(w, "Failed to update tagihan")
		return
	}
	utils.Success(w, nil, "Tagihan updated")
}

func (h *TagihanHandler) MarkPaid(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)

	var status string
	h.DB.QueryRow("SELECT status FROM tagihan WHERE id=?", id).Scan(&status)
	if status == "" {
		utils.NotFound(w, "Tagihan not found")
		return
	}
	if status == "paid" {
		utils.BadRequest(w, "Already paid")
		return
	}

	now := time.Now()
	_, err := h.DB.Exec("UPDATE tagihan SET status='paid', paid_at=? WHERE id=?", now, id)
	if err != nil {
		utils.InternalError(w, "Failed to update tagihan")
		return
	}
	utils.Success(w, nil, "Tagihan marked as paid")
}

func (h *TagihanHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	_, err := h.DB.Exec("DELETE FROM tagihan WHERE id=?", id)
	if err != nil {
		utils.InternalError(w, "Failed to delete tagihan")
		return
	}
	utils.Success(w, nil, "Tagihan deleted")
}
