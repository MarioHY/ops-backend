package auth

import (
	"scaffolddemo/controllers/auth"

	"github.com/gin-gonic/gin"
)

// 实现登录接口
func login(authGroup *gin.RouterGroup) {
	// 登录功能
	authGroup.POST("/login", auth.Login)
}

// 实现登录接口
func logout(authGroup *gin.RouterGroup) {
	// 登录功能
	authGroup.GET("/logout", auth.Logout)
}

func RegisterSubRouters(g *gin.RouterGroup) {
	// 配置登录功能的路由策略
	authGroup := g.Group("/auth")
	login(authGroup)  //登录
	logout(authGroup) //退出
}
