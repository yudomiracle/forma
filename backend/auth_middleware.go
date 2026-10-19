package main

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

func (a *API) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. Достаем токен из заголовка: "Authorization: Bearer <токен>"
		header := r.Header.Get("Authorization")
		tokenStr, found := strings.CutPrefix(header, "Bearer ")
		if !found || tokenStr == "" {
			writeError(w, http.StatusUnauthorized, "missing token")
			return
		}

		// 2. Проверяем подпись и срок действия токена
		claims := &jwt.RegisteredClaims{}
		token, err := jwt.ParseWithClaims(
			tokenStr,
			claims,
			func(t *jwt.Token) (any, error) { return a.jwtSecret, nil },
			jwt.WithValidMethods([]string{"HS256"}),
		)
		if err != nil || !token.Valid {
			writeError(w, http.StatusUnauthorized, "invalid token")
			return
		}

		// 3. Проверяем, что такой админ всё ещё существует
		id, err := strconv.Atoi(claims.Subject)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid token")
			return
		}
		if _, ok := a.admins.Get(id); !ok {
			writeError(w, http.StatusUnauthorized, "invalid token")
			return
		}

		// 4. Всё в порядке, передаем запрос настоящему обработчику
		next(w, r)
	}
}
