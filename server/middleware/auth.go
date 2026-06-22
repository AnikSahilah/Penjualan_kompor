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

			userID := uint(claims["user_id"].(float64))
			username := claims["username"].(string)
			roleID := uint(claims["role_id"].(float64))
			fullName := claims["full_name"].(string)

			ctx := context.WithValue(r.Context(), UserClaimsKey, map[string]interface{}{
				"user_id":  userID,
				"username": username,
				"role_id":  roleID,
				"full_name": fullName,
			})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func Role(next http.Handler, allowedRoles ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := r.Context().Value(UserClaimsKey)
		if claims == nil {
			http.Error(w, `{"success":false,"error":"Unauthorized"}`, http.StatusUnauthorized)
			return
		}

		roleID := uint(0)
		if c, ok := claims.(map[string]interface{}); ok {
			if r, ok := c["role_id"].(uint); ok {
				roleID = r
			}
		}

		// owner (role 1) always allowed
		if roleID == 1 {
			next.ServeHTTP(w, r)
			return
		}

		// Check if role is allowed
		roleMap := map[uint]string{1: "owner", 2: "admin_pusat", 3: "admin_wilayah", 4: "head_admin", 5: "admin_coll"}
		userRole := roleMap[roleID]

		for _, allowed := range allowedRoles {
			if userRole == allowed {
				next.ServeHTTP(w, r)
				return
			}
		}

		http.Error(w, `{"success":false,"error":"Forbidden: insufficient role"}`, http.StatusForbidden)
	})
}
