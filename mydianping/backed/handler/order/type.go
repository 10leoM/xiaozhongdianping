package order

// 定义了订单，优惠券结构体

type voucher struct {
	ShopId      int    `json:"shopId"`      // 关联的商店id
	Title       string `json:"title"`       // 优惠券标题
	SubTitle    string `json:"subTitle"`    // 优惠券副标题
	Rules       string `json:"rules"`       // 优惠券使用规则
	PayValue    int    `json:"payValue"`    // 优惠的价格
	ActualValue int    `json:"actualValue"` // 优惠券实际价值
	Type        int    `json:"type"`        // 优惠卷类型，有普通和秒杀
	Stock       int    `json:"stock"`       // 库存
	BeginTime   string `json:"beginTime"`   // 优惠券生效时间
	EndTime     string `json:"endTime"`     // 优惠券过期时间
}

// 秒杀优惠卷请求
type seckillResquest struct {
	VoucherId int `json:"voucherId"`
	UserId    int `json:"userId"`
}
