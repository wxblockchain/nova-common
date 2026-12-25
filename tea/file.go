package tea

import "strings"

// PathJoin 拼接文件路径
// 操作go:embed文件时，文件层级推荐使用这个方法拼接路径
// 参数
//   elem 单个路径
// 返回
//   string - 以 / 作为连接符
func PathJoin(elem ...string) string {
	return strings.Join(elem, "/")
}
