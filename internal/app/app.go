package app

import (
	"context"
	"net/http"
	"strconv"

	db "github.com/X0JIO/nebula-api/internal/platform/database/sqlc"

	"github.com/X0JIO/nebula-api/internal/modules/admin"
	"github.com/X0JIO/nebula-api/internal/modules/auth"
	"github.com/X0JIO/nebula-api/internal/modules/comments"
	"github.com/X0JIO/nebula-api/internal/modules/devices"
	"github.com/X0JIO/nebula-api/internal/modules/projects"
	"github.com/X0JIO/nebula-api/internal/modules/sessions"
	"github.com/X0JIO/nebula-api/internal/modules/tasks"
	"github.com/X0JIO/nebula-api/internal/modules/users"
	"github.com/X0JIO/nebula-api/internal/modules/vpn"
	"github.com/X0JIO/nebula-api/internal/modules/vpn/provision"

	"github.com/X0JIO/nebula-api/internal/platform/cache/redis"
	"github.com/X0JIO/nebula-api/internal/platform/config"
	"github.com/X0JIO/nebula-api/internal/platform/database/postgres"
	"github.com/X0JIO/nebula-api/internal/platform/httpserver"
	"github.com/X0JIO/nebula-api/internal/platform/logger"
	"github.com/X0JIO/nebula-api/internal/platform/web/middleware"

	vpnserver "github.com/X0JIO/nebula-api/internal/modules/vpn/server"
	"github.com/X0JIO/nebula-api/internal/platform/xray"
	xrayconfig "github.com/X0JIO/nebula-api/internal/platform/xray/config"
	"github.com/X0JIO/nebula-api/internal/platform/xray/reality"

	"go.uber.org/zap"
)

type App struct {
	Config   *config.Config
	Logger   *zap.Logger
	Postgres *postgres.DB
	Redis    *redis.Client

	Users *users.Service
	Auth  *auth.Service

	VPN *vpn.Service

	XrayDeployer *xrayconfig.Deployer

	UserHandler      *users.Handler
	AdminHandler     *admin.Handler
	ProjectsHandler  *projects.Handler
	TasksHandler     *tasks.Handler
	CommentsHandler  *comments.Handler
	DevicesHandler   *devices.Handler
	SessionsHandler  *sessions.Handler
	VPNHandler       *vpn.Handler
	vpnServerHandler *vpnserver.Handler

	Server *httpserver.Server
}

func New() (*App, error) {

	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	log, err := logger.New(cfg.App.LogLevel)
	if err != nil {
		return nil, err
	}

	database, err := postgres.New(
		context.Background(),
		cfg.App.Postgres,
	)
	if err != nil {
		return nil, err
	}

	cache, err := redis.New(
		context.Background(),
		cfg.App.Redis,
	)
	if err != nil {
		return nil, err
	}

	queries := db.New(database.Pool)

	// repositories

	vpnRepository := vpn.NewRepository(queries)

	userRepository := users.NewRepository(queries)
	authRepository := auth.NewRepository(queries)
	devicesRepository := devices.NewRepository(queries)
	sessionsRepository := sessions.NewRepository(queries)

	// Xray

	xrayClient := xray.NewClient(&xray.Config{
		Enabled: cfg.Xray.Enabled,
		BaseURL: cfg.Xray.BaseURL,
		APIKey:  cfg.Xray.APIKey,
		Timeout: cfg.Xray.Timeout,
	})

	xrayProcess := xray.NewProcessManager(
		cfg.Xray.BinaryPath,
		cfg.Xray.ConfigPath,
		cfg.Xray.WorkingDir,
	)

	configService := xray.NewDefaultConfigService(
		cfg.Xray.WorkingDir,
	)

	realityCredentials, err := reality.Generate()
	if err != nil {
		return nil, err
	}

	xrayGenerator := xrayconfig.NewGenerator(
		realityCredentials,
	)

	writer := xray.NewConfigWriter(
		cfg.Xray.ConfigPath,
	)

	clientProvider := provision.NewDBClientProvider(
		queries,
	)

	xrayDeployer := xrayconfig.NewDeployer(
		xrayGenerator,
		writer,
		clientProvider,
	)

	xrayService := xray.NewService(
		xrayProcess,
		xrayClient,
		configService,
	)

	xrayHandler := xray.NewHTTPHandler(
		xrayService,
	)

	// VPN provisioning

	vpnServerRepository := vpnserver.NewRepository(
		queries,
	)

	vpnServerService := vpnserver.NewService(
		vpnServerRepository,
	)

	vpnServerHandler := vpnserver.NewHandler(
		vpnServerService,
	)

	vpnSync := vpn.NewSyncService(
		xrayClient,
	)

	provisionService := provision.NewService(
		xrayClient,
		xrayGenerator,
		writer,
	)

	reconciler := provision.NewReconciler(
		queries,
		xrayGenerator,
		writer,
		xrayService,
	)

	vpnService := vpn.NewService(
		vpnRepository,
		vpnSync,
		provisionService,
		reconciler,
		vpnServerRepository,
		userRepository,
	)

	vpnHandler := vpn.NewHandler(
		vpnService,
	)

	// Xray defaults

	inboundManager := xray.NewInboundManager(
		xrayClient,
	)

	if err := inboundManager.EnsureDefaults(
		context.Background(),
	); err != nil {

		log.Warn(
			"failed to ensure default xray inbounds",
			zap.Error(err),
		)
	}

	if err := xrayDeployer.Deploy(
		context.Background(),
	); err != nil {

		log.Warn(
			"failed to deploy xray config",
			zap.Error(err),
		)
	}

	// services

	userService := users.NewService(
		userRepository,
	)

	sessionsService := sessions.NewService(
		sessionsRepository,
	)

	devicesService := devices.NewService(
		devicesRepository,
		sessionsService,
	)

	jwt := auth.NewJWT(
		cfg.App.JWT.Secret,
	)

	authService := auth.NewService(
		userRepository,
		authRepository,
		devicesService,
		jwt,
		cfg.App.JWT,
	)

	// handlers

	userHandler := users.NewHandler(
		userService,
	)

	authHandler := auth.NewHandler(
		authService,
	)

	devicesHandler := devices.NewHandler(
		devicesService,
	)

	adminRepository := admin.NewRepository(
		queries,
	)

	adminService := admin.NewService(
		adminRepository,
		reconciler,
		vpnSync,
	)

	adminHandler := admin.NewHandler(
		adminService,
	)

	projectsRepository := projects.NewRepository(
		queries,
	)

	projectsService := projects.NewService(
		projectsRepository,
	)

	projectsPermissions := projects.NewPermissionService(
		projectsRepository,
	)

	projectsHandler := projects.NewHandler(
		projectsService,
		projectsPermissions,
	)

	tasksRepository := tasks.NewRepository(
		queries,
	)

	tasksService := tasks.NewService(
		tasksRepository,
	)

	tasksHandler := tasks.NewHandler(
		tasksService,
	)

	commentsRepository := comments.NewRepository(
		queries,
	)

	commentsService := comments.NewService(
		commentsRepository,
	)

	commentsHandler := comments.NewHandler(
		commentsService,
	)

	sessionsHandler := sessions.NewHandler(
		sessionsService,
	)

	jwtMiddleware := middleware.NewJWTMiddleware(
		cfg.App.JWT.Secret,
		sessionsRepository,
	)

	server := httpserver.New(
		cfg.App.Host,
		strconv.Itoa(cfg.App.Port),

		userHandler,
		authHandler,
		adminHandler,

		projectsHandler,
		tasksHandler,
		commentsHandler,

		sessionsHandler,
		devicesHandler,

		vpnHandler,
		vpnServerHandler,

		xrayHandler,

		jwtMiddleware,
	)

	return &App{
		Config:   cfg,
		Logger:   log,
		Postgres: database,
		Redis:    cache,

		Users: userService,
		Auth:  authService,
		VPN:   vpnService,

		XrayDeployer: xrayDeployer,

		UserHandler:  userHandler,
		AdminHandler: adminHandler,

		ProjectsHandler: projectsHandler,
		TasksHandler:    tasksHandler,
		CommentsHandler: commentsHandler,

		SessionsHandler: sessionsHandler,
		DevicesHandler:  devicesHandler,

		VPNHandler: vpnHandler,

		Server: server,
	}, nil
}

func (a *App) Run(ctx context.Context) error {

	a.Logger.Info(
		"HTTP server starting",
	)

	defer a.Postgres.Close()
	defer a.Redis.Close()

	errCh := make(chan error, 1)

	go func() {

		if err := a.Server.Start(); err != nil &&
			err != http.ErrServerClosed {

			errCh <- err
		}

	}()

	select {

	case <-ctx.Done():

		a.Logger.Info(
			"shutdown signal received",
		)

		return a.Server.Shutdown(
			context.Background(),
		)

	case err := <-errCh:

		return err
	}
}
