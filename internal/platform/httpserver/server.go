package httpserver

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/X0JIO/nebula-api/internal/modules/admin"
	"github.com/X0JIO/nebula-api/internal/modules/auth"
	"github.com/X0JIO/nebula-api/internal/modules/billing"
	"github.com/X0JIO/nebula-api/internal/modules/comments"
	"github.com/X0JIO/nebula-api/internal/modules/devices"
	"github.com/X0JIO/nebula-api/internal/modules/projects"
	"github.com/X0JIO/nebula-api/internal/modules/sessions"
	"github.com/X0JIO/nebula-api/internal/modules/tasks"
	"github.com/X0JIO/nebula-api/internal/modules/users"
	"github.com/X0JIO/nebula-api/internal/modules/vpn"
	vpnserver "github.com/X0JIO/nebula-api/internal/modules/vpn/server"
	"github.com/X0JIO/nebula-api/internal/platform/web/middleware"
	"github.com/X0JIO/nebula-api/internal/platform/xray"
)

type Server struct {
	http *http.Server
}

func New(
	host string,
	port string,
	security *middleware.Security,
	metrics *middleware.Metrics,
	userHandler *users.Handler,
	authHandler *auth.Handler,
	adminHandler *admin.Handler,
	billingHandler *billing.Handler,
	projectsHandler *projects.Handler,
	tasksHandler *tasks.Handler,
	commentsHandler *comments.Handler,
	sessionsHandler *sessions.Handler,
	devicesHandler *devices.Handler,
	vpnHandler *vpn.Handler,
	vpnServerHandler *vpnserver.Handler,
	xrayHandler *xray.HTTPController,
	jwtMiddleware *middleware.JWTMiddleware,
) *Server {

	addr := fmt.Sprintf("%s:%s", host, port)

	return &Server{
		http: &http.Server{
			Addr: addr,
			Handler: NewRouter(
				security,
				metrics,
				userHandler,
				authHandler,
				adminHandler,
				billingHandler,
				projectsHandler,
				tasksHandler,
				commentsHandler,
				sessionsHandler,
				devicesHandler,
				vpnHandler,
				vpnServerHandler,
				xrayHandler,
				jwtMiddleware,
			),
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       15 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
			MaxHeaderBytes:    1 << 20,
		},
	}
}

func (s *Server) Start() error {
	return s.http.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}
