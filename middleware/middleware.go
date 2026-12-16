// 中间件层
package middleware

import (
	"scaffolddemo/config"
	"scaffolddemo/utils/jwtutil"
	"scaffolddemo/utils/logs"

	"github.com/gin-gonic/gin"
)

// 校验token
func JWTAuth(r *gin.Context) {
	// 除了login和logout之外的所有接口都要验证请求是否携带token是否合法
	requestUrl := r.FullPath()
	logs.Debug(map[string]interface{}{"请求路径": requestUrl}, "")
	if requestUrl == "/api/auth/login" || requestUrl == "/api/auth/logout" {
		logs.Debug(map[string]interface{}{"请求路径": requestUrl}, "登录和退出不需要验证token")
		r.Next() // 等其他中间件结束next再return
		return
	}

	returnData := config.NewReturnData()

	// 其他接口token验证
	// 获取是否携带token
	tokenString := r.Request.Header.Get("Authorization")
	if tokenString == "" {
		returnData.Status = 401
		returnData.Message = "请求未携带token，请登录后尝试"
		// 说明请求没有携带token
		r.JSON(200, returnData)
		r.Abort()
		return
	}

	// token不为空，验证token是否合法
	claims, err := jwtutil.ParseToken(tokenString)
	if err != nil {

		returnData.Status = 401
		returnData.Message = "token验证未通过"
		r.JSON(200, returnData)
		r.Abort()
		return
	}
	// 验证成功
	r.Set("claims", claims)
	// r.Get()
	r.Next()

}
