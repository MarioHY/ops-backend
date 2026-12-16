package auth

import (
	"scaffolddemo/config"
	"scaffolddemo/utils/jwtutil"
	"scaffolddemo/utils/logs"

	"github.com/gin-gonic/gin"
)

type UserInfo struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// 登录的逻辑
func Login(r *gin.Context) {
	// 获取前端传递的用户名密码
	userInfo := UserInfo{}
	returnData := config.NewReturnData()
	if err := r.ShouldBindBodyWithJSON(&userInfo); err != nil {
		returnData.Status = 401
		returnData.Message = err.Error()
		r.JSON(200, returnData)
		return
	}
	logs.Debug(map[string]interface{}{"用户名": userInfo.Username, "密码": userInfo.Password}, "开始验证登录信息")

	// 验证用户名和密码是否正确
	// 数据库 环境变量
	if userInfo.Username == config.Username && userInfo.Password == config.Password {
		// 认证成功
		// 生成JWT的token
		ss, err := jwtutil.GenToken(userInfo.Username)
		if err != nil {
			logs.Error(map[string]interface{}{"用户名": userInfo.Username, "错误信息": err.Error()}, "用户名密码正确，生成token失败")
			returnData.Status = 401
			returnData.Message = "生成token失败"
			r.JSON(200, returnData)
			return
		}
		// token正常生成返回给前端
		logs.Info(map[string]interface{}{"用户名": userInfo.Username}, "登录成功")
		returnData.Status = 200
		returnData.Message = "登录成功"
		returnData.Data["token"] = ss
		r.JSON(200, returnData)
		return
	} else {
		// 用户名密码错误
		returnData.Status = 401
		returnData.Message = "用户名密码错误"
		r.JSON(200, returnData)
		return
	}
}

func Logout(r *gin.Context) {
	// 实现退出逻辑
	returnData := config.NewReturnData()
	returnData.Status = 200
	returnData.Message = "退出成功"
	r.JSON(200, returnData)
	logs.Info(nil, "用户已退出")
	return
}
