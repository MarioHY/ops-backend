// 管理程序的路由信息
package routers

import (
	"scaffolddemo/routers/auth"

	"github.com/gin-gonic/gin"
)

// 注册路由的方法
func RegisterRouters(r *gin.Engine) {
	// 登录路由配置
	// 1.登录: login
	// 2.退出: logout, 一般没有redis，就不需要logout，只要前端删除token
	// 3./api/auth/login
	//	 /api/auth/logout
	apiGroup := r.Group("/api")
	auth.RegisterSubRouters(apiGroup)
}
