package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"penjualan_kompor/server/config"
	"penjualan_kompor/server/models"
	"penjualan_kompor/server/utils"
)

type AuthHandler struct {
	DB  *sql.DB
	Cfg *config.Config
}

func NewAuthHandler(db *sql.DB, cfg *config.Config) *AuthHandler {
	return &AuthHandler{DB: db, Cfg: cfg}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.BadRequest(w, "Invalid request body")
		return
	}

	if req.Username == "" || req.Password == "" {
		utils.BadRequest(w, "Username and password required")
		return
	}

	var user models.User
	err := h.DB.QueryRow(
		"SELECT id, username, password, full_name, role_id, COALESCE(region_id,0), COALESCE(branch_id,0), is_active FROM users WHERE username = ?",
		req.Username,
	).Scan(&user.ID, &user.Username, &user.Password, &user.FullName, &user.RoleID, &user.RegionID, &user.BranchID, &user.IsActive)

	if err == sql.ErrNoRows {
		utils.Unauthorized(w, "Invalid username or password")
		return
	}
	if err != nil {
		utils.InternalError(w, "Database error")
		return
	}

	if !user.IsActive {
		utils.Unauthorized(w, "Account is inactive")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		utils.Unauthorized(w, "Invalid username or password")
		return
	}

	// Update last_login
	h.DB.Exec("UPDATE users SET last_login = NOW() WHERE id = ?", user.ID)

	// Generate JWT
	var regionID, branchID uint
	if user.RegionID != nil { regionID = *user.RegionID }
	if user.BranchID != nil { branchID = *user.BranchID }

	claims := jwt.MapClaims{
		"user_id":   user.ID,
		"username":  user.Username,
		"role_id":   user.RoleID,
		"full_name": user.FullName,
		"region_id": regionID,
		"branch_id": branchID,
		"exp":       time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(h.Cfg.JWTSecret))
	if err != nil {
		utils.InternalError(w, "Failed to generate token")
		return
	}

	utils.Success(w, models.LoginResponse{
		Token: tokenString,
		User:  user,
	}, "Login successful")
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value("userClaims").(map[string]interface{})
	userID := claims["user_id"].(uint)

	var user models.User
	err := h.DB.QueryRow(
		`SELECT u.id, u.username, u.email, u.full_name, u.role_id, 
		        COALESCE(u.region_id,0), COALESCE(u.branch_id,0), u.is_active,
		        u.created_at, u.updated_at
		 FROM users u WHERE u.id = ?`,
		userID,
	).Scan(&user.ID, &user.Username, &user.Email, &user.FullName, &user.RoleID,
		&user.RegionID, &user.BranchID, &user.IsActive,
		&user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		utils.NotFound(w, "User not found")
		return
	}

	// Get role name
	var roleName string
	h.DB.QueryRow("SELECT name FROM roles WHERE id = ?", user.RoleID).Scan(&roleName)

	utils.Success(w, map[string]interface{}{
		"user": user,
		"role": roleName,
	}, "")
}
