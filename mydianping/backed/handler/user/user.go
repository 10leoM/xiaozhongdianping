package user

import (
	"errors"
	"log/slog"
	"mydianping/backed/dal/query"
	"mydianping/backed/pkg/consts"
	"mydianping/backed/pkg/response"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 查看用户主页
// GET /api/v1/users/:userId/profile
func GetUserProfileById(c *gin.Context) {
	userIDStr := c.Param(consts.UserIdKey)
	userIDInt, err := strconv.Atoi(userIDStr)
	if err != nil || userIDInt <= 0 {
		slog.Error("参数验证失败", "id", userIDStr, "err", err)
		response.Error(c, response.ErrValidation, "用户ID要是正整数")
		return
	}

	// 查询用户信息
	u := query.TbUserInfo
	info, err := u.Where(u.UserID.Eq(uint64(userIDInt))).First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.Error(c, response.ErrNotFound, "用户不存在")
		return
	}
	if err != nil {
		slog.Error("Database error", "err", err)
		response.Error(c, response.ErrDatabase)
		return
	}
	response.Success(c, userInfo{
		UserID:    info.UserID,
		City:      info.City,
		Introduce: info.Introduce,
		Fans:      info.Fans,
		Followee:  info.Followee,
		Gender:    info.Gender,
		Credits:   info.Credits,
		Level:     info.Level,
		Birthday:  info.Birthday,
	})
}
