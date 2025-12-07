package redislock

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	defaultExpiration = 5 * time.Second
)

var (
	ErrLockAlreadyHeld = errors.New("lock is already held by another client")
	ErrLockTimeout     = errors.New("failed to acquire lock within timeout")
	ErrLockNotFound    = errors.New("lock not found or already released")
)

type RedisLock struct {
	key        string
	expiration time.Duration
	redisCli   *redis.Client
	id         string //锁的标识，可以用来防止误删
}

// expire: 锁的过期时间,为0则使用默认过期时间
func NewRedisLock(redis *redis.Client, key string, expire time.Duration) *RedisLock {
	if expire == 0 {
		expire = defaultExpiration
	}
	id := strings.Join(strings.Split(uuid.New().String(), "-"), "")
	return &RedisLock{
		key:        key,
		expiration: expire,
		redisCli:   redis,
		id:         id,
	}
}

// 加锁
func (l *RedisLock) Lock() error {
	ok, err := l.redisCli.SetNX(context.Background(), l.key, l.id, l.expiration).Result()
	if err != nil {
		return err
	}
	if !ok {
		return ErrLockAlreadyHeld
	}
	return nil
}

// 解锁
func (l *RedisLock) Unlock() error {
	val, err := l.redisCli.Get(context.Background(), l.key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			// 锁不存在，可能已经过期或被释放
			return ErrLockNotFound
		}
		return fmt.Errorf("failed to get lock value: %w", err)
	}

	// 确保只有持有锁的客户端才能释放锁
	if val != l.id {
		return fmt.Errorf("lock not held by this client")
	}
	// 删除锁键
	res, err := unlockScript.Run(context.Background(), l.redisCli, []string{l.key}, l.id).Result()
	if err != nil {
		return fmt.Errorf("failed to delete lock key: %w", err)
	}
	if res != 1 {
		return ErrLockNotFound
	}
	return nil
}
