package order

import (
	"sync"
)

// 用户锁，根据用户ID加锁，防止同一用户的并发请求导致数据不一致
// sync.Map是并发安全的map，可以存储任意类型的键值对
type UserLock struct {
	locks sync.Map // map[userID]*sync.Mutex
}

func NewUserLock() *UserLock {
	return &UserLock{}
}

var UserLockMap = NewUserLock()

func (ul *UserLock) Lock(userID int) {
	mutex, _ := ul.locks.LoadOrStore(userID, &sync.Mutex{})
	mutex.(*sync.Mutex).Lock()
}

func (ul *UserLock) UnLock(userID int) {
	mutex, ok := ul.locks.LoadOrStore(userID, &sync.Mutex{})
	if ok {
		mutex.(*sync.Mutex).Unlock()
	}
}
