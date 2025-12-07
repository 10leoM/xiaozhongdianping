package order

import (
	"sync"
)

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
