package main

import (
	"errors"
	"fmt"
)

var (
	ErrDividend = errors.New("被除数为0")
)

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDividend
	} else {
		return a / b, nil
	}
}

func main39() {

	c, err := divide(2, 1)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("结果:", c)

}
