// 项目的总入口
package main

import (
	"scaffolddemo/config"
	_ "scaffolddemo/config" // 特殊导入，不使用该包名的任何一个方法，执行init函数
	"scaffolddemo/middleware"
	"scaffolddemo/routers"
	"scaffolddemo/utils/logs"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1.加载程序的配置
	// 2.加载gin
	r := gin.Default()

	// // 配置CORS允许Vue前端地址访问
	// corConfig := cors.DefaultConfig()
	// corConfig.AllowOrigins = []string{"http://localhost:5173"}
	// corConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	// corConfig.AllowHeaders = []string{"Origin", "Content-Type", "Authorization", "token", "x-requested-with", "Access-Control-Allow-Origin"}
	// corConfig.AllowCredentials = true
	// r.Use(cors.New(corConfig))

	r.Use(middleware.JWTAuth) // token认证(得先匹配上路径，才会进行中间件及后续判断)
	logs.Info(nil, "程序启动成功")
	// // 测试生成jwt token是否可用
	// ss, _ := jwtutil.GenToken("test")
	// fmt.Println("测试是否能生成token: ", ss)
	// // 测试解析token的方法
	// claims, err := jwtutil.ParseToken("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJpc3MiOiJtYXJpb2h5Iiwic3ViIjoidG9rZW4iLCJleHAiOjE3OTQ3MzQwNzcsIm5iZiI6MTc5NDcyNjg3NywiaWF0IjoxNzk0NzI2ODc3fQ.2UutlEoHNyAxCrVEXVoiJacJiyuaR_OuCV-c0lBTkYI")
	// if err != nil {
	// 	// 解析失败
	// 	fmt.Println("解析token失败: ", err.Error())
	// } else {
	// 	fmt.Println(claims)
	// }

	routers.RegisterRouters(r)
	r.Run(":" + config.Port)
}
