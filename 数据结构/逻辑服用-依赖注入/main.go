package main

import (
	"errors"
	"fmt"
)

// 1. 定义一个极简版的 Template 结构体（模拟标准库的 template.Template）
type Template struct {
	Files []string // 记录解析过的内容
}

// =========================================================================
// 核心技巧 A：定义两种“读文件的方式”（函数作为参数使用）
// 它们的函数签名一模一样：都是接收 string，返回 (string, error)
// =========================================================================

// 方式 1：模拟从电脑硬盘（操作系统）读文件
func readFileOS(filename string) (string, error) {
	return "[从硬盘读取] " + filename + " 的内容", nil
}

// 方式 2：模拟从内存/虚拟文件系统读文件（比如 Go 的 embed.FS）
func readFileMemory(filename string) (string, error) {
	return "[从内存读取] " + filename + " 的内容", nil
}

// =========================================================================
// 核心技巧 B：底层真正干活的私有函数（首字母小写 p）
// 它被上面的公开函数复用，既能“新建”，也能“追加”，还能“换读取方式”
// =========================================================================
func parseFiles(t *Template, readFile func(string) (string, error), filenames ...string) (*Template, error) {
	if len(filenames) == 0 {
		return nil, errors.New("至少需要传入一个文件名")
	}

	// 【知识点：为什么传 nil？】
	// 如果外面传进来的是 nil，说明没有现成的模板，就在这里新建一个
	if t == nil {
		fmt.Println("  -> 收到 t == nil，新建一个 Template 对象")
		t = &Template{} // 创建结构体并取指针
	} else {
		fmt.Println("  -> 收到已有的 Template 对象，准备往里面追加文件")
	}

	// 遍历可变参数 filenames（在函数内部，它就是一个普通的切片 []string）
	for _, name := range filenames {
		// 调用传进来的函数参数 readFile（可能是 readFileOS，也可能是 readFileMemory）
		content, err := readFile(name)
		if err != nil {
			return nil, err
		}
		t.Files = append(t.Files, content)
	}

	// 【知识点：多返回值 + 指针】返回模板指针和 nil（表示无错误）
	return t, nil
}

// =========================================================================
// 对外暴露的公开函数/方法（首字母大写 P）
// 它们自己不干活，全都在“甩锅”给底层的 parseFiles
// =========================================================================

// 场景 1：从零开始，从硬盘解析文件（这就是你问的那 3 行代码！）
// 【知识点：filenames ...string】把零散参数“打包”成切片
func ParseFiles(filenames ...string) (*Template, error) {
	// 【知识点：filenames...】把切片“拆包”再传给下一个可变参数函数
	// 传 nil：让底层新建模板；传 readFileOS：指定用硬盘读取
	return parseFiles(nil, readFileOS, filenames...)
}

// 场景 2：往已有的模板 t 里，继续追加硬盘文件（绑定在 *Template 上的方法）
func (t *Template) ParseFiles(filenames ...string) (*Template, error) {
	// 注意这里第一个参数传的是 t 本身，而不是 nil！
	return parseFiles(t, readFileOS, filenames...)
}

// 场景 3：从零开始，从内存解析文件
func ParseMemory(filenames ...string) (*Template, error) {
	// 注意这里第二个参数换成了 readFileMemory！底层逻辑一行都不用改
	return parseFiles(nil, readFileMemory, filenames...)
}

// =========================================================================
// 主函数：实际运行看看效果
// =========================================================================
func main() {
	fmt.Println("=== 演示 1：调用 ParseFiles（传 nil 新建 + 传多个可变参数） ===")
	// 可以一次传 1 个、2 个或任意多个文件名
	t1, err := ParseFiles("header.html", "index.html")
	if err != nil {
		panic(err)
	}
	fmt.Println("t1 当前包含：", t1.Files)

	fmt.Println("\n=== 演示 2：调用 t1.ParseFiles（复用同一个底层函数，往 t1 里追加） ===")
	_, err = t1.ParseFiles("footer.html")
	if err != nil {
		panic(err)
	}
	fmt.Println("t1 追加后包含：", t1.Files)

	fmt.Println("\n=== 演示 3：调用 ParseMemory（更换 readFile 函数参数） ===")
	t2, err := ParseMemory("embed_page.html")
	if err != nil {
		panic(err)
	}
	fmt.Println("t2 当前包含：", t2.Files)
}

// 编程思想：
// 假设我们有一个核心结构体用来存放数据。我们可以先写多个私有读取函数，分别负责从不同介质（如硬盘、内存、网络）读取数据；再定义一个通用的底层私有函数，它接收任意一个读取函数作为参数，负责把读出来的数据统一处理并塞进核心结构体里。最后，我们对外提供几个公开的封装函数，在里面按需搭配好对应的读取函数，调用底层函数并直接返回执行结果。

// 这是一种**“核心逻辑复用 + 依赖注入（策略模式）”**的分层设计：

// 数据层：定义一个核心结构体用于承载最终数据。
// 介质层：定义一组签名相同的私有函数，分别实现不同存储介质的数据读取逻辑。
// 核心层：抽离一个通用的底层私有函数，通过函数参数接收具体的读取策略，统一完成数据解析、填充与错误处理。
// 接口层：对外暴露多个职责清晰的导出函数（Exported Functions），作为轻量级入口，内部仅负责装配默认参数与对应的读取函数，并将底层函数的执行结果透传返回。