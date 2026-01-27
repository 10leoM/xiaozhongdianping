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

const (
	baseUrl    = "http://localhost:8080/api/v1"
	seckillUrl = baseUrl + "/seckill/vouchers"
	voucherUrl = baseUrl + "/vouchers"
)

type seckillBody struct {
	VoucherId int `json:"voucherId"`
	UserId    int `json:"userId"`
}

type VoucherReq struct {
	ShopId      int    `json:"shopId"`
	Title       string `json:"title"`
	SubTitle    string `json:"subTitle"`
	Rules       string `json:"rules"`
	PayValue    int    `json:"payValue"`
	ActualValue int    `json:"actualValue"`
	Type        int    `json:"type"`      // 0: ordinary, 1: seckill
	Stock       int    `json:"stock"`     // 库存
	BeginTime   string `json:"beginTime"` // 优惠券生效时间
	EndTime     string `json:"endTime"`   // 优惠券过期时间
}

type VoucherResp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		VoucherId int `json:"voucherId"`
	} `json:"data"`
}

func main() {
	var (
		requests    int
		customVId   int
		mode        string
		userId      int
		skipCreate  bool
		stockAmount int
	)

	// Command line flags
	pflag.IntVarP(&requests, "requests", "n", 200, "总请求数")
	pflag.IntVarP(&customVId, "voucher", "v", 0, "指定优惠券ID (0表示自动创建新券)")
	pflag.StringVarP(&mode, "mode", "m", "inventory", "测试模式: 'inventory' (多用户抢购) 或 'repeat' (单用户重复请求)")
	pflag.IntVarP(&userId, "user", "u", 1001, "起始用户ID")
	pflag.IntVarP(&stockAmount, "stock", "s", 100, "创建新券时的库存数量")
	pflag.BoolVar(&skipCreate, "skip-create", false, "跳过创建优惠券步骤")
	pflag.Parse()

	targetVoucherId := customVId

	if customVId == 0 && !skipCreate {
		fmt.Println(">>> 步骤 1: 创建全新的秒杀优惠券 <<<")
		newId := createSeckillVoucher(stockAmount)
		if newId > 0 {
			targetVoucherId = newId
			fmt.Printf("✅ 优惠券创建成功! ID: %d, 库存: %d\n", targetVoucherId, stockAmount)
		} else {
			fmt.Println("❌ 优惠券创建失败，终止测试")
			return
		}
	} else if targetVoucherId == 0 {
		fmt.Println("❌ 未指定优惠券ID且选择了跳过创建，无法继续。")
		return
	}

	fmt.Printf("\n>>> 步骤 2: 开始并发抢购测试 | ID: %d | 模式: %s | 请求数: %d <<<\n", targetVoucherId, mode, requests)
	// 给一点缓冲时间让数据同步（如果是异步架构的话，虽然这里直接调API应该是同步的）
	time.Sleep(100 * time.Millisecond)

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
		}(targetVoucherId, currentUserId)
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
			fmt.Println("\n[⚠️ 警告] 用户未抢到任何券，可能是库存不足或逻辑错误。")
		}
	} else {
		// 多用户模式
		fmt.Printf("\n[ℹ️ 库存扣减验证] 理论成功数应 <= %d (库存)。实际成功: %d\n", stockAmount, successCount)
		if int(successCount) > stockAmount {
			fmt.Println("[❌ 严重问题] 出现超卖！成功订单数超过了库存数。")
		} else if int(successCount) == stockAmount {
			fmt.Println("[✅ 完美] 库存完全消耗，未超卖。")
		} else {
			fmt.Println("[ℹ️ 正常] 库存充足或有部分失败，未超卖。")
		}
	}
	fmt.Println("------------------------------------------")
}

func createSeckillVoucher(stock int) int {
	now := time.Now()
	// 开始时间在 1分钟前，结束时间在 1小时后
	beginTime := now.Add(-1 * time.Minute).Format("2006-01-02 15:04:05")
	endTime := now.Add(1 * time.Hour).Format("2006-01-02 15:04:05")

	req := VoucherReq{
		ShopId:      1,
		Title:       "并发测试专用券",
		SubTitle:    "Testing Voucher",
		Rules:       "Limit 1 per user",
		PayValue:    100,
		ActualValue: 1000,
		Type:        1, // 秒杀券
		Stock:       stock,
		BeginTime:   beginTime,
		EndTime:     endTime,
	}

	jsonData, _ := json.Marshal(req)
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post(voucherUrl, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("Failed to create voucher: %v\n", err)
		return 0
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)
	var vResp VoucherResp
	if err := json.Unmarshal(bodyBytes, &vResp); err != nil {
		fmt.Printf("Failed to decode response: %v\n", err)
		return 0
	}

	if vResp.Code != 200 && vResp.Code != 0 { // 假设 0 或 200 是成功
		// 有些系统可能成功Code不是200，但这里我们先假设
		// 如果response pkg是标准的 gin wrapper，通常 0 是 Successful (if following common patterns) or HTTP 200.
		// Let's assume response.Success uses a specific code.
		// If using `mydianping/backed/pkg/response`, let's check it fast if we can.
		// The previous read_file showed response.HandleBusinessResult...
		// But let's check the Data.VoucherId presence.
	}

	if vResp.Data.VoucherId == 0 {
		fmt.Printf("Creation failed (No ID returned). Response: %s\n", string(bodyBytes))
		return 0
	}

	return vResp.Data.VoucherId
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
		atomic.AddInt32(&failCount, 1)
		return
	}
	defer resp.Body.Close()

	// 读取Body以复用连接
	io.ReadAll(resp.Body)

	if resp.StatusCode == 200 {
		atomic.AddInt32(&successCount, 1)
	} else {
		atomic.AddInt32(&failCount, 1)
	}
}
