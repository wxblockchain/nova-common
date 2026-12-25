package tea

import (
	"crypto/sha256"
	"encoding/hex"
	"hash"
)

// Bool 包装bool类型，返回指针
// Deprecated: for go1.26, use new(bool) directly
// 用于在需要指针参数的地方传递布尔值
// 例如：在调用函数时，需要传递一个布尔值，但是该函数的参数是 *bool 类型
// 可以使用 Bool 函数将布尔值包装成指针，然后传递给函数
// 注意：如果布尔值为 false，传递给函数的指针指向的内存地址是 nil，而不是 false
// 所以，在调用函数时，需要检查指针是否为 nil，而不是直接使用指针
// 例如：
// func SomeFunc(b *bool) {
//   if b == nil {
//     return
//   }
//   if *b {
//     // 布尔值为 true
//   } else {
//     // 布尔值为 false
//   }
// }
// 参数
//   v bool - 布尔值
// 返回
//   *bool - 指向布尔值的指针
func Bool(v bool) *bool {
	return &v
}

// Int 包装int类型，返回指针
// Deprecated: for go1.26, use new(int) directly
// 用于在需要指针参数的地方传递整数值
// 例如：在调用函数时，需要传递一个整数值，但是该函数的参数是 *int 类型
// 可以使用 Int 函数将整数值包装成指针，然后传递给函数
// 参数
//   v int - 整数值
// 返回
//   *int - 指向整数值的指针
func Int(v int) *int {
	return &v
}

// Int64 包装int64类型，返回指针
// Deprecated: for go1.26, use new(int64) directly
// 用于在需要指针参数的地方传递整数值
// 例如：在调用函数时，需要传递一个整数值，但是该函数的参数是 *int64 类型
// 可以使用 Int64 函数将整数值包装成指针，然后传递给函数
// 参数
//   v int64 - 整数值
// 返回
//   *int64 - 指向整数值的指针
func Int64(v int64) *int64 {
	return &v
}

// String 包装string类型，返回指针
// Deprecated: for go1.26, use new(string) directly
// 用于在需要指针参数的地方传递字符串值
// 例如：在调用函数时，需要传递一个字符串值，但是该函数的参数是 *string 类型
// 可以使用 String 函数将字符串值包装成指针，然后传递给函数
// 参数
//   v string - 字符串值
// 返回
//   *string - 指向字符串值的指针
func String(v string) *string {
	return &v
}

// Sha256 hash算法
func Sha256(data []byte) string {
	return commonHash(sha256.New, data)
}

// 通用哈希计算函数：返回16进制哈希字符串
// hashFunc：哈希算法构造函数（如sha256.New、md5.New）
// data：待计算哈希的字节切片
func commonHash(hashFunc func() hash.Hash, data []byte) string {
	h := hashFunc()
	h.Write(data)
	hashBytes := h.Sum(nil)
	return hex.EncodeToString(hashBytes)
}
