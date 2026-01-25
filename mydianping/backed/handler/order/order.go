package order

import (
	"context"
	"log/slog"
	"mydianping/backed/dal/model"
	"mydianping/backed/dal/query"
	"mydianping/backed/db"
	"mydianping/backed/pkg/response"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// order.go 包含处理订单相关请求的处理器函数

// 定义
const (
	countBits = 32
	incr      = "incr:"
)

// 生成分布式id, 这个是订单id。不是优惠卷id
// 分布式ID组成：时间戳+序列号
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
	var req seckillRequest
	err := c.BindJSON(&req)
	if err != nil {
		slog.Error("bind json bad", "err", err)
		response.Error(c, response.ErrBind)
		return
	}

	// 1.生成订单id (需在Lua脚本前生成，以便传入脚本写入Stream)
	orderId := NextId("order")

	// 2.执行lua脚本
	// Keys: [voucherId, userId, orderId]
	res, err := adjustSeckillScript.Run(context.Background(), db.RedisDb, []string{
		strconv.Itoa(req.VoucherId),
		strconv.Itoa(req.UserId),
		strconv.FormatInt(orderId, 10),
	}).Result()
	if err != nil {
		slog.Error("run script bad", "err", err)
		response.Error(c, response.ErrDatabase)
		return
	}

	// 3.检查返回值
	// 如果返回值为0，说明秒杀成功
	// 如果返回值为1，说明库存不足
	// 如果返回值为2，说明订单已存在
	// 需要注意，res的类型是interface{}，需要转换。
	if res.(int64) != 0 {
		// if res != 0 {
		var e string
		if res == 1 {
			e = "stock not enough"
		} else {
			e = "order already exist"
		}
		response.Error(c, response.ErrDatabase, e)
		return
	}

	// 开启新协程,异步更新数据库，已经迁移至mq.go中消费
	// go CreateOrder(req, &model.TbSeckillVoucher{VoucherID: uint64(req.VoucherId)})

	// 5.返回订单id
	response.Success(c, gin.H{"orderId": orderId})
}

// func createVoucherOrder(orderId int64, req seckillResquest) (int64, error) {
// 	order := model.TbVoucherOrder{
// 		// ID:        NextId("order"),
// 		ID:        orderId,
// 		VoucherID: uint64(req.VoucherId),
// 		UserID:    uint64(req.UserId),
// 	}

// 	//处理两张表(订单表，秒杀卷表)，使用事务
// 	q := query.Use(db.DB)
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

func CreateOrder(voucherId int, userId int, orderId int) error {
	order := model.TbVoucherOrder{
		ID:        int64(orderId),
		VoucherID: uint64(voucherId),
		UserID:    uint64(userId),
	}

	//处理两张表(订单表，秒杀卷表)，使用事务
	q := query.Use(db.DB)
	return q.Transaction(func(tx *query.Query) error {
		// 合法，库存数量减1
		//使用update，要是没有该条数据，不会返回gorm.ErrRecordNotFound或者有错误的。
		info, err := tx.TbSeckillVoucher.Where(tx.TbSeckillVoucher.VoucherID.Eq(uint64(voucherId)), tx.TbSeckillVoucher.Stock.Gt(0)).UpdateSimple(tx.TbSeckillVoucher.Stock.Add(-1))
		if err != nil {
			return response.WrapBusinessError(response.ErrDatabase, err, "")
		}
		if info.RowsAffected == 0 {
			slog.Warn("库存扣减失败", "voucherID", voucherId, "reason", "库存不足或券不存在")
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
