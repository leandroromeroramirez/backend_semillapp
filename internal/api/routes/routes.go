package routes

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	httpSwagger "github.com/swaggo/http-swagger"
	_ "semillapp-backend/docs"

	"semillapp-backend/internal/api/handlers"
	"semillapp-backend/internal/api/middleware"
	"semillapp-backend/internal/repository"
	"semillapp-backend/internal/service"
)

// SetupRouter configura y retorna el router HTTP principal
func SetupRouter(db *pgxpool.Pool) *http.ServeMux {
	mux := http.NewServeMux()

	// Inyectar dependencias
	userRepo := repository.NewUserRepository() // A futuro: pasar db
	userService := service.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	orgRepo := repository.NewOrganizationRepository(db)
	orgService := service.NewOrganizationService(orgRepo)
	orgHandler := handlers.NewOrganizationHandler(orgService)

	contentRepo := repository.NewContentRepository(db)
	contentService := service.NewContentService(contentRepo)
	contentHandler := handlers.NewContentHandler(contentService)

	groupRepo := repository.NewGroupRepository(db)
	groupService := service.NewGroupService(groupRepo)
	groupHandler := handlers.NewGroupHandler(groupService)

	// Rutas públicas / básicas
	mux.HandleFunc("POST /api/v1/users", userHandler.Create)

	// Rutas protegidas (Auth + Tenant Middleware chain)
	protectedOrg := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(orgHandler.GetOrganization)))
	mux.Handle("GET /api/v1/organizations", protectedOrg)

	protectedCreateProgram := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(contentHandler.CreateProgram)))
	mux.Handle("POST /api/v1/programs", protectedCreateProgram)

	protectedListPrograms := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(contentHandler.ListPrograms)))
	mux.Handle("GET /api/v1/programs", protectedListPrograms)

	protectedCreateGroup := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(groupHandler.CreateGroup)))
	mux.Handle("POST /api/v1/groups", protectedCreateGroup)

	protectedListGroups := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(groupHandler.ListGroups)))
	mux.Handle("GET /api/v1/groups", protectedListGroups)

	// Swagger route
	mux.HandleFunc("GET /swagger/", httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8080/swagger/doc.json"), //The url pointing to API definition
	))

	return mux
}
