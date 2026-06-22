package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"penjualan_kompor/server/models"
	"penjualan_kompor/server/utils"
)

type GudangHandler struct {
	DB *sql.DB
}

func NewGudangHandler(db *sql.DB) *GudangHandler {
	return &GudangHandler{DB: db}
}

// ---------- GUDANG ----------

func (h *GudangHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(
		`SELECT id, level, type, name, COALESCE(region_id,0), COALESCE(branch_id,0), created_at, updated_at
		 FROM gudang ORDER BY id`)
	if err != nil {
		utils.InternalError(w, "Failed to fetch gudang")
		return
	}
	defer rows.Close()

	var list []models.Gudang
	for rows.Next() {
		var g models.Gudang
		rows.Scan(&g.ID, &g.Level, &g.Type, &g.Name, &g.RegionID, &g.BranchID, &g.CreatedAt, &g.UpdatedAt)
		list = append(list, g)
	}
	if list == nil {
		list = []models.Gudang{}
	}
	utils.Success(w, list, "")
}

func (h *GudangHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	var g models.Gudang
	err := h.DB.QueryRow(
		`SELECT id, level, type, name, COALESCE(region_id,0), COALESCE(branch_id,0), created_at, updated_at
		 FROM gudang WHERE id=?`, id,
	).Scan(&g.ID, &g.Level, &g.Type, &g.Name, &g.RegionID, &g.BranchID, &g.CreatedAt, &g.UpdatedAt)
	if err == sql.ErrNoRows {
		utils.NotFound(w, "Gudang not found")
		return
	}
	if err != nil {
		utils.InternalError(w, "Database error")
		return
	}
	utils.Success(w, g, "")
}

func (h *GudangHandler) Create(w http.ResponseWriter, r *http.Request) {
	var g models.Gudang
	if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	res, err := h.DB.Exec(
		"INSERT INTO gudang (level, type, name, region_id, branch_id) VALUES (?,?,?,?,?)",
		g.Level, g.Type, g.Name, g.RegionID, g.BranchID)
	if err != nil {
		utils.InternalError(w, "Failed to create gudang")
		return
	}
	id, _ := res.LastInsertId()
	g.ID = uint(id)
	utils.Created(w, g, "Gudang created")
}

func (h *GudangHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	var g models.Gudang
	if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	_, err := h.DB.Exec(
		"UPDATE gudang SET level=?, type=?, name=?, region_id=?, branch_id=? WHERE id=?",
		g.Level, g.Type, g.Name, g.RegionID, g.BranchID, id)
	if err != nil {
		utils.InternalError(w, "Failed to update gudang")
		return
	}
	utils.Success(w, nil, "Gudang updated")
}

func (h *GudangHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	_, err := h.DB.Exec("DELETE FROM gudang WHERE id=?", id)
	if err != nil {
		utils.InternalError(w, "Failed to delete gudang")
		return
	}
	utils.Success(w, nil, "Gudang deleted")
}

// ---------- GUDANG STOCK ----------

func (h *GudangHandler) ListStock(w http.ResponseWriter, r *http.Request) {
	gudangID, _ := strconv.ParseUint(r.PathValue("gudang_id"), 10, 64)
	rows, err := h.DB.Query(
		`SELECT id, gudang_id, product_name, COALESCE(product_code,''), quantity, COALESCE(`+"`condition`"+`,'baik'),
		        created_at, updated_at
		 FROM gudang_stock WHERE gudang_id=? ORDER BY product_name`, gudangID)
	if err != nil {
		utils.InternalError(w, "Failed to fetch stock")
		return
	}
	defer rows.Close()

	var list []models.GudangStock
	for rows.Next() {
		var s models.GudangStock
		rows.Scan(&s.ID, &s.GudangID, &s.ProductName, &s.ProductCode, &s.Quantity, &s.Condition,
			&s.CreatedAt, &s.UpdatedAt)
		list = append(list, s)
	}
	if list == nil {
		list = []models.GudangStock{}
	}
	utils.Success(w, list, "")
}

func (h *GudangHandler) AddStock(w http.ResponseWriter, r *http.Request) {
	gudangID, _ := strconv.ParseUint(r.PathValue("gudang_id"), 10, 64)
	var s models.GudangStock
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	s.GudangID = uint(gudangID)
	if s.Condition == "" {
		s.Condition = "baik"
	}

	res, err := h.DB.Exec(
		"INSERT INTO gudang_stock (gudang_id, product_name, product_code, quantity, `condition`) VALUES (?,?,?,?,?)",
		s.GudangID, s.ProductName, s.ProductCode, s.Quantity, s.Condition)
	if err != nil {
		utils.InternalError(w, "Failed to add stock")
		return
	}
	id, _ := res.LastInsertId()
	s.ID = uint(id)
	utils.Created(w, s, "Stock added")
}

func (h *GudangHandler) UpdateStock(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("stock_id"), 10, 64)
	var s models.GudangStock
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	_, err := h.DB.Exec(
		"UPDATE gudang_stock SET product_name=?, product_code=?, quantity=?, `condition`=? WHERE id=?",
		s.ProductName, s.ProductCode, s.Quantity, s.Condition, id)
	if err != nil {
		utils.InternalError(w, "Failed to update stock")
		return
	}
	utils.Success(w, nil, "Stock updated")
}

func (h *GudangHandler) DeleteStock(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("stock_id"), 10, 64)
	_, err := h.DB.Exec("DELETE FROM gudang_stock WHERE id=?", id)
	if err != nil {
		utils.InternalError(w, "Failed to delete stock")
		return
	}
	utils.Success(w, nil, "Stock deleted")
}

// ---------- GUDANG MUTATIONS ----------

func (h *GudangHandler) ListMutations(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(`
		SELECT id, from_gudang_id, to_gudang_id, product_name, quantity, type, status,
		       COALESCE(approved_by,0), COALESCE(created_by,0), created_at, updated_at
		FROM gudang_mutations ORDER BY created_at DESC`)
	if err != nil {
		utils.InternalError(w, "Failed to fetch mutations")
		return
	}
	defer rows.Close()

	var list []models.GudangMutation
	for rows.Next() {
		var m models.GudangMutation
		rows.Scan(&m.ID, &m.FromGudangID, &m.ToGudangID, &m.ProductName, &m.Quantity,
			&m.Type, &m.Status, &m.ApprovedBy, &m.CreatedBy, &m.CreatedAt, &m.UpdatedAt)
		list = append(list, m)
	}
	if list == nil {
		list = []models.GudangMutation{}
	}
	utils.Success(w, list, "")
}

func (h *GudangHandler) CreateMutation(w http.ResponseWriter, r *http.Request) {
	var m models.GudangMutation
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	m.Status = "pending"

	res, err := h.DB.Exec(
		`INSERT INTO gudang_mutations (from_gudang_id, to_gudang_id, product_name, quantity, type, status, created_by)
		 VALUES (?,?,?,?,?,?,?)`,
		m.FromGudangID, m.ToGudangID, m.ProductName, m.Quantity, m.Type, m.Status, m.CreatedBy)
	if err != nil {
		utils.InternalError(w, "Failed to create mutation")
		return
	}
	id, _ := res.LastInsertId()
	m.ID = uint(id)
	utils.Created(w, m, "Mutation created")
}

func (h *GudangHandler) ApproveMutation(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)

	var status string
	h.DB.QueryRow("SELECT status FROM gudang_mutations WHERE id=?", id).Scan(&status)
	if status != "pending" {
		utils.BadRequest(w, "Mutation already "+status)
		return
	}

	claims := r.Context().Value("userClaims").(map[string]interface{})
	userID := claims["user_id"].(uint)

	_, err := h.DB.Exec("UPDATE gudang_mutations SET status='approved', approved_by=? WHERE id=?", userID, id)
	if err != nil {
		utils.InternalError(w, "Failed to approve mutation")
		return
	}
	utils.Success(w, nil, "Mutation approved")
}

func (h *GudangHandler) CompleteMutation(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)

	var status string
	h.DB.QueryRow("SELECT status FROM gudang_mutations WHERE id=?", id).Scan(&status)
	if status != "approved" {
		utils.BadRequest(w, "Must be approved first")
		return
	}

	// Get mutation details for stock transfer
	var m models.GudangMutation
	h.DB.QueryRow(
		"SELECT from_gudang_id, to_gudang_id, product_name, quantity FROM gudang_mutations WHERE id=?", id,
	).Scan(&m.FromGudangID, &m.ToGudangID, &m.ProductName, &m.Quantity)

	tx, err := h.DB.Begin()
	if err != nil {
		utils.InternalError(w, "Database error")
		return
	}
	defer tx.Rollback()

	// Deduct from source
	_, err = tx.Exec("UPDATE gudang_stock SET quantity = quantity - ? WHERE gudang_id=? AND product_name=? AND quantity >= ?",
		m.Quantity, m.FromGudangID, m.ProductName, m.Quantity)
	if err != nil {
		utils.InternalError(w, "Insufficient stock or product not found")
		return
	}

	// Add to destination
	_, err = tx.Exec(
		"INSERT INTO gudang_stock (gudang_id, product_name, quantity, `condition`) VALUES (?,?,?, (SELECT COALESCE(`condition`,'baik') FROM gudang_stock WHERE gudang_id=? AND product_name=? LIMIT 1)) ON DUPLICATE KEY UPDATE quantity = quantity + ?",
		m.ToGudangID, m.ProductName, m.Quantity, m.FromGudangID, m.ProductName, m.Quantity)
	if err != nil {
		// Fallback: just insert with default condition
		_, err = tx.Exec(
			"INSERT INTO gudang_stock (gudang_id, product_name, quantity, `condition`) VALUES (?,?,?,'baik') ON DUPLICATE KEY UPDATE quantity = quantity + ?",
			m.ToGudangID, m.ProductName, m.Quantity, m.Quantity)
		if err != nil {
			utils.InternalError(w, "Failed to transfer stock")
			return
		}
	}

	_, err = tx.Exec("UPDATE gudang_mutations SET status='completed' WHERE id=?", id)
	if err != nil {
		utils.InternalError(w, "Failed to complete mutation")
		return
	}

	tx.Commit()
	utils.Success(w, nil, "Mutation completed, stock transferred")
}
