package router

import (
	"LedgerDuck/internal/middleware"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.Use(middleware.JWTMiddleware())
	apiRouter(r)

	return r
}

func noAuthRouter(r *gin.Engine) {
	//api := r.Group("/api2")
	//{
	//	//api.POST("/api2/login", handler.Login)
	//
	//}

}

func apiRouter(engine *gin.Engine) {

	//api := engine.Group("/api")
	//{
	//	//api.GET("/all", )
	//
	//}

	engine.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{"code": "PAGE_NOT_FOUND", "message": "Page not found"})
	})

}
