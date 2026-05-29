package routes

import (
	"channel-dispute-workbench/src/config"
	"channel-dispute-workbench/src/handlers"
	"channel-dispute-workbench/src/middleware"
	"channel-dispute-workbench/src/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Setup(router *gin.Engine, db *gorm.DB, cfg *config.Config) {
	router.Use(middleware.CORS(cfg.CORSOrigins))
	router.Use(middleware.Logger())
	
	caseService := services.NewCaseService(db)
	registrationService := services.NewRegistrationService(db)
	interactionService := services.NewInteractionService(db)
	ruleVersionService := services.NewRuleVersionService(db)
	scoreService := services.NewScoreCalculationService(db)
	rulingService := services.NewRulingService(db)
	evidenceService := services.NewEvidenceFreezeService(db)
	
	caseHandler := handlers.NewCaseHandler(caseService)
	registrationHandler := handlers.NewRegistrationHandler(registrationService)
	interactionHandler := handlers.NewInteractionHandler(interactionService)
	ruleVersionHandler := handlers.NewRuleVersionHandler(ruleVersionService)
	scoreHandler := handlers.NewScoreExplanationHandler(scoreService)
	rulingHandler := handlers.NewRulingHandler(rulingService, evidenceService)
	statsHandler := handlers.NewStatsHandler(db)
	
	api := router.Group("/api/v1")
	{
		cases := api.Group("/cases")
		{
			cases.GET("", caseHandler.List)
			cases.GET("/:id", caseHandler.Get)
			cases.POST("", caseHandler.Create)
			cases.PUT("/:id", caseHandler.Update)
			cases.DELETE("/:id", caseHandler.Delete)
			cases.GET("/:id/registrations", caseHandler.GetRegistrations)
			cases.GET("/:id/interactions", caseHandler.GetInteractions)
			cases.GET("/:id/timeline", caseHandler.GetTimeline)
		}
		
		registrations := api.Group("/registrations")
		{
			registrations.GET("", registrationHandler.List)
			registrations.GET("/:id", registrationHandler.Get)
			registrations.POST("", registrationHandler.Create)
			registrations.PUT("/:id", registrationHandler.Update)
			registrations.DELETE("/:id", registrationHandler.Delete)
		}
		
		interactions := api.Group("/interactions")
		{
			interactions.GET("", interactionHandler.List)
			interactions.GET("/:id", interactionHandler.Get)
			interactions.POST("", interactionHandler.Create)
			interactions.PUT("/:id", interactionHandler.Update)
			interactions.DELETE("/:id", interactionHandler.Delete)
		}
		
		ruleVersions := api.Group("/rule-versions")
		{
			ruleVersions.GET("", ruleVersionHandler.List)
			ruleVersions.GET("/:id", ruleVersionHandler.Get)
			ruleVersions.POST("", ruleVersionHandler.Create)
			ruleVersions.PUT("/:id", ruleVersionHandler.Update)
			ruleVersions.DELETE("/:id", ruleVersionHandler.Delete)
			ruleVersions.POST("/:id/preview", ruleVersionHandler.PreviewImpact)
		}
		
		scores := api.Group("/scores")
		{
			scores.GET("/case/:caseNo", scoreHandler.GetByCaseNo)
			scores.POST("/calculate", scoreHandler.Calculate)
			scores.POST("/recalculate/:caseNo", scoreHandler.Recalculate)
		}
		
		rulings := api.Group("/rulings")
		{
			rulings.GET("", rulingHandler.List)
			rulings.GET("/:id", rulingHandler.Get)
			rulings.POST("", rulingHandler.Create)
			rulings.PUT("/:id", rulingHandler.Update)
			rulings.POST("/:id/confirm", rulingHandler.Confirm)
		}
		
		stats := api.Group("/stats")
		{
			stats.GET("/dashboard", statsHandler.Dashboard)
			stats.GET("/by-region", statsHandler.ByRegion)
			stats.GET("/by-stage", statsHandler.ByStage)
			stats.GET("/by-product-line", statsHandler.ByProductLine)
		}
		
		tasks := api.Group("/tasks")
		{
			tasks.GET("", statsHandler.Tasks)
			tasks.POST("/:id/complete", statsHandler.CompleteTask)
		}
	}
	
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}
