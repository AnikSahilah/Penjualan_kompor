package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

const UserClaimsKey = "userClaims"

func Auth(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, `{"success":false,"error":"Missing authorization header"}`, http.StatusUnauthorized)
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, `{"success":false,"error":"Invalid authorization format"}`, http.StatusUnauthorized)
				return
			}

			token, err := jwt.Parse(parts[1], func(t *jwt.Token) (interface{}, error) {
				return []byte(jwtSecret), nil
			})
			if err != nil || !token.Valid {
				http.Error(w, `{"success":false,"error":"Invalid or expired token"}`, http.StatusUnauthorized)
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				http.Error(w, `{"success":false,"error":"Invalid token claims"}`, http.StatusUnauthorized)
				return
			}

			userClaims := map[string]interface{}{
				"user_id":   uint(claims["user_id"].(float64)),
				"username":  claims["username"].(string),
				"role_id":   uint(claims["role_id"].(float64)),
				"full_name": claims["full_name"].(string),
			}
			if v, ok := claims["region_id"]; ok {
				userClaims["region_id"] = uint(v.(float64))
			}
			if v, ok := claims["branch_id"]; ok {
				userClaims["branch_id"] = uint(v.(float64))
			}

			ctx := context.WithValue(r.Context(), UserClaimsKey, userClaims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func Role(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := GetClaims(r)
			if claims == nil {
				http.Error(w, `{"success":false,"error":"Unauthorized"}`, http.StatusUnauthorized)
				return
			}

			roleID := claims["role_id"].(uint)
			roleMap := map[uint]string{1: "owner", 2: "admin_pusat", 3: "admin_wilayah", 4: "head_admin", 5: "admin_coll", 6: "admin_user"}
			userRole := roleMap[roleID]

			for _, allowed := range allowedRoles {
				if userRole == allowed {
					next.ServeHTTP(w, r)
					return
				}
			}

			if userRole == "owner" && r.Method != "GET" {
				http.Error(w, `{"success":false,"error":"Owner is read-only"}`, http.StatusForbidden)
				return
			}

			http.Error(w, `{"success":false,"error":"Forbidden: insufficient role"}`, http.StatusForbidden)
		})
	}
}

func GetClaims(r *http.Request) map[string]interface{} {
	if v := r.Context().Value(UserClaimsKey); v != nil {
		if c, ok := v.(map[string]interface{}); ok {
			return c
		}
	}
	return nil
}

func CanAccessBranch(claims map[string]interface{}, branchID uint) bool {
	roleID := claims["role_id"].(uint)
	if roleID <= 2 { // owner & admin_pusat can access all
		return true
	}
	userBranchID, _ := claims["branch_id"].(uint)
	if roleID >= 4 && userBranchID == branchID { // head_admin & admin_coll only their branch
		return true
	}
	// admin_wilayah - check via region
	// This needs DB lookup, handled in handlers
	return false
}
