package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/spf13/pflag"
)

var (
	successCount int32 = 0 // 抢购成功数
	failCount    int32 = 0 // 抢购失败数
	requestCount int32 = 0 // 请求发送数
)

const seckillUrl = "http://localhost:8080/api/v1/seckill/vouchers"

type seckillBody struct {
	VoucherId int `json:"voucherId"`
	UserId    int `json:"userId"`
}

func main() {
	var (
		requests  int
		voucherId int
		mode      string
		userId    int
	)

	// Command line flags
	pflag.IntVarP(&requests, "requests", "n", 200, "总请求数")
	pflag.IntVarP(&voucherId, "voucher", "v", 15, "优惠券ID (请确保数据库中存在且有库存)")
	pflag.StringVarP(&mode, "mode", "m", "inventory", "测试模式: 'inventory' (多用户抢购) 或 'repeat' (单用户重复请求)")
	pflag.IntVarP(&userId, "user", "u", 1001, "起始用户ID")
	pflag.Parse()

	fmt.Printf(">>> 开始并发测试 | 模式: %s | 请求数: %d | 优惠券ID: %d <<<\n", mode, requests, voucherId)

	wg := &sync.WaitGroup{}
	wg.Add(requests)

	startTime := time.Now()

	for i := 0; i < requests; i++ {
		currentUserId := userId
		if mode == "inventory" {
			currentUserId = userId + i // 模拟不同用户
		}
		// 如果是 'repeat' 模式，currentUserId 保持不变，模拟同一用户刷单

		go func(vId, uId int) {
			defer wg.Done()
			sendSeckillRequest(vId, uId)
		}(voucherId, currentUserId)
	}

	wg.Wait()
	duration := time.Since(startTime)

	fmt.Println("\n---------------- 测试结果 ----------------")
	fmt.Printf("耗时: %v\n", duration)
	fmt.Printf("发送请求总数: %d\n", requestCount)
	fmt.Printf("成功响应 (200 OK): %d\n", successCount)
	fmt.Printf("失败响应 (非200): %d\n", failCount)

	if mode == "repeat" {
		if successCount > 1 {
			fmt.Println("\n[❌ 验证失败] '一人一单' 规则未生效！同一用户抢到了多张券。")
		} else if successCount == 1 {
			fmt.Println("\n[✅ 验证通过] '一人一单' 规则生效。用户只抢到了一张券。")
		} else {
			fmt.Println("\n[⚠️ 警告] 用户未抢到任何券，可能是没有库存或逻辑错误。")
		}
	} else {
		// 多用户模式
		fmt.Printf("\n[ℹ️ 库存扣减验证] 请检查数据库中的库存减少量是否等于 %d (或受限于剩余库存)。\n", successCount)
	}
	fmt.Println("------------------------------------------")
}

func sendSeckillRequest(voucherId, userId int) {
	atomic.AddInt32(&requestCount, 1)

	data := seckillBody{VoucherId: voucherId, UserId: userId}
	jsonData, _ := json.Marshal(data)

	client := &http.Client{Timeout: 5 * time.Second}
	req, _ := http.NewRequest("POST", seckillUrl, bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		// fmt.Printf("Request Error: %v\n", err)
		atomic.AddInt32(&failCount, 1)
		return
	}
	defer resp.Body.Close()

	// 读取Body以复用连接，同时确保请求完成
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == 200 {
		atomic.AddInt32(&successCount, 1)
	} else {
		atomic.AddInt32(&failCount, 1)
		// 仅打印前几个错误，避免刷屏
		if atomic.LoadInt32(&failCount) <= 5 {
			fmt.Printf("请求失败: Status %d | Body: %s\n", resp.StatusCode, string(body))
		}
	}
}
