// 存放程序的配置信息
package config

import (
	"path"
	"runtime"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

const (
	TimeFormat string = "2006-01-02 15:04:05"
)

var (
	Port       string // 运行监听端口
	JwtSignKey string // jwt签名的key
	JwtExpTime int64  // jwt token过期时间单位,单位分钟
	Username   string
	Password   string
)

type ReturnData struct {
	Status  int                    `json:"status"`
	Message string                 `json:"message"`
	Data    map[string]interface{} `json:"data"`
}

// 自定义初始化构造函数来创建结构体
func NewReturnData() ReturnData {
	returnData := ReturnData{}
	returnData.Status = 200
	data := make(map[string]interface{})
	returnData.Data = data
	return returnData
}

func initLogConfig(logLevel string) {
	// 配置程序的日志输出级别
	if logLevel == "debug" {
		logrus.SetLevel(logrus.DebugLevel)
	} else {
		logrus.SetLevel(logrus.InfoLevel)
	}
	// 日志格式改为json
	logrus.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: TimeFormat,
		// runtime.Frame帧，可用户获取调用者返回的PC值的函数、文件或者是行信息
		CallerPrettyfier: func(f *runtime.Frame) (function string, file string) {
			// 获取文件名
			fileName := path.Base(f.File)
			return f.Function, fileName
		},
	})
	// 文件名和行号加进去
	logrus.SetReportCaller(true)
}

// 如果包里面有一个func为init，导入该包时会自动调用init
func init() {
	viper.SetDefault("LOG_LEVEL", "debug")                           // log日志输出level
	viper.SetDefault("PORT", "8080")                                 // 默认程序启动端口号
	viper.SetDefault("JWT_SIGN_KEY", "mariohy")                      //获取jwt加密的secret
	viper.SetDefault("JWT_EXPIRE_TIME", 120)                         // jwtToken过期时间，分钟单位
	viper.SetDefault("USERNAME", "DF3578910290587A3E4B504039E013C5") // 默认用户mariohy,md5
	viper.SetDefault("PASSWORD", "1A1DC91C907325C69271DDF0C944BC72") // 默认密码pass,mdt
	viper.AutomaticEnv()

	// 输出日志配置
	logLevel := viper.GetString("LOG_LEVEL") // 获取日志配置
	initLogConfig(logLevel)                  // 加载日志输出格式
	//程序启动端口号配置
	Port = viper.GetString("PORT")
	// jwt签名的key
	JwtSignKey = viper.GetString("JWT_SIGN_KEY")
	// 获取jwt过期时间的配置
	JwtExpTime = viper.GetInt64("JWT_EXPIRE_TIME")
	// 获取用户名密码
	Username = viper.GetString("USERNAME")
	Password = viper.GetString("PASSWORD")
}
