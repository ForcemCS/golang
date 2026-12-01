package main

import (
	"fmt"
	"time"
)

type ETS struct{}

// 所有的空结构体对应的地址空间都是一样的
func allEmptyStructSame() {
	var a ETS
	var b ETS
	var c struct{}
	fmt.Printf("address of a: %p, b: %p, c: %p\n", &a, &b, &c)
}

func simulationMap() {
	set := map[int]struct{}{
		1: struct{}{},
		2: struct{}{},
		4: struct{}{},
	}

	if _, ok := set[3]; ok {
		fmt.Println("3是存在的")
	} else {
		fmt.Println("3不存在")
	}
}

func main38() {
	allEmptyStructSame()
	simulationMap()

	done := make(chan struct{})

	go func() {
		fmt.Println("开始备份数据库")
		time.Sleep(3 * time.Second)
		fmt.Println("数据库备份完成")

		done <- struct{}{}
	}()

	<-done

	fmt.Println("备份工作结束！！")
}
