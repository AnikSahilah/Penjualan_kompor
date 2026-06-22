package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"penjualan_kompor/server/models"
	"penjualan_kompor/server/utils"
)

type SetoranHandler struct {
	DB *sql.DB
}

func NewSetoranHandler(db *sql.DB) *SetoranHandler {
	return &SetoranHandler{DB: db}
}

// ---------- SETORAN ----------

func (h *SetoranHandler) List(w http.ResponseWriter, r *http.Request) {
	query := `SELECT s.id, s.branch_id, s.type, s.setoran_date, s.amount, s.status,
	       s.submitted_by, COALESCE(s.verified_by,0), COALESCE(s.notes,''),
	       s.created_at, s.updated_at
	FROM setoran s WHERE 1=1`
	var args []interface{}

	if b := r.URL.Query().Get("branch_id"); b != "" {
		query += " AND s.branch_id = ?"; args = append(args, b)
	}
	if t := r.URL.Query().Get("type"); t != "" {
		query += " AND s.type = ?"; args = append(args, t)
	}
	if st := r.URL.Query().Get("status"); st != "" {
		query += " AND s.status = ?"; args = append(args, st)
	}
	query += " ORDER BY s.created_at DESC"

	rows, err := h.DB.Query(query, args...)
	if err != nil {
		utils.InternalError(w, "Failed to fetch setoran")
		return
	}
	defer rows.Close()

	var list []models.Setoran
	for rows.Next() {
		var s models.Setoran
		rows.Scan(&s.ID, &s.BranchID, &s.Type, &s.SetoranDate, &s.Amount, &s.Status,
			&s.SubmittedBy, &s.VerifiedBy, &s.Notes, &s.CreatedAt, &s.UpdatedAt)
		list = append(list, s)
	}
	if list == nil {
		list = []models.Setoran{}
	}
	utils.Success(w, list, "")
}

func (h *SetoranHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	var s models.Setoran
	err := h.DB.QueryRow(
		`SELECT id, branch_id, type, setoran_date, amount, status,
		        submitted_by, COALESCE(verified_by,0), COALESCE(notes,''),
		        created_at, updated_at FROM setoran WHERE id=?`, id,
	).Scan(&s.ID, &s.BranchID, &s.Type, &s.SetoranDate, &s.Amount, &s.Status,
		&s.SubmittedBy, &s.VerifiedBy, &s.Notes, &s.CreatedAt, &s.UpdatedAt)
	if err == sql.ErrNoRows {
		utils.NotFound(w, "Setoran not found")
		return
	}
	if err != nil {
		utils.InternalError(w, "Database error")
		return
	}
	utils.Success(w, s, "")
}

func (h *SetoranHandler) Create(w http.ResponseWriter, r *http.Request) {
	var s models.Setoran
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	s.Status = "submitted"

	res, err := h.DB.Exec(
		`INSERT INTO setoran (branch_id, type, setoran_date, amount, status, submitted_by, notes)
		 VALUES (?,?,?,?,?,?,?)`,
		s.BranchID, s.Type, s.SetoranDate, s.Amount, s.Status, s.SubmittedBy, s.Notes)
	if err != nil {
		utils.InternalError(w, "Failed to create setoran")
		return
	}
	id, _ := res.LastInsertId()
	s.ID = uint(id)
	utils.Created(w, s, "Setoran created")
}

func (h *SetoranHandler) Verify(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)

	var status string
	h.DB.QueryRow("SELECT status FROM setoran WHERE id=?", id).Scan(&status)
	if status == "" {
		utils.NotFound(w, "Setoran not found")
		return
	}
	if status != "submitted" {
		utils.BadRequest(w, "Already "+status)
		return
	}

	claims := r.Context().Value("userClaims").(map[string]interface{})
	userID := claims["user_id"].(uint)

	_, err := h.DB.Exec("UPDATE setoran SET status='verified', verified_by=? WHERE id=?", userID, id)
	if err != nil {
		utils.InternalError(w, "Failed to verify setoran")
		return
	}
	utils.Success(w, nil, "Setoran verified")
}

func (h *SetoranHandler) Reject(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)

	var status string
	h.DB.QueryRow("SELECT status FROM setoran WHERE id=?", id).Scan(&status)
	if status == "" {
		utils.NotFound(w, "Setoran not found")
		return
	}
	if status != "submitted" {
		utils.BadRequest(w, "Already "+status)
		return
	}

	var body struct {
		Notes *string `json:"notes"`
	}
	json.NewDecoder(r.Body).Decode(&body)

	notes := ""
	if body.Notes != nil {
		notes = *body.Notes
	}

	_, err := h.DB.Exec("UPDATE setoran SET status='rejected', notes=? WHERE id=?", notes, id)
	if err != nil {
		utils.InternalError(w, "Failed to reject setoran")
		return
	}
	utils.Success(w, nil, "Setoran rejected")
}

// ---------- SETORAN FILES ----------

func (h *SetoranHandler) ListFiles(w http.ResponseWriter, r *http.Request) {
	setoranID, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	rows, err := h.DB.Query(
		"SELECT id, setoran_id, file_name, file_path, file_type, created_at FROM setoran_files WHERE setoran_id=?",
		setoranID)
	if err != nil {
		utils.InternalError(w, "Failed to fetch files")
		return
	}
	defer rows.Close()

	var list []models.SetoranFile
	for rows.Next() {
		var f models.SetoranFile
		rows.Scan(&f.ID, &f.SetoranID, &f.FileName, &f.FilePath, &f.FileType, &f.CreatedAt)
		list = append(list, f)
	}
	if list == nil {
		list = []models.SetoranFile{}
	}
	utils.Success(w, list, "")
}

func (h *SetoranHandler) AddFile(w http.ResponseWriter, r *http.Request) {
	setoranID, _ := strconv.ParseUint(r.PathValue("id"), 10, 64)
	var f models.SetoranFile
	if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	f.SetoranID = uint(setoranID)

	res, err := h.DB.Exec(
		"INSERT INTO setoran_files (setoran_id, file_name, file_path, file_type) VALUES (?,?,?,?)",
		f.SetoranID, f.FileName, f.FilePath, f.FileType)
	if err != nil {
		utils.InternalError(w, "Failed to add file")
		return
	}
	id, _ := res.LastInsertId()
	f.ID = uint(id)
	utils.Created(w, f, "File added")
}
