package main

import "fmt"

// 1.定义一个业务需要的处理器接口
type Processor interface {
	Process(data string)
}

// 2.定义一个与接口方法签名一致的函数类型
type ProcessorFunc func(data string)

// 3. 函数实现接口
func (f ProcessorFunc) Process(data string) {
	f(data)
}

// 框架提供的执行函数，他只认Processor接口
func ExecuteFunc(p Processor, data string) {
	fmt.Println("--- 开始任务 ---")
	p.Process(data)
	fmt.Println("--- 任务结束 ---")
}

func main() {

	sendMain := func(data string) {
		fmt.Println("正在发送邮件通知:", data)
	}

	ExecuteFunc(ProcessorFunc(sendMain), "用户订单")
}

// 普通函数 ──(类型转换)──> 自定义函数类型() ──(绑定方法)──> 隐式实现接口()
//                          └─────────── 充当适配器 ───────────┘
