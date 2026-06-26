package routes

import (
	"database/sql"
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"
	_ "semillapp-backend/docs"

	"semillapp-backend/internal/api/handlers"
	"semillapp-backend/internal/api/middleware"
	"semillapp-backend/internal/repository"
	"semillapp-backend/internal/service"
)

// SetupRouter configura y retorna el router HTTP principal
func SetupRouter(db *sql.DB) *http.ServeMux {
	mux := http.NewServeMux()

	// Inyectar dependencias
	userRepo := repository.NewUserRepository(db)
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

	interactionRepo := repository.NewInteractionRepository(db)
	interactionService := service.NewInteractionService(interactionRepo)
	interactionHandler := handlers.NewInteractionHandler(interactionService)

	// Rutas públicas / básicas
	mux.HandleFunc("POST /api/v1/users", userHandler.Create)
	mux.HandleFunc("GET /api/v1/users/{id}", userHandler.Get)

	authService := service.NewAuthService(userRepo)
	authHandler := handlers.NewAuthHandler(authService)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)

	// Rutas protegidas (Auth + Tenant Middleware chain)
	protectedOrg := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(orgHandler.GetOrganization)))
	mux.Handle("GET /api/v1/organizations", protectedOrg)

	protectedCreateOrg := middleware.AuthMiddleware(http.HandlerFunc(orgHandler.CreateOrganization))
	mux.Handle("POST /api/v1/organizations", protectedCreateOrg)

	protectedCreateProgram := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(contentHandler.CreateProgram)))
	mux.Handle("POST /api/v1/programs", protectedCreateProgram)

	protectedCreateStudy := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(contentHandler.CreateStudy)))
	mux.Handle("POST /api/v1/studies", protectedCreateStudy)

	protectedCreatePericope := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(contentHandler.CreatePericope)))
	mux.Handle("POST /api/v1/pericopes", protectedCreatePericope)

	protectedCreateVerse := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(contentHandler.CreateVerse)))
	mux.Handle("POST /api/v1/verses", protectedCreateVerse)

	protectedListPrograms := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(contentHandler.ListPrograms)))
	mux.Handle("GET /api/v1/programs", protectedListPrograms)

	protectedListStudies := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(contentHandler.ListStudies)))
	mux.Handle("GET /api/v1/programs/{program_id}/studies", protectedListStudies)

	protectedGetPericopeDetail := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(contentHandler.GetPericopeDetail)))
	mux.Handle("GET /api/v1/studies/{study_id}/pericopes/{pericope_id}", protectedGetPericopeDetail)

	protectedListProgramsByUser := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(contentHandler.ListProgramsByUserRole)))
	mux.Handle("GET /api/v1/users/{user_id}/programs", protectedListProgramsByUser)

	protectedListUsers := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(userHandler.ListByOrganization)))
	mux.Handle("GET /api/v1/users", protectedListUsers)

	protectedCreateGroup := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(groupHandler.CreateGroup)))
	mux.Handle("POST /api/v1/groups", protectedCreateGroup)

	protectedListGroups := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(groupHandler.ListGroups)))
	mux.Handle("GET /api/v1/groups", protectedListGroups)

	protectedMarkAttendance := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(interactionHandler.MarkAttendance)))
	mux.Handle("POST /api/v1/sessions/{id}/attendances", protectedMarkAttendance)

	protectedCreateEvaluation := middleware.AuthMiddleware(middleware.TenantMiddleware(orgRepo)(http.HandlerFunc(interactionHandler.CreateEvaluation)))
	mux.Handle("POST /api/v1/sessions/{id}/evaluations", protectedCreateEvaluation)

	// Swagger route
	mux.HandleFunc("GET /swagger/", httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8080/swagger/doc.json"), //The url pointing to API definition
	))

	return mux
}
