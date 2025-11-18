package routes

import (
	"github.com/atavada/my-wallet/controllers"

	"github.com/gin-gonic/gin"
)

// RegisterTransactionRoutes registers all transaction-related routes
func RegisterTransactionRoutes(router *gin.Engine) {
	transactions := router.Group("/api/transactions")
	{
		transactions.GET("/:userId", controllers.GetTransactionsByUserId)
		transactions.POST("/", controllers.CreateTransaction)
		transactions.DELETE("/:id", controllers.DeleteTransaction)
		transactions.GET("/summary/:userId", controllers.GetSummaryByUserId)
	}
}