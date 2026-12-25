package tea

import (
	"crypto/sha256"
	"encoding/hex"
	"hash"
)

func Bool(v bool) *bool {
	return &v
}

func Int(v int) *int {
	return &v
}

func Int64(v int64) *int64 {
	return &v
}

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
