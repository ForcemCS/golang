package main

import (
	"errors"
	"fmt"
)

// 1.自定义错误结构体
type BizError struct {
	Code    int    //业务错误码
	Message string //给用户的提示信息
	Detial  string //内部排查详情
}

//2.实现error接口

func (e *BizError) Error() string {
	return fmt.Sprintf("[Code: %d] %s (%s)", e.Code, e.Message, e.Detial)
}

// 3.辅助函数，实例化结构体
func NewBizError(code int, msg, detial string) *BizError {
	return &BizError{
		Code:    code,
		Message: msg,
		Detial:  detial,
	}
}

func login(username string) error {
	if username == "" {
		return NewBizError(1000, "用户不能为空", "Login param validation failed") //转换为 error 接口
	}

	return nil
}

func main() {
	err := login("")

	// if err != nil {
	// 	fmt.Println(err.Error())
	// }

	if err != nil {
		// 准备一个“空变量”，用来装一会儿提取出来的 *BizError
		// 此时 bizErr 的值是 nil
		var bizerr *BizError

		// 让 errors.As 去检查 err 里是不是藏着一个 *BizError
		// 如果找到了：把找到的错误塞进 bizErr 变量里，并返回 true
		// 如果没找到：返回 false
		if errors.As(err, &bizerr) {
			fmt.Println("业务错误码:", bizerr.Code)
			fmt.Println("用户提示:", bizerr.Message)
			fmt.Println("内部详情:", bizerr.Detial)
		} else {
			fmt.Println(err)
		}
	}

}
