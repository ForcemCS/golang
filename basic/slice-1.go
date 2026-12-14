package main

import "fmt"

func Demo(numbers ...int) {
	fmt.Printf("参数类型: %T\n", numbers)
	fmt.Printf("参数内容: %v\n", numbers)
	fmt.Printf("切片长度: %d\n", len(numbers))
	fmt.Printf("切片容量: %d\n", cap(numbers))
	fmt.Printf("是否为nil: %t\n", numbers == nil)

	fmt.Println("--------------------")
}

func main17() {

	Demo()

	a := [5]int{1, 2, 3, 4, 5}

	b := a[1:4] //b 此时是一个切片， 与a建立了关联关系
	fmt.Printf("%#v\n", b)

	fmt.Printf("%p\n", &a)
	fmt.Printf("%p\n", &a[0])
	fmt.Printf("%p\n", &a[1])

	fmt.Printf("%p", &b[0])
}
