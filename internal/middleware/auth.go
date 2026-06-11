package middleware

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// В реальном проекте выносите это в .env или конфиг!
func getJwtSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return []byte("sjd") // Дефолтное значение для разработки
	}
	return []byte(secret)
}

func AuthMiddleware(next http.Handler) http.Handler {
	jwtSecret := getJwtSecret()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Unauthorized: No token provided", http.StatusUnauthorized)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "Unauthorized: Invalid token format", http.StatusUnauthorized)
			return
		}

		tokenString := parts[1]

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Проверяем алгоритм подписи
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			http.Error(w, fmt.Sprintf("Unauthorized: %v", err), http.StatusUnauthorized)
			return
		}

		// (Опционально) Можно извлечь данные из токена и положить их в контекст запроса
		// if claims, ok := token.Claims.(jwt.MapClaims); ok {
		//     ctx := context.WithValue(r.Context(), "user_id", claims["sub"])
		//     next.ServeHTTP(w, r.WithContext(ctx))
		//     return
		// }

		next.ServeHTTP(w, r)
	})
}
