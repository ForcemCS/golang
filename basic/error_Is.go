// 在多层函数调用中，如何把错误“既写给程序看，又写给人看”，并且让每一层只做自己该做的决定。
package main

import (
	"errors"
	"fmt"
)

// 1. 定义哨兵错误（Sentinel Error）定义好的、可以被其他函数识别的错误值，通常称为哨兵错误
var (
	ErrNotExists      = errors.New("目录不存在")
	ErrNotPermitted   = errors.New("没有操作权限")
	ErrEmptyDirectory = errors.New("不允许删除空目录")
)

// 2. 模拟目录状态
type DirState struct {
	NotExists bool
	Forbidden bool
	Empty     bool
}

// 3. 底层函数：负责执行删除操作
func deleteDir(dir string, state DirState) error {

	if state.NotExists {
		// 目录不存在，说明已经达到了删除的目的
		return nil
	}

	if state.Forbidden {
		return fmt.Errorf("删除目录 %s: %w", dir, ErrNotPermitted)
	}

	if state.Empty {
		return fmt.Errorf("删除目录 %s: %w", dir, ErrEmptyDirectory)
	}

	fmt.Printf("目录 %s 删除成功\n", dir)

	return nil
}

// 4. 中间层函数：负责任务调度
func scheduleTask(dir string, state DirState) error {

	err := deleteDir(dir, state)

	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, ErrNotPermitted):
		// 权限问题，通知上游处理，不盲目重试
		return fmt.Errorf("任务执行失败: %w", err)

	case errors.Is(err, ErrEmptyDirectory):
		// 假设业务允许跳过空目录
		fmt.Printf("跳过空目录 %s\n", dir)
		return nil

	default:
		return fmt.Errorf("未知任务错误: %w", err)
	}
}

// 5. 最上游：负责最终处理错误
func main() {

	dir := "/a/b/c"

	state := DirState{
		Forbidden: true,
	}

	err := scheduleTask(dir, state)

	if err != nil {
		fmt.Printf("告警: %v\n", err)
		return
	}

	fmt.Println("任务执行完成")
}

// 1. NotExists: true
//   deleteDir 觉得“本来就没了，完美” → 返回 nil → scheduleTask 返回 nil → main 打印：任务执行完成。
// 2. Empty: true
//   deleteDir 报错并贴标签 → scheduleTask 拆包发现是 ErrEmptyDirectory，决定按业务规则跳过，打印 跳过空目录 /a/b/c 并消化掉错误返回 nil → main 认为一切正常，打印：任务执行完成。
// 3. Forbidden: true（当前代码）
//   deleteDir 报错并贴标签 → scheduleTask 拆包发现是 ErrNotPermitted，知道自己搞不定，再贴一层标签往上报 → main 收到最终错误，打印完整案发现场：
// 告警: 任务执行失败: 删除目录 /a/b/c: 没有操作权限。
