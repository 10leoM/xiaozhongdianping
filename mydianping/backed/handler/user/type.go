package user

import (
	"fmt"
	"time"
)

const (
	userNickNamePrefix = "user:"         // 用户相关缓存前缀
	phoneKeyPrefix     = "phone:"        // 手机号相关缓存前缀
	codeExpire         = 5 * time.Minute // 验证码过期时间
)

type sendCodeRequest struct {
	Phone string `json:"phone" binding:"required,len=11"` // 手机号
}

// 登录请求参数
type loginRequest struct {
	Phone    string `json:"phone" binding:"required,len=11"`            // 手机号
	Password string `json:"password"  binding:"omitempty,min=6,max=20"` // 密码
	Code     string `json:"code" binding:"omitempty,min=4,max=6"`       // 验证码
}

// 用户响应数据
type userResponse struct {
	ID       uint64 `json:"id"`
	Phone    string `json:"phone"`
	NickName string `json:"nick_name"`
	Icon     string `json:"icon"`
}

// Validate 验证登录请求参数
func (l *loginRequest) Validate() error {
	hasPassword := l.Password != ""
	hasCode := l.Code != ""

	if !hasPassword && !hasCode {
		return fmt.Errorf("请选择密码或验证码登录")
	}
	if hasPassword && hasCode {
		return fmt.Errorf("不能同时使用密码和验证码登录")
	}
	return nil
}

// 用户信息结构体，用于返回更详细的用户资料
type userInfo struct {
	UserID    uint64    `json:"user_id"`
	City      string    `json:"city"`
	Introduce string    `json:"introduce"`
	Fans      uint32    `json:"fans"`
	Followee  uint32    `json:"followee"`
	Gender    uint32    `json:"gender"`   // 性别，0：男，1：女
	Birthday  time.Time `json:"birthday"` // 生日
	Credits   uint32    `json:"credits"`  // 积分
	Level     uint32    `json:"level"`    // 会员级别，0~9级,0代表未开通会员
}

// signInStats 签到统计结构体
type signInStats struct {
	Count int `json:"count"`
}

// loginReq 登录请求结构体（统一使用 phone 作为用户标识）
type loginReq struct {
	Phone    string `json:"phone" binding:"required"`                  // 手机号（必填）
	Password string `json:"password" binding:"omitempty,min=6,max=20"` // 密码（仅密码登录时用）
	Code     string `json:"code" binding:"omitempty,min=4,max=6"`      // 验证码（仅验证码登录时用）
}
