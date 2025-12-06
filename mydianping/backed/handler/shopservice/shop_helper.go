package shopservice

// 辅助函数，用于处理店铺相关的缓存和数据库操作
// 包括从缓存中获取店铺信息、从数据库中获取店铺信息、设置店铺到缓存等操作

import (
	"context"
	"encoding/json"
	"log/slog"
	"math/rand"
	"mydianping/backed/dal/model"
	"mydianping/backed/dal/query"
	"mydianping/backed/db"
	"time"

	"github.com/bytedance/sonic"
)

// 从缓存中获取店铺信息
func getShopFromCache(id string) (*model.TbShop, error) {
	// 从缓存中查找
	val, err := db.RedisDb.Get(context.Background(), shopKeyPrefix+id).Result()
	if err != nil {
		return nil, err
	}

	var shop model.TbShop
	err = sonic.Unmarshal([]byte(val), &shop)
	if err != nil {
		return nil, err
	}
	return &shop, nil
}

// 从数据库中获取店铺信息
func getShopFromDB(id int) (*model.TbShop, error) {
	shopQuery := query.TbShop
	return shopQuery.Where(shopQuery.ID.Eq(uint64(id))).First()
}

// 设置店铺到缓存
func setShopToCache(id string, shop *model.TbShop) error {
	data, err := sonic.Marshal(shop)
	if err != nil {
		slog.Error("sonic marshal error", "error", err)
		return err
	}

	// 设置过期时间，随机过期时间，避免缓存雪崩
	err = db.RedisDb.Set(context.Background(), shopKeyPrefix+id, data, shopCacheTTL*time.Second+time.Duration(rand.Int31n(10000))).Err()
	if err != nil {
		slog.Error("redis set error", "error", err)
		return err
	}
	return nil
}

// 从缓存中获取店铺类型信息
func getShopTypeFromCache() ([]*model.TbShopType, error) {
	// LRange 获取列表中的所有元素
	val, err := db.RedisDb.LRange(context.Background(), shopTypeKey, 0, -1).Result()
	if err != nil || len(val) == 0 {
		return nil, err
	}

	shopTypes := make([]*model.TbShopType, 0, len(val))
	for _, v := range val {
		var shopType model.TbShopType
		err = json.Unmarshal([]byte(v), &shopType)
		if err != nil {
			slog.Error("json unmarshal error", "error", err)
			continue
		}
		shopTypes = append(shopTypes, &shopType)
	}

	return shopTypes, nil
}

// 从数据库中获取店铺类型信息
func getShopTypeFromDB() ([]*model.TbShopType, error) {
	shopTypeQuery := query.TbShopType
	return shopTypeQuery.Find()
}

// 设置店铺类型到缓存
func setShopTypeToCache(shopTypes []*model.TbShopType) {
	// 使用管道批量操作
	pipeline := db.RedisDb.Pipeline()
	//删除原来的数据
	pipeline.Del(context.Background(), shopTypeKey)

	for _, shopType := range shopTypes {
		val, err := json.Marshal(shopType)
		if err != nil {
			slog.Error("json marshal error", "error", err)
			continue
		}
		pipeline.RPush(context.Background(), shopTypeKey, string(val))
	}

	// 设置过期时间，随机过期时间，避免缓存雪崩
	pipeline.Expire(context.Background(), shopTypeKey, shopTypeCacheTTL*time.Second+time.Duration(rand.Int31n(10000)))
	_, err := pipeline.Exec(context.Background())
	if err != nil {
		slog.Error("redis pipeline exec failed", "error", err)
	}
}
