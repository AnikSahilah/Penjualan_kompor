package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"penjualan_kompor/server/middleware"
	"penjualan_kompor/server/models"
	"penjualan_kompor/server/utils"
)

type KasHandler struct {
	DB *sql.DB
}

func NewKasHandler(db *sql.DB) *KasHandler {
	return &KasHandler{DB: db}
}

// ---------- KAS ACCOUNTS ----------

func (h *KasHandler) ListKas(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetClaims(r)
	roleID := claims["role_id"].(uint)
	userRegionID, _ := claims["region_id"].(uint)
	userBranchID, _ := claims["branch_id"].(uint)

	query := `SELECT id, level, name, COALESCE(region_id,0), COALESCE(branch_id,0), balance, created_at, updated_at FROM kas WHERE 1=1`
	var args []interface{}

	if roleID == 3 { // admin wilayah
		query += " AND ((level='wilayah' AND region_id=?) OR (level='cabang' AND branch_id IN (SELECT id FROM branches WHERE region_id=?)))"
		args = append(args, userRegionID, userRegionID)
	} else if roleID >= 4 { // head_admin / admin_coll
		query += " AND level='cabang' AND branch_id=?"
		args = append(args, userBranchID)
	}
	query += " ORDER BY id"

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		utils.InternalError(w, "Failed to fetch kas accounts")
		return
	}
	defer rows.Close()

	var list []models.Kas
	for rows.Next() {
		var k models.Kas
		rows.Scan(&k.ID, &k.Level, &k.Name, &k.RegionID, &k.BranchID, &k.Balance, &k.CreatedAt, &k.UpdatedAt)
		list = append(list, k)
	}
	if list == nil {
		list = []models.Kas{}
	}
	utils.Success(w, list, "")
}

func (h *KasHandler) GetKas(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	var k models.Kas
	err := h.DB.QueryRow(`
		SELECT id, level, name, COALESCE(region_id,0), COALESCE(branch_id,0), balance, created_at, updated_at
		FROM kas WHERE id=?`, id,
	).Scan(&k.ID, &k.Level, &k.Name, &k.RegionID, &k.BranchID, &k.Balance, &k.CreatedAt, &k.UpdatedAt)
	if err == sql.ErrNoRows {
		utils.NotFound(w, "Kas not found")
		return
	}
	if err != nil {
		utils.InternalError(w, "Database error")
		return
	}
	utils.Success(w, k, "")
}

func (h *KasHandler) CreateKas(w http.ResponseWriter, r *http.Request) {
	var k models.Kas
	if err := json.NewDecoder(r.Body).Decode(&k); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	res, err := h.DB.Exec(
		"INSERT INTO kas (level, name, region_id, branch_id, balance) VALUES (?,?,?,?,?)",
		k.Level, k.Name, k.RegionID, k.BranchID, k.Balance)
	if err != nil {
		utils.InternalError(w, "Failed to create kas")
		return
	}
	id, _ := res.LastInsertId()
	k.ID = uint(id)
	utils.Created(w, k, "Kas created")
}

func (h *KasHandler) UpdateKas(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	var k models.Kas
	if err := json.NewDecoder(r.Body).Decode(&k); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	_, err := h.DB.Exec(
		"UPDATE kas SET level=?, name=?, region_id=?, branch_id=?, balance=? WHERE id=?",
		k.Level, k.Name, k.RegionID, k.BranchID, k.Balance, id)
	if err != nil {
		utils.InternalError(w, "Failed to update kas")
		return
	}
	utils.Success(w, nil, "Kas updated")
}

func (h *KasHandler) DeleteKas(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	_, err := h.DB.Exec("DELETE FROM kas WHERE id=?", id)
	if err != nil {
		utils.InternalError(w, "Failed to delete kas")
		return
	}
	utils.Success(w, nil, "Kas deleted")
}

// ---------- KAS TRANSACTIONS ----------

func (h *KasHandler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	kasID, _ := strconv.ParseUint(r.PathValue("kas_id"), 10, 64)
	rows, err := h.DB.Query(`
		SELECT id, kas_id, type, amount, COALESCE(category,''), COALESCE(description,''),
		       COALESCE(created_by,0), created_at
		FROM kas_transactions WHERE kas_id=? ORDER BY created_at DESC`, kasID)
	if err != nil {
		utils.InternalError(w, "Failed to fetch transactions")
		return
	}
	defer rows.Close()

	var list []models.KasTransaction
	for rows.Next() {
		var t models.KasTransaction
		rows.Scan(&t.ID, &t.KasID, &t.Type, &t.Amount, &t.Category, &t.Description, &t.CreatedBy, &t.CreatedAt)
		list = append(list, t)
	}
	if list == nil {
		list = []models.KasTransaction{}
	}
	utils.Success(w, list, "")
}

func (h *KasHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var t models.KasTransaction
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}

	// Insert transaction & update balance in a transaction
	tx, err := h.DB.Begin()
	if err != nil {
		utils.InternalError(w, "Database error")
		return
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		"INSERT INTO kas_transactions (kas_id, type, amount, category, description, created_by) VALUES (?,?,?,?,?,?)",
		t.KasID, t.Type, t.Amount, t.Category, t.Description, t.CreatedBy)
	if err != nil {
		utils.InternalError(w, "Failed to create transaction")
		return
	}

	if t.Type == "in" {
		_, err = tx.Exec("UPDATE kas SET balance = balance + ? WHERE id = ?", t.Amount, t.KasID)
	} else {
		_, err = tx.Exec("UPDATE kas SET balance = balance - ? WHERE id = ?", t.Amount, t.KasID)
	}
	if err != nil {
		utils.InternalError(w, "Failed to update balance")
		return
	}

	tx.Commit()
	utils.Created(w, t, "Transaction created")
}

// ---------- KAS MUTATIONS ----------

func (h *KasHandler) ListMutations(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(`
		SELECT id, from_kas_id, to_kas_id, to_level, amount, status,
		       COALESCE(approved_by,0), COALESCE(notes,''), COALESCE(created_by,0),
		       created_at, updated_at
		FROM kas_mutations ORDER BY created_at DESC`)
	if err != nil {
		utils.InternalError(w, "Failed to fetch mutations")
		return
	}
	defer rows.Close()

	var list []models.KasMutation
	for rows.Next() {
		var m models.KasMutation
		rows.Scan(&m.ID, &m.FromKasID, &m.ToKasID, &m.ToLevel, &m.Amount, &m.Status,
			&m.ApprovedBy, &m.Notes, &m.CreatedBy, &m.CreatedAt, &m.UpdatedAt)
		list = append(list, m)
	}
	if list == nil {
		list = []models.KasMutation{}
	}
	utils.Success(w, list, "")
}

func (h *KasHandler) CreateMutation(w http.ResponseWriter, r *http.Request) {
	var m models.KasMutation
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	m.Status = "pending"

	res, err := h.DB.Exec(
		"INSERT INTO kas_mutations (from_kas_id, to_kas_id, to_level, amount, status, notes, created_by) VALUES (?,?,?,?,?,?,?)",
		m.FromKasID, m.ToKasID, m.ToLevel, m.Amount, m.Status, m.Notes, m.CreatedBy)
	if err != nil {
		utils.InternalError(w, "Failed to create mutation")
		return
	}
	id, _ := res.LastInsertId()
	m.ID = uint(id)
	utils.Created(w, m, "Mutation created (pending approval)")
}

func (h *KasHandler) ApproveMutation(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)

	// Get current mutation
	var m models.KasMutation
	err := h.DB.QueryRow("SELECT from_kas_id, to_kas_id, amount, status FROM kas_mutations WHERE id=?", id).
		Scan(&m.FromKasID, &m.ToKasID, &m.Amount, &m.Status)
	if err == sql.ErrNoRows {
		utils.NotFound(w, "Mutation not found")
		return
	}
	if err != nil {
		utils.InternalError(w, "Database error")
		return
	}
	if m.Status != "pending" {
		utils.BadRequest(w, "Mutation already "+m.Status)
		return
	}

	claims := r.Context().Value("userClaims").(map[string]interface{})
	approvedBy := claims["user_id"].(uint)

	// Transfer balance
	tx, err := h.DB.Begin()
	if err != nil {
		utils.InternalError(w, "Database error")
		return
	}
	defer tx.Rollback()

	_, err = tx.Exec("UPDATE kas SET balance = balance - ? WHERE id = ?", m.Amount, m.FromKasID)
	if err != nil {
		utils.InternalError(w, "Failed to deduct from source kas")
		return
	}

	_, err = tx.Exec("UPDATE kas SET balance = balance + ? WHERE id = ?", m.Amount, m.ToKasID)
	if err != nil {
		utils.InternalError(w, "Failed to add to destination kas")
		return
	}

	_, err = tx.Exec("UPDATE kas_mutations SET status='approved', approved_by=? WHERE id=?", approvedBy, id)
	if err != nil {
		utils.InternalError(w, "Failed to update mutation status")
		return
	}

	tx.Commit()
	utils.Success(w, nil, "Mutation approved")
}

func (h *KasHandler) RejectMutation(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)

	var status string
	h.DB.QueryRow("SELECT status FROM kas_mutations WHERE id=?", id).Scan(&status)
	if status != "pending" {
		utils.BadRequest(w, "Mutation already "+status)
		return
	}

	claims := r.Context().Value("userClaims").(map[string]interface{})
	approvedBy := claims["user_id"].(uint)

	_, err := h.DB.Exec("UPDATE kas_mutations SET status='rejected', approved_by=? WHERE id=?", approvedBy, id)
	if err != nil {
		utils.InternalError(w, "Failed to reject mutation")
		return
	}
	utils.Success(w, nil, "Mutation rejected")
}
