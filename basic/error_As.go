package main

import (
	"errors"
	"fmt"
)

// 1. 定义一张“错误表格”（自定义错误结构体）
type RateLimitError struct {
	RetryAfter int    // 关键数据：要等几秒
	Reason     string // 原因
}

// 只要实现了 Error() 方法，这张表格就能当成 error 来用！
func (e RateLimitError) Error() string {
	return fmt.Sprintf("触发限流(%s)，请 %d 秒后重试", e.Reason, e.RetryAfter)
}

// 2. 底层函数：干活失败，填好表格，并用 %w 装进第 1 层文件袋
func callAPI() error {
	// 填写一张带有动态数据的错误表格
	rawErr := RateLimitError{
		RetryAfter: 15,
		Reason:     "每秒请求超过上限",
	}
	// 套上第 1 层文件袋（贴上便签）
	return fmt.Errorf("调用支付接口失败: %w", rawErr)
}

// 3. 中间层函数：再套上第 2 层文件袋
func processOrder() error {
	err := callAPI()
	if err != nil {
		return fmt.Errorf("处理订单 #10086 失败: %w", err)
	}
	return nil
}

// 4. 最上游：用 errors.As 把最里面的表格掏出来，读取具体数据！
func main() {
	err := processOrder()
	if err == nil {
		return
	}

	// 先打印给“人”看：所有便签都在，非常清晰
	fmt.Println("日志打印:", err)

	// 再用 errors.As 给“程序”看：
	// 先准备一个空盘子，用来接住掏出来的表格
	var limitErr RateLimitError

	// 去 err 套娃里翻找：如果里面藏着 RateLimitError，就掏出来放进 &limitErr 里！
	if errors.As(err, &limitErr) {
		fmt.Println("--- 程序自动决策 ---")
		fmt.Printf("识别到限流错误！原因：%s\n", limitErr.Reason)
		fmt.Printf("自动安排程序休眠 %d 秒后再重试...\n", limitErr.RetryAfter)
	} else {
		fmt.Println("这是其他未知错误，直接人工介入！")
	}
}
