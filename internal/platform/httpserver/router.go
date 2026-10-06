package httpserver

import (
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/X0JIO/nebula-api/internal/modules/admin"
	"github.com/X0JIO/nebula-api/internal/modules/auth"
	"github.com/X0JIO/nebula-api/internal/modules/billing"
	"github.com/X0JIO/nebula-api/internal/modules/comments"
	"github.com/X0JIO/nebula-api/internal/modules/devices"
	"github.com/X0JIO/nebula-api/internal/modules/health"
	"github.com/X0JIO/nebula-api/internal/modules/projects"
	"github.com/X0JIO/nebula-api/internal/modules/sessions"
	"github.com/X0JIO/nebula-api/internal/modules/tasks"
	"github.com/X0JIO/nebula-api/internal/modules/users"
	"github.com/X0JIO/nebula-api/internal/modules/vpn"
	"github.com/X0JIO/nebula-api/internal/platform/web/middleware"
	"github.com/X0JIO/nebula-api/internal/platform/xray"

	vpnserver "github.com/X0JIO/nebula-api/internal/modules/vpn/server"
	httpSwagger "github.com/swaggo/http-swagger"
)

func NewRouter(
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
) http.Handler {

	r := chi.NewRouter()
	if security != nil {
		r.Use(security.Handler)
	}
	if metrics != nil {
		r.Use(metrics.Middleware)
		r.Get("/metrics", metrics.Handler)
	}

	adminDir := "web/admin/dist"
	if _, err := os.Stat(adminDir); err != nil {
		adminDir = "web/admin"
	}

	adminFiles := http.StripPrefix(
		"/admin",
		http.FileServer(http.Dir(adminDir)),
	)

	r.Get("/admin", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/admin/", http.StatusMovedPermanently)
	})

	r.Get("/admin/*", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/admin/api/") {
			http.NotFound(w, r)
			return
		}

		adminFiles.ServeHTTP(w, r)
	})

	telegramPage := "web/admin/dist/telegram.vite.html"
	if _, err := os.Stat(telegramPage); err != nil {
		telegramPage = "web/admin/telegram.vite.html"
	}
	r.Get("/telegram", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/telegram/", http.StatusMovedPermanently)
	})
	r.Get("/telegram/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, telegramPage)
	})

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/telegram", func(r chi.Router) {
			r.Use(adminHandler.TelegramAuth)
			r.Get("/operations", adminHandler.Operations)
			r.Get("/incidents", adminHandler.ListIncidents)
			r.Post("/incidents/scan", adminHandler.ScanIncidents)
			r.Post("/incidents/{id}/acknowledge", adminHandler.AcknowledgeIncident)
			r.Put("/nodes/{id}/status", adminHandler.SetNodeStatus)
		})

		// public routes

		r.Get(
			"/health",
			health.Handler,
		)

		r.Post(
			"/auth/register",
			authHandler.Register,
		)

		r.Post(
			"/auth/login",
			authHandler.Login,
		)

		r.Get(
			"/billing/plans",
			billingHandler.PublicPlans,
		)

		r.Post(
			"/billing/webhooks/yookassa",
			billingHandler.YooKassaWebhook,
		)

		r.Post(
			"/auth/refresh",
			authHandler.Refresh,
		)

		// protected auth routes
		r.Group(func(r chi.Router) {
			r.Use(jwtMiddleware.Handler)

			r.Post("/auth/logout", authHandler.Logout)
			r.Post("/auth/logout-all", authHandler.LogoutAll)

			r.Get("/users/me", userHandler.Me)
			r.Post("/billing/checkout", billingHandler.CreateCheckout)
		})

		// authenticated routes

		r.Group(func(r chi.Router) {

			r.Use(
				jwtMiddleware.Handler,
			)
		})

		r.Group(func(r chi.Router) {

			r.Use(jwtMiddleware.Handler)

			r.Route("/projects", func(r chi.Router) {

				r.Get("/", projectsHandler.ListProjects)
				r.Post("/", projectsHandler.CreateProject)

				r.Get("/{id}", projectsHandler.GetProject)
				r.Put("/{id}", projectsHandler.UpdateProject)
				r.Delete("/{id}", projectsHandler.DeleteProject)

				r.Post("/{id}/members", projectsHandler.AddMember)
				r.Delete("/{id}/members/{userId}", projectsHandler.RemoveMember)

			})

		})

		r.Route("/tasks", func(r chi.Router) {

			r.Use(jwtMiddleware.Handler)

			// create task
			r.Post(
				"/",
				tasksHandler.CreateTask,
			)

			// get single task
			r.Get(
				"/{id}",
				tasksHandler.GetTask,
			)

			// update task
			r.Put(
				"/{id}",
				tasksHandler.UpdateTask,
			)

			// delete task
			r.Delete(
				"/{id}",
				tasksHandler.DeleteTask,
			)

			// tasks by project
			r.Get(
				"/project/{projectId}",
				tasksHandler.ListProjectTasks,
			)

			// tasks by assignee
			r.Get(
				"/assignee/{userId}",
				tasksHandler.ListAssigneeTasks,
			)

			// tasks by project and status
			r.Get(
				"/project/{projectId}/status/{status}",
				tasksHandler.ListStatusTasks,
			)

			comments.Routes(
				r,
				commentsHandler,
			)

		})

		r.Route("/devices", func(r chi.Router) {

			r.Use(jwtMiddleware.Handler)

			r.Get("/", devicesHandler.List)

			r.Delete("/", devicesHandler.DeleteAll)

			r.Delete("/{id}", devicesHandler.Delete)
		})

		r.Route("/vpn", func(r chi.Router) {

			r.Use(jwtMiddleware.Handler)

			r.Post("/config", vpnHandler.CreateConfig)

			r.Post("/provision", vpnHandler.Provision)

			r.Get("/configs", vpnHandler.ListConfigs)

			r.Get("/account", vpnHandler.GetAccount)

			r.Get("/subscription", vpnHandler.Subscription)

			r.Get("/subscription/base64", vpnHandler.SubscriptionBase64)

			r.Post("/subscription/rotate", vpnHandler.RotateSubscriptionToken)

			r.Delete("/account", vpnHandler.DeleteAccount)

			r.Post("/devices", vpnHandler.CreateDevice)

			r.Get("/devices", vpnHandler.ListDevices)

			r.Delete("/devices/{id}", vpnHandler.DeleteDevice)

			r.Post("/devices/{id}/revoke", vpnHandler.RevokeDevice)
		})

		// public routes

		r.Get(
			"/health",
			health.Handler,
		)

		r.Get(
			"/subscription/{token}",
			vpnHandler.PublicSubscription,
		)

		r.Get(
			"/subscription/{token}/base64",
			vpnHandler.PublicSubscriptionBase64,
		)

		r.Post(
			"/auth/register",
			authHandler.Register,
		)

		r.Route("/xray", func(r chi.Router) {

			r.Use(jwtMiddleware.Handler)
			r.Use(middleware.RequireRoles("admin"))

			r.Get(
				"/status",
				xrayHandler.Status,
			)

			r.Get(
				"/health",
				xrayHandler.Health,
			)

			r.Post(
				"/start",
				xrayHandler.Start,
			)

			r.Post(
				"/stop",
				xrayHandler.Stop,
			)

			r.Post(
				"/restart",
				xrayHandler.Restart,
			)

			r.Post(
				"/deploy",
				xrayHandler.Deploy,
			)

			r.Post(
				"/deploy-reload",
				xrayHandler.DeployAndReload,
			)

			r.Post(
				"/reload",
				xrayHandler.Reload,
			)

			r.Get(
				"/version",
				xrayHandler.Version,
			)

			r.Get(
				"/validate",
				xrayHandler.Validate,
			)

		})

		// admin routes

		r.Group(func(r chi.Router) {

			r.Use(
				jwtMiddleware.Handler,
			)

			r.Use(
				middleware.RequireRoles("admin"),
			)

			r.Get(
				"/admin/dashboard",
				adminHandler.Dashboard,
			)

			r.Get(
				"/admin/vpn/dashboard",
				adminHandler.VPNDashboard,
			)

			r.Get(
				"/admin/vpn/usage",
				adminHandler.VPNUsageHistory,
			)

			r.Get(
				"/admin/vpn/entitlements",
				adminHandler.ListVPNEntitlements,
			)

			r.Get(
				"/admin/audit",
				adminHandler.ListAuditLogs,
			)

			r.Get("/admin/nodes", adminHandler.ListNodes)
			r.Post("/admin/nodes", adminHandler.CreateNode)
			r.Put("/admin/nodes/{id}", adminHandler.UpdateNode)
			r.Delete("/admin/nodes/{id}", adminHandler.DeleteNode)
			r.Post("/admin/nodes/{id}/metrics", adminHandler.RecordNodeMetrics)
			r.Get("/admin/operations", adminHandler.Operations)
			r.Get("/admin/incidents", adminHandler.ListIncidents)
			r.Post("/admin/incidents/scan", adminHandler.ScanIncidents)
			r.Post("/admin/incidents/{id}/acknowledge", adminHandler.AcknowledgeIncident)

			r.Get(
				"/admin/billing/plans",
				billingHandler.AdminPlans,
			)

			r.Get(
				"/admin/billing/subscriptions",
				billingHandler.ListSubscriptions,
			)

			r.Post(
				"/admin/billing/subscriptions",
				billingHandler.CreateSubscription,
			)

			r.Get(
				"/admin/billing/invoices",
				billingHandler.ListInvoices,
			)

			r.Post(
				"/admin/billing/invoices",
				billingHandler.CreateInvoice,
			)

			r.Get(
				"/admin/billing/payments/{id}/verify",
				billingHandler.VerifyPayment,
			)

			r.Get(
				"/admin/billing/provider/status",
				billingHandler.ProviderStatus,
			)

			r.Get(
				"/admin/users",
				adminHandler.ListUsers,
			)

			r.Get(
				"/admin/users/{id}",
				adminHandler.GetUser,
			)

			r.Get(
				"/admin/users/{id}/vpn-connection",
				adminHandler.VPNConnection,
			)

			r.Patch(
				"/admin/users/{id}/role",
				adminHandler.ChangeRole,
			)

			r.Patch(
				"/admin/users/{id}/status",
				adminHandler.ChangeStatus,
			)

			r.Put(
				"/admin/users/{id}/vpn-access",
				adminHandler.GrantVPNAccess,
			)

			r.Post(
				"/admin/users/{id}/vpn-access/pause",
				adminHandler.PauseVPNAccess,
			)

			r.Post(
				"/admin/users/{id}/vpn-access/resume",
				adminHandler.ResumeVPNAccess,
			)

			r.Post(
				"/admin/users/{id}/vpn-access/cancel",
				adminHandler.CancelVPNAccess,
			)

			r.Delete(
				"/admin/users/{id}",
				adminHandler.DeleteUser,
			)

			r.Route("/admin/vpn/servers", func(r chi.Router) {

				r.Post(
					"/",
					vpnServerHandler.Create,
				)

				r.Get(
					"/",
					vpnServerHandler.List,
				)

				r.Post(
					"/deactivate-all",
					vpnServerHandler.DeactivateAll,
				)

				r.Get(
					"/active", vpnServerHandler.Active,
				)

				r.Get(
					"/{id}",
					vpnServerHandler.Get,
				)

				r.Put(
					"/{id}",
					vpnServerHandler.Update,
				)

				r.Delete(
					"/{id}",
					vpnServerHandler.Delete,
				)

				r.Post(
					"/{id}/activate",
					vpnServerHandler.Activate,
				)

				r.Post(
					"/{id}/deactivate",
					vpnServerHandler.Deactivate,
				)
			})

		})

	})

	return r
}
