package router

import (
	"os"
	"path/filepath"
	"strings"

	blog "mydianping/backed/handler/blog"
	order "mydianping/backed/handler/order"
	shopservice "mydianping/backed/handler/shopservice"
	user "mydianping/backed/handler/user"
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
	// 处理前端静态资源引用（如 ./js/vue.js）
	r.Static("/js", filepath.Join(staticDir, "js"))
	r.Static("/css", filepath.Join(staticDir, "css"))
	r.Static("/imgs", filepath.Join(staticDir, "imgs"))

	r.GET("/", func(c *gin.Context) {
		c.File(filepath.Join(staticDir, "index.html"))
	})
	r.GET("/login", func(c *gin.Context) {
		c.File(filepath.Join(staticDir, "login.html"))
	})

	// 处理前端路由，未匹配到的路由都返回 index.html 让前端路由处理
	// 注意：API 路由需要在 NoRoute 之前定义，否则会被拦截
	// 这里的逻辑是：如果路径以 /api/ 开头，则返回 404，否则返回 index.html 或静态资源
	// 这样可以支持前端路由和后端 API 共存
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
		noauth.POST("/login", user.Login)                            // 用户登录
		noauth.POST("/send-code", user.SendCode)                     // 发送验证码
		noauth.GET("/shop/:shopId", shopservice.QueryShopById)       // 根据id查询商铺信息
		noauth.GET("/shop/type/list", shopservice.QueryShopTypeList) // 查询所有商铺信息
		noauth.POST("/seckill/vouchers", order.SeckillVoucher)       // 秒杀下单
		noauth.POST("/vouchers", order.AddVoucher)                   // 添加优惠券
		noauth.GET("/users/:id", user.GetUserProfileById)            // 获取用户个人主页信息，包含粉丝数等
		noauth.GET("/blog/:id", blog.GetBlogById)                    // 根据id查询博文
		noauth.GET("/blog/hot", blog.QueryHotBlog)                   // 查询热门博文
	}

	auth := r.Group("/api/v1")
	// 强制认证：token解析 + 认证检查
	auth.Use(middleware.OptionalJWT(), middleware.RequireAuth())
	{
		// 商户相关接口，需要登录验证
		auth.PUT("/shop", shopservice.UpdateShop)
		auth.DELETE("/shop/:shopId", shopservice.DelShop)
		auth.POST("/shop", shopservice.AddShop)

		// 博客相关接口
		auth.POST("/blog", blog.SaveBlog)                   // 发布博文
		auth.PUT("/blog/like/:id", blog.LikeBlog)           // 点赞博文
		auth.GET("/blog/likes/:id", blog.GetBlogLikes)      // 查询博文点赞列表
		auth.GET("/blog/of/me", blog.QueryMyBlog)           // 查询我的博文
		auth.GET("/blog/of/follow", blog.QueryBlogOfFollow) // 查询关注的人的博文

		// 关注相关接口
		auth.GET("/users/:userId/follow/:followId", user.IsFollow)        // 判断是否关注
		auth.POST("/users/:userId/follow/:followId", user.FollowUser)     // 关注用户
		auth.DELETE("/users/:userId/follow/:followId", user.UnfollowUser) // 取消关注
		auth.POST("/common/upload", blog.UploadBlogImages)
	}

	return r

}
