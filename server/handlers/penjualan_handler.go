package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"penjualan_kompor/server/models"
	"penjualan_kompor/server/utils"
)

type PenjualanHandler struct {
	DB *sql.DB
}

func NewPenjualanHandler(db *sql.DB) *PenjualanHandler {
	return &PenjualanHandler{DB: db}
}

// ---------- PENJUALAN ----------

func (h *PenjualanHandler) ListPenjualan(w http.ResponseWriter, r *http.Request) {
	query := `SELECT p.id, p.branch_id, p.input_by, p.invoice_number, p.customer_name,
	       COALESCE(p.customer_phone,''), p.product_name, p.quantity, p.price,
	       p.total_amount, p.payment_type, p.sale_date, COALESCE(p.notes,''),
	       p.created_at, p.updated_at
	FROM penjualan p WHERE 1=1`
	var args []interface{}

	if b := r.URL.Query().Get("branch_id"); b != "" {
		query += " AND p.branch_id = ?"
		args = append(args, b)
	}
	if s := r.URL.Query().Get("start_date"); s != "" {
		query += " AND p.sale_date >= ?"
		args = append(args, s)
	}
	if e := r.URL.Query().Get("end_date"); e != "" {
		query += " AND p.sale_date <= ?"
		args = append(args, e)
	}
	query += " ORDER BY p.created_at DESC"

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		utils.InternalError(w, "Failed to fetch penjualan")
		return
	}
	defer rows.Close()

	var list []models.Penjualan
	for rows.Next() {
		var p models.Penjualan
		rows.Scan(&p.ID, &p.BranchID, &p.InputBy, &p.InvoiceNumber, &p.CustomerName,
			&p.CustomerPhone, &p.ProductName, &p.Quantity, &p.Price,
			&p.TotalAmount, &p.PaymentType, &p.SaleDate, &p.Notes,
			&p.CreatedAt, &p.UpdatedAt)
		list = append(list, p)
	}
	if list == nil {
		list = []models.Penjualan{}
	}
	utils.Success(w, list, "")
}

func (h *PenjualanHandler) GetPenjualan(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	var p models.Penjualan
	err := h.DB.QueryRow(
		`SELECT id, branch_id, input_by, invoice_number, customer_name,
		        COALESCE(customer_phone,''), product_name, quantity, price,
		        total_amount, payment_type, sale_date, COALESCE(notes,''),
		        created_at, updated_at
		 FROM penjualan WHERE id=?`, id,
	).Scan(&p.ID, &p.BranchID, &p.InputBy, &p.InvoiceNumber, &p.CustomerName,
		&p.CustomerPhone, &p.ProductName, &p.Quantity, &p.Price,
		&p.TotalAmount, &p.PaymentType, &p.SaleDate, &p.Notes,
		&p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		utils.NotFound(w, "Penjualan not found")
		return
	}
	if err != nil {
		utils.InternalError(w, "Database error")
		return
	}
	utils.Success(w, p, "")
}

func (h *PenjualanHandler) CreatePenjualan(w http.ResponseWriter, r *http.Request) {
	var p models.Penjualan
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	if p.InvoiceNumber == "" || p.CustomerName == "" {
		utils.BadRequest(w, "Invoice number and customer name are required")
		return
	}
	p.TotalAmount = float64(p.Quantity) * p.Price

	res, err := h.DB.Exec(
		`INSERT INTO penjualan (branch_id, input_by, invoice_number, customer_name, customer_phone,
		                        product_name, quantity, price, total_amount, payment_type, sale_date, notes)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		p.BranchID, p.InputBy, p.InvoiceNumber, p.CustomerName, p.CustomerPhone,
		p.ProductName, p.Quantity, p.Price, p.TotalAmount, p.PaymentType, p.SaleDate, p.Notes)
	if err != nil {
		utils.InternalError(w, "Failed to create penjualan")
		return
	}
	id, _ := res.LastInsertId()
	p.ID = uint(id)
	utils.Created(w, p, "Penjualan created")
}

func (h *PenjualanHandler) UpdatePenjualan(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	var p models.Penjualan
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	p.TotalAmount = float64(p.Quantity) * p.Price

	_, err := h.DB.Exec(
		`UPDATE penjualan SET invoice_number=?, customer_name=?, customer_phone=?,
		        product_name=?, quantity=?, price=?, total_amount=?, payment_type=?,
		        sale_date=?, notes=? WHERE id=?`,
		p.InvoiceNumber, p.CustomerName, p.CustomerPhone,
		p.ProductName, p.Quantity, p.Price, p.TotalAmount, p.PaymentType,
		p.SaleDate, p.Notes, id)
	if err != nil {
		utils.InternalError(w, "Failed to update penjualan")
		return
	}
	utils.Success(w, nil, "Penjualan updated")
}

func (h *PenjualanHandler) DeletePenjualan(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	_, err := h.DB.Exec("DELETE FROM penjualan WHERE id=?", id)
	if err != nil {
		utils.InternalError(w, "Failed to delete penjualan")
		return
	}
	utils.Success(w, nil, "Penjualan deleted")
}
