package router

import (
	handler "mydianping/backed/handler/user"
	"mydianping/backed/middleware"
	"mydianping/backed/pkg/response"

	"github.com/gin-gonic/gin"
)

type User struct {
	Name string `json:"name" binding:"required"` //要是某字段是必有的，该tag可以使用 binding:"required"，不然就需要进行判断 if u.Name==""
	Age  int    `json:"age" `
}

func HandleNotFound(c *gin.Context) {
	response.Error(c, response.ErrNotFound, "请求的资源不存在")
}

func NewRouter() *gin.Engine {
	r := gin.Default()

	r.Static("/static", "./fronted")
	r.GET("/", func(c *gin.Context) {
		c.File("./fronted/index.html")
	})

	r.GET("/ping", func(c *gin.Context) {
		response.Success(c, "pong")
	})

	noauth := r.Group("/api/v1")
	{
		noauth.POST("/login", handler.Login)        // 用户登录
		noauth.POST("/send-code", handler.SendCode) // 发送验证码
	}

	auth := r.Group("/api/v1")
	// 强制认证：token解析 + 认证检查
	auth.Use(middleware.OptionalJWT(), middleware.RequireAuth())
	{

	}

	return r

}
