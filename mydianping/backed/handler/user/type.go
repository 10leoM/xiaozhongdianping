package handler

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
