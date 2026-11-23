package main

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type authCtxKey struct{}

// authInfo это то, что middleware узнаёт из токена: кто пришёл и в каком сеансе.
type authInfo struct {
	AdminID   string
	SessionID string
}

// authFrom достаёт данные авторизации внутри обработчика, закрытого requireAuth.
func authFrom(r *http.Request) authInfo {
	info, _ := r.Context().Value(authCtxKey{}).(authInfo)
	return info
}

// requireAuth оборачивает обработчик: пропускает запрос дальше,
// только если в заголовке Authorization есть действительный токен админа.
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

		// 3. Проверяем, что сеанс существует, не отозван и не истёк.
		// Токены без идентификатора сеанса (выпущенные до его появления) не проходят.
		active, err := a.admins.SessionActive(r.Context(), claims.ID, claims.Subject)
		if err != nil {
			log.Printf("check session error: %v", err)
			writeError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if !active {
			writeError(w, http.StatusUnauthorized, "invalid token")
			return
		}

		// 4. Всё в порядке: запоминаем, кто пришёл, и передаем запрос настоящему обработчику
		ctx := context.WithValue(r.Context(), authCtxKey{}, authInfo{AdminID: claims.Subject, SessionID: claims.ID})
		next(w, r.WithContext(ctx))
	}
}
