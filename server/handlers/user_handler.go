package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"penjualan_kompor/server/models"
	"penjualan_kompor/server/utils"
)

type UserHandler struct {
	DB *sql.DB
}

func NewUserHandler(db *sql.DB) *UserHandler {
	return &UserHandler{DB: db}
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(
		`SELECT u.id, u.username, COALESCE(u.email,''), u.full_name, u.role_id, 
		        COALESCE(u.region_id,0), COALESCE(u.branch_id,0), u.is_active, 
		        u.created_at, u.updated_at
		 FROM users u ORDER BY u.id`)
	if err != nil {
		utils.InternalError(w, "Failed to fetch users")
		return
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		rows.Scan(&u.ID, &u.Username, &u.Email, &u.FullName, &u.RoleID,
			&u.RegionID, &u.BranchID, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
		users = append(users, u)
	}
	if users == nil {
		users = []models.User{}
	}
	utils.Success(w, users, "")
}

func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		utils.BadRequest(w, "Invalid user ID")
		return
	}

	var u models.User
	err = h.DB.QueryRow(
		`SELECT id, username, COALESCE(email,''), full_name, role_id, 
		        COALESCE(region_id,0), COALESCE(branch_id,0), is_active, 
		        created_at, updated_at
		 FROM users WHERE id = ?`, id,
	).Scan(&u.ID, &u.Username, &u.Email, &u.FullName, &u.RoleID,
		&u.RegionID, &u.BranchID, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)

	if err == sql.ErrNoRows {
		utils.NotFound(w, "User not found")
		return
	}
	if err != nil {
		utils.InternalError(w, "Database error")
		return
	}
	utils.Success(w, u, "")
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var u models.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}
	if u.Username == "" || u.Password == "" || u.FullName == "" {
		utils.BadRequest(w, "Username, password, and full_name are required")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.InternalError(w, "Failed to hash password")
		return
	}

	result, err := h.DB.Exec(
		`INSERT INTO users (username, password, email, full_name, role_id, region_id, branch_id, is_active) 
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		u.Username, string(hash), u.Email, u.FullName, u.RoleID, u.RegionID, u.BranchID, true,
	)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate") {
			utils.BadRequest(w, "Username already exists")
			return
		}
		utils.InternalError(w, "Failed to create user")
		return
	}

	id, _ := result.LastInsertId()
	u.ID = uint(id)
	u.IsActive = true
	utils.Created(w, u, "User created")
}

func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		utils.BadRequest(w, "Invalid user ID")
		return
	}

	var u models.User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}

	query := `UPDATE users SET email=?, full_name=?, role_id=?, region_id=?, branch_id=?, is_active=? WHERE id=?`
	_, err = h.DB.Exec(query, u.Email, u.FullName, u.RoleID, u.RegionID, u.BranchID, u.IsActive, id)
	if err != nil {
		utils.InternalError(w, "Failed to update user")
		return
	}
	utils.Success(w, nil, "User updated")
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		utils.BadRequest(w, "Invalid user ID")
		return
	}
	_, err = h.DB.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		utils.InternalError(w, "Failed to delete user")
		return
	}
	utils.Success(w, nil, "User deleted")
}
