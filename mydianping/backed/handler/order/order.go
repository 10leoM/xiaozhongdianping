package order

import (
	"context"
	"errors"
	"log/slog"
	"mydianping/backed/dal/model"
	"mydianping/backed/dal/query"
	"mydianping/backed/db"
	"mydianping/backed/pkg/response"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// order.go 包含处理订单相关请求的处理器函数

// 定义
const (
	countBits = 32
	incr      = "incr:"
)

// 生成分布式id, 这个是订单id。不是优惠卷id
func NextId(keyPrefix string) int64 {
	now := time.Now().Unix()

	// 生成序列号
	//Go语言的时间格式是通过一个特定的参考时间来定义的，这个参考时间是Mon Jan 2 15:04:05 MST 2006
	date := time.Now().Format("2006:01:01") //要用2006才能确保时间格式化正确
	count, err := db.RedisDb.Incr(context.Background(), incr+keyPrefix+":"+date).Result()
	if err != nil {
		slog.Error("Incr bad", "err", err)
		return -1
	}
	//拼接并返回
	return now<<countBits | count
}

// post /api/v1/seckill/vouchers
// 秒杀订单
func SeckillVoucher(c *gin.Context) {
	var req seckillResquest
	err := c.BindJSON(&req)
	if err != nil {
		slog.Error("bind json bad", "err", err)
		response.Error(c, response.ErrBind)
		return
	}

	//1.查询该优惠卷
	seckill := query.TbSeckillVoucher
	voucher, err := seckill.Where(seckill.VoucherID.Eq(uint64(req.VoucherId))).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(c, response.ErrNotFound, "秒杀卷不存在")
			return
		}
		response.Error(c, response.ErrDatabase)
		return
	}

	//2.判断秒杀卷是否合法，开始结束时间,库存
	now := time.Now()
	if voucher.BeginTime.After(now) || voucher.EndTime.Before(now) {
		response.Error(c, response.ErrValidation, "不在秒杀时间范围内")
		return
	}
	if voucher.Stock < 1 {
		response.Error(c, response.ErrValidation, "秒杀卷已被抢空")
		return
	}

	//3.合法，创建订单
	UserLockMap.Lock(req.UserId)
	err = CreateOrder(req, voucher)
	UserLockMap.UnLock(req.UserId)
	if err != nil {
		response.HandleBusinessError(c, err)
		return
	}
	response.Success(c, gin.H{"orderId": req.OrderId})

}

// func createVoucherOrder(orderId int64, req seckillResquest) (int64, error) {
// 	order := model.TbVoucherOrder{
// 		// ID:        NextId("order"),
// 		ID:        orderId,
// 		VoucherID: uint64(req.VoucherId),
// 		UserID:    uint64(req.UserId),
// 	}

// 	//处理两张表(订单表，秒杀卷表)，使用事务
// 	q := query.Use(db.DBEngine)
// 	err := q.Transaction(func(tx *query.Query) error {
// 		//3.合法，库存数量减1
// 		info, err := tx.TbSeckillVoucher.Where(tx.TbSeckillVoucher.VoucherID.Eq(uint64(req.VoucherId)), tx.TbSeckillVoucher.Stock.Gt(0)).UpdateSimple(tx.TbSeckillVoucher.Stock.Add(-1))
// 		if err != nil {
// 			return response.WrapBusinessError(response.ErrDatabase, err, "")
// 		}
// 		if info.RowsAffected == 0 {
// 			slog.Warn("库存扣减失败", "voucherID", req.VoucherId, "reason", "库存不足或券不存在")
// 			return response.WrapBusinessError(response.ErrValidation, nil, "秒杀卷已被抢空")
// 		}

// 		err = tx.TbVoucherOrder.Omit(tx.TbVoucherOrder.PayTime, tx.TbVoucherOrder.UseTime, tx.TbVoucherOrder.RefundTime).Create(&order)
// 		if err != nil {
// 			return response.WrapBusinessError(response.ErrDatabase, err, "")
// 		}
// 		return nil
// 	})
// 	return order.ID, err
// }

func CreateOrder(req seckillResquest, voucher *model.TbSeckillVoucher) error {
	order := model.TbVoucherOrder{
		ID:        int64(NextId("order")),
		VoucherID: uint64(voucher.VoucherID),
		UserID:    uint64(req.UserId),
	}

	//处理两张表(订单表，秒杀卷表)，使用事务
	q := query.Use(db.DB)
	return q.Transaction(func(tx *query.Query) error {
		//3.合法，库存数量减1
		// 使用update，要是没有该条数据，不会返回gorm.ErrRecordNotFound或者有错误的
		// 只有库存大于0的线程才能成功更新，行级锁：MySQL在UPDATE FOR WHERE时会自动加锁
		info, err := tx.TbSeckillVoucher.Where(tx.TbSeckillVoucher.VoucherID.Eq(uint64(voucher.VoucherID)), tx.TbSeckillVoucher.Stock.Gt(0)).UpdateSimple(tx.TbSeckillVoucher.Stock.Add(-1))
		if err != nil {
			return response.WrapBusinessError(response.ErrDatabase, err, "")
		}
		if info.RowsAffected == 0 {
			slog.Warn("库存扣减失败", "voucherID", voucher.VoucherID, "reason", "库存不足或券不存在")
			return response.WrapBusinessError(response.ErrValidation, nil, "秒杀卷已被抢空")
		}

		//4.成功，创建对应的订单，并保存到数据中
		err = tx.TbVoucherOrder.Select(tx.TbVoucherOrder.ID, tx.TbVoucherOrder.UserID, tx.TbVoucherOrder.VoucherID).Create(&order)
		if err != nil {
			return response.WrapBusinessError(response.ErrDatabase, err, "")
		}
		return nil
	})
}
