package response

import "net/http"

// 允许使用的HTTP状态码白名单，不需要过多的HTTP错误码展示给用户。
var allowedHTTPStatus = map[int]struct{}{
	// 2xx 成功
	http.StatusOK: {}, // 200, 成功
	// 4xx 客户端错误
	http.StatusBadRequest:       {}, // 400, 请求参数错误
	http.StatusUnauthorized:     {}, // 401, 未认证
	http.StatusForbidden:        {}, // 403, 未授权
	http.StatusNotFound:         {}, // 404, 资源不存在
	http.StatusMethodNotAllowed: {}, // 405, 方法不允许
	// 5xx 服务器错误
	http.StatusInternalServerError: {}, // 500, 服务器内部错误
	http.StatusServiceUnavailable:  {}, // 503, 服务不可用
}

//http状态码 5开头表示服务器端错误。4开头表示客户端错误

//Code 代码从 100001 开始,1000 以下为 保留 code
// 10 00 01表示3个部分， 10表示服务，00表示模块，01表示具体错误

// 服务	模块	说明（服务 - 模块）
// 10	0	通用 - 基本错误
// 10	1	通用 - 数据库类错误
// 10	2	通用 - 认证授权类错误
// 10	3	通用 - 加解码类错误
// 11	0	其他服务 - 用户模块错误
// 11	1	其他服务  - 密钥模块错误
// 11	2	其他服务  - 策略模块错误
//通用：说明所有服务都适用的错误，提高复用性，避免重复造轮子。

// 基础错误
// code must start with 1xxxxx
const (
	ErrSuccess      int = iota + 100001 // 200, 成功
	ErrUnknown                          // 500, 未知错误
	ErrBind                             // 400, 请求绑定错误
	ErrValidation                       // 400, 验证失败
	ErrTokenInvalid                     // 400, 令牌无效
	ErrNotFound                         // 404, 资源不存在
)

// 数据库类错误
const (
	ErrDatabase        int = iota + 100101 // 500, 数据库错误
	ErrDatabaseNotFind                     // 404, 数据库资源不存在
)

// 认证授权类错误
const (
	ErrEncrypt           int = iota + 100201 // 400, 加密失败
	ErrSignatureInvalid                      // 400, 签名无效
	ErrExpired                               // 400, 过期
	ErrInvalidAuthHeader                     // 400, 无效的认证头
	ErrMissingHeader                         // 400, 缺少认证头
	ErrUnauthorized                          // 401, 未授权
	ErrPasswordIncorrect                     // 400, 密码错误
	ErrLoginFailed                           // 401, 登录失败
	ErrPermissionDenied                      // 403, 权限拒绝
)

// 编解码类错误
const (
	// ErrEncodingFailed - 500: Encoding failed due to an error with the data.
	ErrEncodingFailed int = iota + 100301 // 500, 编码失败
	ErrDecodingFailed                     // 500, 解码失败
	ErrInvalidJSON                        // 400, 无效的JSON
	ErrEncodingJSON                       // 500, 编码JSON失败
	ErrDecodingJSON                       // 500, 解码JSON失败
	// ErrInvalidYaml - 500: Data is not valid Yaml.
	ErrInvalidYaml  // 400, 无效的YAML
	ErrEncodingYaml // 500, 编码YAML失败
	ErrDecodingYaml // 500, 解码YAML失败
)

//文件目录类错误
const (
	ErrResourceNotFound      int = iota + 100401 // 404, 资源不存在
	ErrCreateFailed                              // 500, 创建失败
	ErrDeleteFailed                              // 500, 删除失败
	ErrSaveFailed                                // 500, 保存失败
	ErrMoveFailed                                // 500, 移动失败
	ErrCopyFailed                                // 500, 复制失败
	ErrReadFailed                                // 500, 读取失败
	ErrWriteFailed                               // 500, 写入失败
	ErrResourceAlreadyExists                     // 409, 资源已存在
	ErrDirectoryNotEmpty                         // 409, 目录不为空
)
