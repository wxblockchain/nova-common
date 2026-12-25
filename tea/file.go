package tea

import "strings"

// PathJoin 拼接文件路径
// 参数
//   elem 单个路径
// 返回
//   string - 以 / 作为连接符
func PathJoin(elem ...string) string {
	return strings.Join(elem, "/")
}
