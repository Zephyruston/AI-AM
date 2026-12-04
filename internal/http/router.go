package http

import (
	"aiam/internal/app"
	"aiam/internal/web"

	"github.com/gin-gonic/gin"
)

func NewRouter(application *app.App) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), SecurityHeaders(), RequestID(), BodyLimit(10<<20))
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := router.Group("/api/v1")
	authRoutes := api.Group("/auth")
	authRoutes.POST("/login", Login(application.Auth, application.Config))
	authRoutes.Use(Authenticate(application.Auth))
	authRoutes.POST("/logout", RequireIdempotencyKey(), CSRFProtect(application.Auth), Logout(application.Auth, application.Config))
	authRoutes.GET("/me", Me())
	authRoutes.GET("/csrf", CSRF(application.Auth))

	admin := api.Group("/admin", Authenticate(application.Auth), RequireAdmin())
	admin.GET("/users", ListUsers(application.Auth))
	admin.GET("/users/:id", GetUser(application.Auth))
	admin.POST("/users", RequireIdempotencyKey(), CSRFProtect(application.Auth), CreateUser(application.Auth))
	admin.PATCH("/users/:id", RequireIdempotencyKey(), CSRFProtect(application.Auth), UpdateUser(application.Auth))

	admin.GET("/employees", ListEmployees(application.Catalog))
	admin.GET("/employees/:id", GetEmployee(application.Catalog))
	admin.POST("/employees", RequireIdempotencyKey(), CSRFProtect(application.Auth), CreateEmployee(application.Catalog, application.Workflow))
	admin.PATCH("/employees/:id", RequireIdempotencyKey(), CSRFProtect(application.Auth), UpdateEmployee(application.Catalog))
	admin.POST("/employees/:id/offboard", RequireIdempotencyKey(), CSRFProtect(application.Auth), OffboardEmployee(application.Catalog, application.Workflow))
	admin.POST("/employees/:id/onboarding", RequireIdempotencyKey(), CSRFProtect(application.Auth), GenerateOnboarding(application.Workflow))

	admin.GET("/devices", ListDevices(application.Catalog))
	admin.GET("/devices/:id", GetDevice(application.Catalog))
	admin.POST("/devices", RequireIdempotencyKey(), CSRFProtect(application.Auth), CreateDevice(application.Catalog))
	admin.POST("/devices/:id/assign", RequireIdempotencyKey(), CSRFProtect(application.Auth), AssignDevice(application.Catalog))
	admin.POST("/devices/:id/retire", RequireIdempotencyKey(), CSRFProtect(application.Auth), RetireDevice(application.Catalog))

	accounts := api.Group("/accounts", Authenticate(application.Auth))
	accounts.GET("", ListAccounts(application.Catalog))
	accounts.GET("/:id", GetAccountDetail(application.Catalog))
	accounts.POST("", RequireAdmin(), RequireIdempotencyKey(), CSRFProtect(application.Auth), CreateAccount(application.Catalog))
	accounts.PATCH("/:id", RequireAdmin(), RequireIdempotencyKey(), CSRFProtect(application.Auth), UpdateAccount(application.Catalog))
	accounts.POST("/:id/archive", RequireAdmin(), RequireIdempotencyKey(), CSRFProtect(application.Auth), ArchiveAccount(application.Catalog))
	accounts.POST("/:id/assignments", RequireAdmin(), RequireIdempotencyKey(), CSRFProtect(application.Auth), GrantAssignment(application.Catalog))
	accounts.POST("/:id/assignments/:assignmentId/revoke", RequireAdmin(), RequireIdempotencyKey(), CSRFProtect(application.Auth), RevokeAssignment(application.Catalog))
	accounts.POST("/:id/device-logins", RequireAdmin(), RequireIdempotencyKey(), CSRFProtect(application.Auth), RecordDeviceLogin(application.Catalog))
	accounts.POST("/:id/device-logins/:loginId/close", RequireAdmin(), RequireIdempotencyKey(), CSRFProtect(application.Auth), CloseDeviceLogin(application.Catalog))
	accounts.POST("/:id/confirm-use", RequireAdmin(), RequireIdempotencyKey(), CSRFProtect(application.Auth), ConfirmUsage(application.Catalog))
	accounts.POST("/:id/duplicate-dismissals", RequireAdmin(), RequireIdempotencyKey(), CSRFProtect(application.Auth), DismissDuplicate(application.Catalog))
	accounts.POST("/:id/budget-allocations", RequireAdmin(), RequireIdempotencyKey(), CSRFProtect(application.Auth), OverrideBudgetAllocation(application.Catalog))

	admin.GET("/payments", ListPayments(application.Catalog))
	admin.POST("/payments", RequireIdempotencyKey(), CSRFProtect(application.Auth), RecordPayment(application.Catalog))
	admin.POST("/payments/:id/void", RequireIdempotencyKey(), CSRFProtect(application.Auth), VoidPayment(application.Catalog))
	admin.POST("/payments/:id/allocations", RequireIdempotencyKey(), CSRFProtect(application.Auth), OverridePaymentAllocation(application.Catalog))
	admin.GET("/reports/monthly", MonthlyReport(application.Catalog))

	admin.GET("/role-templates", ListRoleTemplates(application.Workflow))
	admin.GET("/role-templates/:id", GetRoleTemplate(application.Workflow))
	admin.POST("/role-templates", RequireIdempotencyKey(), CSRFProtect(application.Auth), CreateRoleTemplate(application.Workflow))
	admin.PATCH("/role-templates/:id", RequireIdempotencyKey(), CSRFProtect(application.Auth), UpdateRoleTemplate(application.Workflow))
	admin.GET("/lifecycle-tasks", ListTasks(application.Workflow))
	admin.POST("/lifecycle-tasks/:id/assign", RequireIdempotencyKey(), CSRFProtect(application.Auth), AssignTask(application.Workflow))
	admin.POST("/lifecycle-tasks/:id/status", RequireIdempotencyKey(), CSRFProtect(application.Auth), UpdateTaskStatus(application.Workflow))
	admin.GET("/dashboard", Dashboard(application.Workflow))
	admin.GET("/renewals", UpcomingRenewals(application.Workflow))
	admin.GET("/idle-accounts", IdleAccounts(application.Workflow))
	admin.GET("/duplicate-candidates", DuplicateCandidates(application.Workflow))
	admin.GET("/offboarding-risks", OffboardingRisks(application.Workflow))
	admin.POST("/rules/run", RequireIdempotencyKey(), CSRFProtect(application.Auth), RunRules(application.Workflow))

	admin.POST("/imports/:resource", RequireIdempotencyKey(), CSRFProtect(application.Auth), UploadImport(application.Transfer))
	admin.GET("/exports/backup", DownloadBackup(application.Transfer))
	admin.GET("/exports/:resource", DownloadExport(application.Transfer))
	admin.GET("/audit-events", ListAuditEvents(application.DB))

	me := api.Group("/me", Authenticate(application.Auth))
	me.GET("/tasks", ListTasks(application.Workflow))
	me.GET("/notifications", ListNotifications(application.Workflow))
	me.POST("/notifications/:id/read", RequireIdempotencyKey(), CSRFProtect(application.Auth), MarkNotificationRead(application.Workflow))

	web.RegisterStatic(router, application.Config.StaticDir)
	return router
}
