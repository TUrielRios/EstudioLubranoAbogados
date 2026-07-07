package server

import (
	"context"

	"github.com/gin-gonic/gin"

	"estudiolubrano/api/internal/ai"
	"estudiolubrano/api/internal/auth"
	"estudiolubrano/api/internal/calendar"
	"estudiolubrano/api/internal/calls"
	"estudiolubrano/api/internal/contacts"
	"estudiolubrano/api/internal/dashboard"
	"estudiolubrano/api/internal/excel"
	"estudiolubrano/api/internal/middleware"
	"estudiolubrano/api/internal/users"
)

// RegisterRoutes wires every module's handler into the engine. This is the
// one place that knows about all modules — adding a new module means adding
// one block here, nothing else changes.
func RegisterRoutes(r *gin.Engine, deps Deps) {
	v1 := r.Group("/api/v1")

	// --- auth: public ---
	authRepo := auth.NewRepository(deps.DB)
	authSvc := auth.NewService(authRepo, deps.Config.JWTSecret, deps.Config.JWTAccessTTLMinutes, deps.Config.JWTRefreshTTLDays, deps.Logger)
	authHandler := auth.NewHandler(authSvc, deps.Logger, deps.Config.Env != "development", deps.Config.JWTRefreshTTLDays)
	authHandler.RegisterRoutes(v1.Group("/auth"))

	// Everything below requires a valid access token.
	protected := v1.Group("")
	protected.Use(middleware.Auth(deps.Config.JWTSecret))

	authHandler.RegisterProtectedRoutes(protected)

	// --- users: admin only ---
	usersRepo := users.NewRepository(deps.DB)
	usersSvc := users.NewService(usersRepo)
	usersHandler := users.NewHandler(usersSvc, deps.Logger)
	usersHandler.RegisterRoutes(protected.Group("/users", middleware.RequireRole("admin")))

	// --- contacts: admin, supervisor, operador ---
	contactsRepo := contacts.NewRepository(deps.DB)
	contactsSvc := contacts.NewService(contactsRepo)
	contactsHandler := contacts.NewHandler(contactsSvc, deps.Logger)
	contactsHandler.RegisterRoutes(protected.Group("/contacts", middleware.RequireRole("admin", "supervisor", "operador")))

	// --- excel import: admin, supervisor only ---
	excelRepo := excel.NewRepository(deps.DB)
	excelSvc := excel.NewService(excelRepo, deps.Redis)
	excelHandler := excel.NewHandler(excelSvc, deps.Logger)
	excelHandler.RegisterRoutes(protected.Group("/contacts/import", middleware.RequireRole("admin", "supervisor")))

	// --- dashboard: any authenticated role ---
	dashboardRepo := dashboard.NewRepository(deps.DB)
	dashboardSvc := dashboard.NewService(dashboardRepo)
	dashboardHandler := dashboard.NewHandler(dashboardSvc, deps.Logger)
	dashboardHandler.RegisterRoutes(protected.Group("/dashboard"))

	// --- calls / cola de llamadas: any authenticated role ---
	callsRepo := calls.NewRepository(deps.DB)
	callsSvc := calls.NewService(callsRepo, contactsRepo)
	callsHandler := calls.NewHandler(callsSvc, deps.Logger)
	callsHandler.RegisterRoutes(protected.Group("/calls"))

	// --- calendar: Google Calendar if configured, otherwise a Noop
	// provider that fails with a clear "not configured" message instead of
	// crashing the whole API when credentials aren't set yet ---
	calendarProvider := newCalendarProvider(deps)
	calendarRepo := calendar.NewRepository(deps.DB)
	calendarSvc := calendar.NewService(calendarProvider, calendarRepo)
	calendarHandler := calendar.NewHandler(calendarSvc, deps.Logger)
	calendarHandler.RegisterRoutes(protected.Group("/calendar", middleware.RequireRole("admin", "supervisor")))

	// --- ai: conversational AI over WhatsApp/Instagram (OpenAI GPT-5 Nano) ---
	aiClient := ai.NewClient(deps.Config.OpenAIAPIKey, deps.Config.OpenAIModel)
	aiRepo := ai.NewRepository(deps.DB)
	aiSvc := ai.NewService(aiClient, aiRepo, calendarSvc, deps.Logger)
	aiHandler := ai.NewHandler(aiSvc, deps.Logger)
	aiHandler.RegisterRoutes(protected.Group("/ai", middleware.RequireRole("admin", "supervisor")))

	// Meta's webhook is public (no JWT) — Meta calls it directly and
	// authenticity is verified via HMAC signature instead.
	metaCfg := ai.MetaConfig{
		AppSecret:       deps.Config.MetaAppSecret,
		VerifyToken:     deps.Config.MetaVerifyToken,
		AccessToken:     deps.Config.MetaAccessToken,
		PhoneNumberID:   deps.Config.MetaPhoneNumberID,
		GraphAPIVersion: deps.Config.MetaGraphAPIVersion,
	}
	metaSender := ai.NewMetaSender(metaCfg)
	webhookHandler := ai.NewWebhookHandler(aiSvc, metaCfg, metaSender, deps.Logger)
	webhookHandler.RegisterRoutes(v1)
}

func newCalendarProvider(deps Deps) calendar.Provider {
	cfg := calendar.GoogleConfig{
		ClientID:     deps.Config.GoogleClientID,
		ClientSecret: deps.Config.GoogleClientSecret,
		RefreshToken: deps.Config.GoogleRefreshToken,
		CalendarID:   deps.Config.GoogleCalendarID,
		Timezone:     deps.Config.GoogleTimezone,
	}
	if !cfg.IsConfigured() {
		return calendar.NewNoopProvider()
	}

	provider, err := calendar.NewGoogleProvider(context.Background(), cfg)
	if err != nil {
		deps.Logger.Error("failed to initialize Google Calendar provider, falling back to Noop", "error", err)
		return calendar.NewNoopProvider()
	}
	return provider
}
