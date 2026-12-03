// 下边的代码将体现接口隔离原则和可选能力设计
// 大白话就是把多个功能定义为多个接口。若某一种结构体想要多种功能，你可以选你想要实现的方法。同时可以结合类型断言，判断具不具备这种方法

package main

import "fmt"

// ==========================================
// 1. 定义规则（接口）
// ==========================================

// 【基础门槛】只要会“开机”，你就是一个合格的电器
type Appliance interface {
	TurnOn()
}

// 【附加技能】只有高端电器才有的“连 Wi-Fi”能力
type WifiConnectable interface {
	ConnectWifi()
}

// ==========================================
// 2. 造出 3 种具体的电器
// ==========================================

// 电器 A：老式电风扇（只会开机）
type OldFan struct {
	Name string
}

func (f OldFan) TurnOn() {
	fmt.Printf("【%s】呼呼转起来了！\n", f.Name)
}

// 电器 B：普通台灯（也只会开机）
type DeskLamp struct {
	Name string
}

func (l DeskLamp) TurnOn() {
	fmt.Printf("【%s】亮起来了！\n", l.Name)
}

// 电器 C：智能空调（既会开机，又自带连 Wi-Fi 技能！）
type SmartAC struct {
	Name string
}

func (ac SmartAC) TurnOn() {
	fmt.Printf("【%s】开始制冷了！\n", ac.Name)
}

func (ac SmartAC) ConnectWifi() {
	fmt.Printf("   ↳ 【%s】检测到 Wi-Fi 模块，已自动连上家庭网络！\n", ac.Name)
}

// ==========================================
// 3. 核心思想体现：统一开机 + 按需询问附加技能
// ==========================================

func BackHomeMode(devices []Appliance) {
	fmt.Println("=== 启动一键回家模式 ===")

	for _, d := range devices {
		// 第一步：基础能力大家都有，直接统一调用
		d.TurnOn()

		// 第二步：重点来了！询问这个电器 d：“你有没有连 Wi-Fi 的附加技能？”
		wifiDevice, ok := d.(WifiConnectable)
		if ok {
			// 如果有（ok == true），就调用它的高级功能
			wifiDevice.ConnectWifi()
		} else {
			// 如果没有（ok == false），完全不影响程序，和平跳过
			fmt.Println("   ↳ (老式电器没有 Wi-Fi，跳过)")
		}
	}
}

func main() {
	// 把 3 种完全不同的电器，统统塞进“电器(Appliance)”清单里
	myHome := []Appliance{
		OldFan{Name: "老式电风扇"},
		DeskLamp{Name: "普通台灯"},
		SmartAC{Name: "智能空调"},
	}

	// 一键启动！
	BackHomeMode(myHome)
}
