package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"penjualan_kompor/server/models"
	"penjualan_kompor/server/utils"
)

type PengajuanHandler struct {
	DB *sql.DB
}

func NewPengajuanHandler(db *sql.DB) *PengajuanHandler {
	return &PengajuanHandler{DB: db}
}

func (h *PengajuanHandler) List(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	pType := r.URL.Query().Get("type")

	query := `
		SELECT p.id, COALESCE(p.branch_id,0), COALESCE(p.region_id,0),
		       p.submitted_by, p.type, p.title, COALESCE(p.description,''),
		       p.amount, p.status,
		       COALESCE(p.approved_by_wilayah,0), COALESCE(p.approved_by_pusat,0),
		       COALESCE(p.approved_by_owner,0),
		       COALESCE(p.notes,''), p.created_at, p.updated_at
		FROM pengajuan p WHERE 1=1`
	var args []interface{}
	n := 1

	if status != "" {
		query += " AND p.status = ?"
		args = append(args, status)
		n++
	}
	if pType != "" {
		query += " AND p.type = ?"
		args = append(args, pType)
	}

	query += " ORDER BY p.created_at DESC"

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		utils.InternalError(w, "Failed to fetch pengajuan")
		return
	}
	defer rows.Close()

	var list []models.Pengajuan
	for rows.Next() {
		var p models.Pengajuan
		rows.Scan(&p.ID, &p.BranchID, &p.RegionID,
			&p.SubmittedBy, &p.Type, &p.Title, &p.Description,
			&p.Amount, &p.Status,
			&p.ApprovedByWilayah, &p.ApprovedByPusat, &p.ApprovedByOwner,
			&p.Notes, &p.CreatedAt, &p.UpdatedAt)
		list = append(list, p)
	}
	if list == nil {
		list = []models.Pengajuan{}
	}
	utils.Success(w, list, "")
}

func (h *PengajuanHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)

	var p models.Pengajuan
	err := h.DB.QueryRow(`
		SELECT p.id, COALESCE(p.branch_id,0), COALESCE(p.region_id,0),
		       p.submitted_by, p.type, p.title, COALESCE(p.description,''),
		       p.amount, p.status,
		       COALESCE(p.approved_by_wilayah,0), COALESCE(p.approved_by_pusat,0),
		       COALESCE(p.approved_by_owner,0),
		       COALESCE(p.notes,''), p.created_at, p.updated_at
		FROM pengajuan p WHERE p.id=?`, id,
	).Scan(&p.ID, &p.BranchID, &p.RegionID,
		&p.SubmittedBy, &p.Type, &p.Title, &p.Description,
		&p.Amount, &p.Status,
		&p.ApprovedByWilayah, &p.ApprovedByPusat, &p.ApprovedByOwner,
		&p.Notes, &p.CreatedAt, &p.UpdatedAt)

	if err == sql.ErrNoRows {
		utils.NotFound(w, "Pengajuan not found")
		return
	}
	if err != nil {
		utils.InternalError(w, "Database error")
		return
	}
	utils.Success(w, p, "")
}

func (h *PengajuanHandler) Create(w http.ResponseWriter, r *http.Request) {
	var p models.Pengajuan
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	if p.Title == "" {
		utils.BadRequest(w, "Title is required")
		return
	}

	p.Status = "pending"

	res, err := h.DB.Exec(`
		INSERT INTO pengajuan (branch_id, region_id, submitted_by, type, title, description, amount, status)
		VALUES (?,?,?,?,?,?,?,?)`,
		p.BranchID, p.RegionID, p.SubmittedBy, p.Type, p.Title, p.Description, p.Amount, p.Status)
	if err != nil {
		utils.InternalError(w, "Failed to create pengajuan")
		return
	}
	id, _ := res.LastInsertId()
	p.ID = uint(id)
	utils.Created(w, p, "Pengajuan created")
}

func (h *PengajuanHandler) ApproveWilayah(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)

	var status string
	h.DB.QueryRow("SELECT status FROM pengajuan WHERE id=?", id).Scan(&status)
	if status == "" {
		utils.NotFound(w, "Pengajuan not found")
		return
	}
	if status != "pending" {
		utils.BadRequest(w, "Cannot approve: current status is "+status)
		return
	}

	claims := r.Context().Value("userClaims").(map[string]interface{})
	userID := claims["user_id"].(uint)

	_, err := h.DB.Exec("UPDATE pengajuan SET status='approved_wilayah', approved_by_wilayah=? WHERE id=?", userID, id)
	if err != nil {
		utils.InternalError(w, "Failed to approve")
		return
	}
	utils.Success(w, nil, "Approved by wilayah")
}

func (h *PengajuanHandler) ApprovePusat(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)

	var status string
	h.DB.QueryRow("SELECT status FROM pengajuan WHERE id=?", id).Scan(&status)
	if status == "" {
		utils.NotFound(w, "Pengajuan not found")
		return
	}
	if status != "pending" && status != "approved_wilayah" {
		utils.BadRequest(w, "Cannot approve: current status is "+status)
		return
	}

	claims := r.Context().Value("userClaims").(map[string]interface{})
	userID := claims["user_id"].(uint)

	_, err := h.DB.Exec("UPDATE pengajuan SET status='approved_pusat', approved_by_pusat=? WHERE id=?", userID, id)
	if err != nil {
		utils.InternalError(w, "Failed to approve")
		return
	}
	utils.Success(w, nil, "Approved by pusat")
}

func (h *PengajuanHandler) ApproveOwner(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)

	var status string
	h.DB.QueryRow("SELECT status FROM pengajuan WHERE id=?", id).Scan(&status)
	if status == "" {
		utils.NotFound(w, "Pengajuan not found")
		return
	}
	if status != "approved_pusat" {
		utils.BadRequest(w, "Must be approved by pusat first")
		return
	}

	claims := r.Context().Value("userClaims").(map[string]interface{})
	userID := claims["user_id"].(uint)

	_, err := h.DB.Exec("UPDATE pengajuan SET status='approved', approved_by_owner=? WHERE id=?", userID, id)
	if err != nil {
		utils.InternalError(w, "Failed to approve")
		return
	}
	utils.Success(w, nil, "Approved by owner")
}

func (h *PengajuanHandler) Reject(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)

	var status string
	h.DB.QueryRow("SELECT status FROM pengajuan WHERE id=?", id).Scan(&status)
	if status == "" {
		utils.NotFound(w, "Pengajuan not found")
		return
	}
	if status == "approved" || status == "rejected" {
		utils.BadRequest(w, "Cannot reject: already "+status)
		return
	}

	var notes string
	if err := json.NewDecoder(r.Body).Decode(&struct{ Notes *string }{Notes: &notes}); err == nil && notes != "" {
	}

	_, err := h.DB.Exec("UPDATE pengajuan SET status='rejected', notes=? WHERE id=?", notes, id)
	if err != nil {
		utils.InternalError(w, "Failed to reject")
		return
	}
	utils.Success(w, nil, "Pengajuan rejected")
}

// Items
func (h *PengajuanHandler) ListItems(w http.ResponseWriter, r *http.Request) {
	pID, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	rows, err := h.DB.Query(
		"SELECT id, pengajuan_id, item_name, quantity, price, total FROM pengajuan_items WHERE pengajuan_id=?",
		pID)
	if err != nil {
		utils.InternalError(w, "Failed to fetch items")
		return
	}
	defer rows.Close()

	var items []models.PengajuanItem
	for rows.Next() {
		var it models.PengajuanItem
		rows.Scan(&it.ID, &it.PengajuanID, &it.ItemName, &it.Quantity, &it.Price, &it.Total)
		items = append(items, it)
	}
	if items == nil {
		items = []models.PengajuanItem{}
	}
	utils.Success(w, items, "")
}

func (h *PengajuanHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	pID, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	var it models.PengajuanItem
	if err := json.NewDecoder(r.Body).Decode(&it); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	it.PengajuanID = uint(pID)
	it.Total = float64(it.Quantity) * it.Price

	res, err := h.DB.Exec(
		"INSERT INTO pengajuan_items (pengajuan_id, item_name, quantity, price, total) VALUES (?,?,?,?,?)",
		it.PengajuanID, it.ItemName, it.Quantity, it.Price, it.Total)
	if err != nil {
		utils.InternalError(w, "Failed to add item")
		return
	}
	id, _ := res.LastInsertId()
	it.ID = uint(id)
	utils.Created(w, it, "Item added")
}
