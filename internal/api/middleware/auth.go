package middleware

import (
	"context"
	"net/http"
	"strings"

	"semillapp-backend/internal/domain"
	"semillapp-backend/pkg/utils"
)

// AuthMiddleware intercepta el JWT y extrae el user_id.
// NOTA: Para el prototipo, asume que el token en sí mismo contiene el user_id en formato "Bearer {user_id}".
// En un escenario real con Supabase, aquí iría la validación de la firma JWT.
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			utils.RespondError(w, http.StatusUnauthorized, "Token ausente o inválido")
			return
		}

		// Simulamos extracción del token: Bearer <uuid> o simplemente <uuid>
		token := strings.TrimPrefix(authHeader, "Bearer ")
		token = strings.TrimSpace(token)

		if token == "" {
			utils.RespondError(w, http.StatusUnauthorized, "Token inválido")
			return
		}

		// En un JWT real, validaríamos claims aquí.
		// Asumimos que el token crudo = user_id para simplificar las pruebas unitarias.
		userID := token

		ctx := context.WithValue(r.Context(), domain.UserIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
