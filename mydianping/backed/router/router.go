package router

import (
	"os"
	"path/filepath"
	"strings"

	shopservice "mydianping/backed/handler/shopservice"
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

	cwd, _ := os.Getwd()
	staticDir := filepath.Join(cwd, "fronted")

	r.Static("/static", staticDir)
	r.GET("/", func(c *gin.Context) {
		c.File(filepath.Join(staticDir, "index.html"))
	})
	r.GET("/login", func(c *gin.Context) {
		c.File(filepath.Join(staticDir, "login.html"))
	})

	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/api/") {
			HandleNotFound(c)
			return
		}
		if path == "/" {
			c.File(filepath.Join(staticDir, "index.html"))
			return
		}
		relativePath := strings.TrimPrefix(path, "/")
		relativePath = filepath.Clean(relativePath)
		target := filepath.Join(staticDir, relativePath)
		if info, err := os.Stat(target); err == nil && !info.IsDir() {
			c.File(target)
			return
		}
		c.File(filepath.Join(staticDir, "index.html"))
	})

	r.GET("/ping", func(c *gin.Context) {
		response.Success(c, "pong")
	})

	noauth := r.Group("/api/v1")
	{
		noauth.POST("/login", handler.Login)                         // 用户登录
		noauth.POST("/send-code", handler.SendCode)                  // 发送验证码
		noauth.GET("/shop/:shopId", shopservice.QueryShopById)       // 根据id查询商铺信息
		noauth.GET("/shop/type/list", shopservice.QueryShopTypeList) // 查询所有商铺信息

	}

	auth := r.Group("/api/v1")
	// 强制认证：token解析 + 认证检查
	auth.Use(middleware.OptionalJWT(), middleware.RequireAuth())
	{
		// 商户相关接口，需要登录验证
		auth.PUT("/shop", shopservice.UpdateShop)
		auth.DELETE("/shop/:shopId", shopservice.DelShop)
		auth.POST("/shop", shopservice.AddShop)
	}

	return r

}
