package middleware

import (
	"context"
	"net/http"

	"semillapp-backend/internal/domain"
	"semillapp-backend/internal/repository"
	"semillapp-backend/pkg/utils"
)

// TenantMiddleware asegura que el usuario autenticado pertenece a la organización solicitada.
// Espera recibir X-Organization-ID en los headers.
func TenantMiddleware(repo repository.OrganizationRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			orgID := r.Header.Get("X-Organization-ID")
			if orgID == "" {
				utils.RespondError(w, http.StatusBadRequest, "Se requiere X-Organization-ID")
				return
			}

			userID, ok := r.Context().Value(domain.UserIDKey).(string)
			if !ok || userID == "" {
				utils.RespondError(w, http.StatusUnauthorized, "Usuario no autenticado")
				return
			}

			// Validar pertenencia en DB
			isValid, role, err := repo.CheckMembership(r.Context(), orgID, userID)
			if err != nil {
				utils.RespondError(w, http.StatusInternalServerError, "Error validando permisos")
				return
			}

			if !isValid {
				utils.RespondError(w, http.StatusForbidden, "Acceso denegado a esta organización")
				return
			}

			// Inyectar datos en el contexto
			ctx := context.WithValue(r.Context(), domain.OrganizationIDKey, orgID)
			ctx = context.WithValue(ctx, domain.RoleKey, role)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
