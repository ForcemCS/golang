package main

import (
	"fmt"
)

type EmptyInterface interface{}

func Sum1(args ...EmptyInterface) int {
	rect := 0
	// 每个接口值都包含动态类型和动态值
	// ele（接口变量）
	//  │
	//  ├── 动态类型 ──────► 用于匹配 case
	//  │
	//  └── 动态值   ──────► 用于初始化 v
	for _, ele := range args {
		switch v := ele.(type) {
		case int:
			rect += v
		case float32:
			rect += int(v)
		default:
			fmt.Printf("不支持的数据类型%T 值为%v\n", ele, ele)
		}
	}

	return rect
}

func main37() {
	rect := Sum1(1, float32(3.14), "aaa")
	fmt.Println(rect)

	// ----------------

	//类型断言

	var a any

	a = "ccc"

	if v, ok := a.(int); ok {
		fmt.Printf("%d\n", v)
	}
}
