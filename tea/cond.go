package tea

// Ternary 三元运算符
// condition 条件
// trueValue 条件为true时返回的值
// falseValue 条件为false时返回的值
func Ternary[T any](cond bool, trueValue, falseValue T) T {
	if cond {
		return trueValue
	}
	return falseValue
}

// If 三元运算符
// cond 条件
// trueValue 条件为true时返回的值
// falseValue 条件为false时返回的值
func If[T any](cond bool, trueValue, falseValue T) T {
	return Ternary(cond, trueValue, falseValue)
}
