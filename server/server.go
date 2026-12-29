package server

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/pprof" // #nosec G108 -- served only by the loopback development server below
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"

	"github.com/EdwinRincon/browersfc-api/api/handler"
	"github.com/EdwinRincon/browersfc-api/api/middleware"
	router "github.com/EdwinRincon/browersfc-api/api/router"
	"github.com/EdwinRincon/browersfc-api/config"
	docs "github.com/EdwinRincon/browersfc-api/docs"
	"github.com/EdwinRincon/browersfc-api/domain"
	domainservice "github.com/EdwinRincon/browersfc-api/internal/domain/service"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/live"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/passkey"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/persistence"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/push"
	"github.com/EdwinRincon/browersfc-api/internal/infrastructure/video"
	"github.com/EdwinRincon/browersfc-api/pkg/orm"
	"github.com/EdwinRincon/browersfc-api/pkg/validation"
)

type Server struct {
	Router    *gin.Engine
	Port      string
	JWTSecret []byte
	Web       config.Web
	liveFeed  *live.Hub
	chatFeed  *live.ChatHub

	// sweep enforces the limits that depend on time
	sweep func(ctx context.Context)
}

// General data of the Swagger docs:
//
// @title Browers FC API
// @version 1.0
// @description Every request can also answer 429 when the client sends too many, and 500.
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

// clubName is the name that devices show next to the passkeys.
const clubName = "Browers FC"

// Repositories contains all data access layer dependencies (driven ports).
// Following hexagonal architecture, these represent the infrastructure adapters.
type Repositories struct {
	User            domain.UserRepository
	Role            domain.RoleRepository
	Team            domain.TeamRepository
	Player          domain.PlayerRepository
	SquadMember     domain.SquadMemberRepository
	Season          domain.SeasonRepository
	Match           domain.MatchRepository
	Article         domain.ArticleRepository
	Statistics      domain.StatisticsRepository
	Authentication  domain.AuthenticationRepository
	Passkey         domain.PasskeyRepository
	Invitation      domain.InvitationRepository
	AuthChallenge   domain.AuthChallengeRepository
	PasskeyVerifier domain.PasskeyVerifier
	LiveMatch       domain.LiveMatchRepository
	LiveFeed        domain.LiveFeed
	ChatFeed        domain.ChatFeed
	Subscription    domain.PushSubscriptionRepository
	PushSender      domain.PushSender // nil without notifications
	Broadcast       domain.BroadcastRepository
	VideoServer     domain.VideoServer // nil without cameras
}

// Services contains the domain services, which implement the business rules.
type Services struct {
	// Domain services (core - business rules)
	AuthenticationDomain *domainservice.AuthenticationDomainService
	PasskeyDomain        *domainservice.PasskeyDomainService
	PlayerDomain         *domainservice.PlayerDomainService
	SquadMemberDomain    *domainservice.SquadMemberDomainService
	RoleDomain           *domainservice.RoleDomainService
	SeasonDomain         *domainservice.SeasonDomainService
	UserDomain           *domainservice.UserDomainService
	TeamDomain           *domainservice.TeamDomainService
	MatchDomain          *domainservice.MatchDomainService
	StatisticsDomain     *domainservice.StatisticsDomainService
	ArticleDomain        *domainservice.ArticleDomainService
	LiveMatchDomain      *domainservice.LiveMatchDomainService
	NotificationDomain   *domainservice.NotificationDomainService
	BroadcastDomain      *domainservice.BroadcastDomainService
	ChatDomain           *domainservice.ChatDomainService
}

// Handlers contains HTTP adapters (driving adapters).
// these represent the HTTP layer adapters.
type Handlers struct {
	Auth         *handler.AuthHandler
	User         *handler.UserHandler
	Role         *handler.RoleHandler
	Team         *handler.TeamHandler
	Player       *handler.PlayerHandler
	SquadMember  *handler.SquadMemberHandler
	Season       *handler.SeasonHandler
	Match        *handler.MatchHandler
	Statistics   *handler.StatisticsHandler
	Article      *handler.ArticleHandler
	LiveMatch    *handler.LiveMatchHandler
	Notification *handler.NotificationHandler
	Broadcast    *handler.BroadcastHandler
	Chat         *handler.ChatHandler
}

// NewServer creates and configures a new server instance with middleware and security settings.
func NewServer() *Server {
	web, err := config.GetWeb()
	if err != nil {
		slog.Error("Failed to configure the website", "error", err)
		os.Exit(1)
	}

	validation.UseJSONNames()

	// Create a new Gin instance without any middleware
	r := gin.New()

	if err := r.SetTrustedProxies(config.TrustedProxies()); err != nil {
		slog.Error("Failed to configure trusted proxies", "error", err)
		os.Exit(1)
	}

	clientIPHeader := config.GetClientIPHeader()
	r.TrustedPlatform = clientIPHeader

	websiteSecret, err := config.GetWebsiteSecret()
	if err != nil {
		slog.Error("Failed to read the website secret", "error", err)
		os.Exit(1)
	}
	if websiteSecret == nil && !config.IsDevelopment() {
		slog.Warn("WEBSITE_SECRET_FILE is not set: every visitor of the website shares the same request limit")
	}

	// Before the middleware, because the host asks every few seconds. It does not check the
	// database: a restart would not fix it, and would end the chats
	r.GET("/health", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	// The order matters: the logger must see the result of every later middleware
	r.Use(
		middleware.WebsiteVisitorMiddleware(websiteSecret, clientIPHeader),
		middleware.StructuredLogger(),
		middleware.RecoveryMiddleware(),
		middleware.SecurityHeadersMiddleware(),
		middleware.CORSMiddleware(web.Origin),
		middleware.RateLimitMiddleware(),
		middleware.BodyLimitMiddleware(),
	)

	// Leer el puerto desde un archivo de configuración
	port := config.GetPort()

	// Leer el JWTSecret desde un archivo de configuración
	jwtSecret := getJWTSecret()

	// Iniciar un servidor HTTP adicional para el profiling solo en desarrollo
	setupPprofServer()

	return &Server{
		Router:    r,
		Port:      port,
		JWTSecret: jwtSecret,
		Web:       web,
		liveFeed:  live.NewHub(),
		chatFeed:  live.NewChatHub(),
	}
}

// SetupRouter configures all API routes and their handlers.
func (s *Server) SetupRouter() {
	// Obtener conexión a la base de datos
	db := getDBConnection()

	// Inicializar componentes
	verifier, err := passkey.NewVerifier(s.Web.Origin, s.Web.Domain, clubName)
	if err != nil {
		slog.Error("Failed to configure passkeys", "error", err)
		os.Exit(1)
	}
	repositories := initializeRepositories(db, s.JWTSecret, verifier)
	repositories.LiveFeed = s.liveFeed
	repositories.ChatFeed = s.chatFeed
	repositories.PushSender = newPushSender(s.Web)
	repositories.VideoServer = newVideoServer()
	services := initializeServices(repositories)
	s.sweep = func(ctx context.Context) {
		services.ChatDomain.Sweep(ctx)
		services.BroadcastDomain.Sweep(ctx)
	}
	handlers := initializeHandlers(services, s.Web)

	// Configurar las rutas
	initializeRoutes(s.Router, handlers, services)

	registerSwagger(s.Router)
}

// Start initializes the server with HTTP configuration and handles graceful shutdown.
func (s *Server) Start() {
	// Configurar las rutas antes de iniciar el servidor
	s.SetupRouter()

	// Configurar el servidor HTTP con tiempos de espera para seguridad
	server := createHTTPServer(s.Port, s.Router)
	server.RegisterOnShutdown(s.liveFeed.Close)
	server.RegisterOnShutdown(s.chatFeed.Close)

	sweeping, stopSweeping := context.WithCancel(context.Background())
	defer stopSweeping()
	go repeat(sweeping, sweepInterval, s.sweep)

	// Iniciar el servidor en una goroutine
	go startServer(server)

	// Esperar señal de apagado y realizar shutdown graceful
	gracefulShutdown(server)
}

// =====================================================
// Dependency Initialization Functions
// =====================================================

// initializeRepositories creates and configures all repository instances.
// This represents the driven ports (infrastructure adapters)
func initializeRepositories(db *gorm.DB, jwtSecret []byte, verifier domain.PasskeyVerifier) *Repositories {
	return &Repositories{
		User:            persistence.NewUserRepository(db),
		Role:            persistence.NewRoleRepository(db),
		Team:            persistence.NewTeamRepository(db),
		Player:          persistence.NewPlayerRepository(db),
		SquadMember:     persistence.NewSquadMemberRepository(db),
		Season:          persistence.NewSeasonRepository(db),
		Article:         persistence.NewArticleRepository(db),
		Match:           persistence.NewMatchRepository(db),
		Statistics:      persistence.NewStatisticsRepository(db),
		Authentication:  persistence.NewAuthenticationRepository(jwtSecret),
		Passkey:         persistence.NewPasskeyRepository(db),
		Invitation:      persistence.NewInvitationRepository(db),
		AuthChallenge:   persistence.NewAuthChallengeRepository(db),
		PasskeyVerifier: verifier,
		LiveMatch:       persistence.NewLiveMatchRepository(db),
		Subscription:    persistence.NewPushSubscriptionRepository(db),
		Broadcast:       persistence.NewBroadcastRepository(db),
	}
}

// initializeServices creates and configures the domain services.
func initializeServices(repos *Repositories) *Services {
	// Create domain services using domain factory (core business logic)
	roleDomainService := domainservice.NewRoleDomainService(repos.Role)
	seasonDomainService := domainservice.NewSeasonDomainService(repos.Season)
	userDomainService := domainservice.NewUserDomainService(repos.User)
	teamDomainService := domainservice.NewTeamDomainService(repos.Team)
	playerDomainService := domainservice.NewPlayerDomainService(repos.Player)
	squadMemberDomainService := domainservice.NewSquadMemberDomainService(repos.SquadMember)
	notificationDomainService := domainservice.NewNotificationDomainService(repos.Subscription, repos.PushSender)
	liveMatchDomainService := domainservice.NewLiveMatchDomainService(repos.Match, repos.LiveMatch, repos.Broadcast, repos.LiveFeed, notificationDomainService)
	matchDomainService := domainservice.NewMatchDomainService(repos.Match, repos.SquadMember, liveMatchDomainService)
	articleDomainService := domainservice.NewArticleDomainService(repos.Article, repos.Season)
	authenticationDomainService := domainservice.NewAuthenticationDomainService(repos.Authentication, repos.User)

	return &Services{
		// Domain services (core - business rules)
		AuthenticationDomain: authenticationDomainService,
		PasskeyDomain:        domainservice.NewPasskeyDomainService(repos.User, repos.Passkey, repos.Invitation, repos.AuthChallenge, repos.PasskeyVerifier),
		PlayerDomain:         playerDomainService,
		SquadMemberDomain:    squadMemberDomainService,
		RoleDomain:           roleDomainService,
		SeasonDomain:         seasonDomainService,
		UserDomain:           userDomainService,
		TeamDomain:           teamDomainService,
		MatchDomain:          matchDomainService,
		StatisticsDomain:     domainservice.NewStatisticsDomainService(repos.Statistics, repos.Season),
		ArticleDomain:        articleDomainService,
		LiveMatchDomain:      liveMatchDomainService,
		NotificationDomain:   notificationDomainService,
		BroadcastDomain:      domainservice.NewBroadcastDomainService(repos.Match, repos.Broadcast, repos.VideoServer, liveMatchDomainService),
		ChatDomain:           domainservice.NewChatDomainService(repos.Match, repos.ChatFeed),
	}
}

// initializeHandlers creates and configures all HTTP handler instances.
// This represents the driving adapters (HTTP layer)
func initializeHandlers(services *Services, web config.Web) *Handlers {
	return &Handlers{
		Auth:         handler.NewAuthHandler(services.AuthenticationDomain, services.PasskeyDomain, web),
		User:         handler.NewUserHandler(services.UserDomain, services.RoleDomain),
		Role:         handler.NewRoleHandler(services.RoleDomain),
		Team:         handler.NewTeamHandler(services.TeamDomain),
		Player:       handler.NewPlayerHandler(services.PlayerDomain, services.StatisticsDomain),
		SquadMember:  handler.NewSquadMemberHandler(services.SquadMemberDomain),
		Season:       handler.NewSeasonHandler(services.SeasonDomain),
		Article:      handler.NewArticleHandler(services.ArticleDomain),
		Match:        handler.NewMatchHandler(services.MatchDomain),
		LiveMatch:    handler.NewLiveMatchHandler(services.LiveMatchDomain),
		Notification: handler.NewNotificationHandler(services.NotificationDomain),
		Broadcast:    handler.NewBroadcastHandler(services.BroadcastDomain),
		Chat:         handler.NewChatHandler(services.ChatDomain),
		Statistics:   handler.NewStatisticsHandler(services.StatisticsDomain),
	}
}

// initializeRoutes configures all API routes and middleware.
// This wires the driving adapters (handlers) to HTTP endpoints and applies infrastructure middleware.
func initializeRoutes(r *gin.Engine, handlers *Handlers, services *Services) {
	// Authentication middleware (infrastructure concern)
	authService := services.AuthenticationDomain

	// Route initialization (wiring handlers to endpoints)
	router.InitializeAuthRoutes(r, handlers.Auth, authService)
	router.InitializeUserRoutes(r, handlers.User, authService)
	router.InitializeRoleRoutes(r, handlers.Role, authService)
	router.InitializeTeamRoutes(r, handlers.Team, authService)
	router.InitializePlayerRoutes(r, handlers.Player, authService)
	router.InitializeSquadMemberRoutes(r, handlers.SquadMember, authService)
	router.InitializeSeasonRoutes(r, handlers.Season, authService)
	router.InitializeArticleRoutes(r, handlers.Article, authService)
	router.InitializeMatchRoutes(r, handlers.Match, authService)
	router.InitializeLiveMatchRoutes(r, handlers.LiveMatch, authService)
	router.InitializeBroadcastRoutes(r, handlers.Broadcast, authService)
	router.InitializeChatRoutes(r, handlers.Chat, authService)
	router.InitializeNotificationRoutes(r, handlers.Notification)
	router.InitializeStatisticsRoutes(r, handlers.Statistics)
}

// =====================================================
// Infrastructure Setup Helpers
// =====================================================

// registerSwagger serves the API documentation in development only, because it maps
// every administrative endpoint for an attacker.
func registerSwagger(r *gin.Engine) {
	if !config.IsDevelopment() {
		return
	}

	docs.SwaggerInfo.BasePath = "/api"
	docs.SwaggerInfo.Title = "BrowersFC API"
	docs.SwaggerInfo.Description = "API para la gestión de la liga de fútbol BrowersFC"
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Schemes = []string{"http"}
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}

// pprofAddr is loopback-only because profiles expose process internals.
const pprofAddr = "127.0.0.1:6060"

// setupPprofServer starts a profiling server for development environments.
func setupPprofServer() {
	if config.IsDevelopment() {
		mux := http.NewServeMux()
		mux.HandleFunc("/debug/pprof/", pprof.Index)
		mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
		mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
		mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
		mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
		server := &http.Server{Addr: pprofAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}

		go func() {
			slog.Info("Starting pprof server", "address", pprofAddr)
			if err := server.ListenAndServe(); err != nil {
				slog.Error("Could not start pprof server", "error", err)
				os.Exit(1)
			}
		}()
	}
}

// newPushSender returns nil, without notifications, when there is no key.
func newPushSender(web config.Web) domain.PushSender {
	key, err := config.GetVAPIDPrivateKey()
	if err != nil {
		slog.Error("Failed to read the VAPID private key", "error", err)
		os.Exit(1)
	}
	if key == nil {
		slog.Warn("VAPID_PRIVATE_KEY_FILE is not set: there are no notifications")
		return nil
	}
	sender, err := push.NewSender(key, "https://"+web.Domain)
	if err != nil {
		slog.Error("Failed to configure the notifications", "error", err)
		os.Exit(1)
	}
	return sender
}

// newVideoServer returns nil, without cameras, when they are not configured.
func newVideoServer() domain.VideoServer {
	cameras, err := config.GetCameras()
	if err != nil {
		slog.Error("Failed to configure the cameras", "error", err)
		os.Exit(1)
	}
	if cameras == nil {
		slog.Warn("CLOUDFLARE_REALTIME_SECRET_FILE is not set: there are no cameras")
		return nil
	}
	return video.NewCloudflare(cameras.AppID, cameras.Secret)
}

// getDBConnection establishes and returns a database connection.
func getDBConnection() *gorm.DB {
	db, err := orm.GetDBInstance()
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	return db
}

// getJWTSecret reads and validates the JWT secret from configuration.
func getJWTSecret() []byte {
	jwtSecret, err := config.GetJWTSecret()
	if err != nil {
		slog.Error("Failed to read JWT secret", "error", err)
		os.Exit(1)
	}
	if jwtSecret == nil {
		slog.Error("JWT secret is not defined")
		os.Exit(1)
	}
	return jwtSecret
}

// =====================================================
// HTTP Lifecycle Utilities
// =====================================================

// createHTTPServer creates an HTTP server with security-focused timeouts.
func createHTTPServer(port string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
	}
}

// sweepInterval is how late a time limit can apply.
const sweepInterval = 15 * time.Second

// repeat runs a task until the context ends. A slow run delays the next one.
func repeat(ctx context.Context, interval time.Duration, task func(ctx context.Context)) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			task(ctx)
		case <-ctx.Done():
			return
		}
	}
}

// startServer starts the HTTP server and logs startup information.
func startServer(server *http.Server) {
	slog.Info("server_startup", "address", server.Addr, "event", "server_start")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("server_error", "error", err, "event", "server_failure")
		os.Exit(1)
	}
}

// gracefulShutdown handles server shutdown with proper cleanup and timeout.
func gracefulShutdown(server *http.Server) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	slog.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}

	slog.Info("Server exiting")
}
