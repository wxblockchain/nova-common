package env

import "strings"

type Env string

const (
	//DEV 开发环境
	DEV Env = "dev"

	//PROD 生产环境
	PROD Env = "prod"

	//UAT 验收环境
	UAT Env = "uat"

	//IT 集成环境
	IT Env = "it"

	//LOCAL 本地环境
	LOCAL Env = "local"
)

// IsDebugEnv 验证环境是否是可以调试环境
// 可调试环境包括 Local,it,dev,uat
func IsDebugEnv(env Env) bool {
	if env == LOCAL || env == IT || env == DEV || env == UAT {
		return true
	}
	if strings.EqualFold(string(env), string(DEV)) ||
		strings.EqualFold(string(env), string(IT)) ||
		strings.EqualFold(string(env), string(LOCAL)) ||
		strings.EqualFold(string(env), string(UAT)) {
		return true
	}

	return false
}
