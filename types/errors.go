package types

import "errors"

// 领域错误集合。engine 与 httpapi 据此映射状态码与控制流。
var (
	// ErrNotFound 表示指定 subject 或版本不存在。
	ErrNotFound = errors.New("schemavault: not found")
	// ErrInvalid 表示 subject 名或模式体不合法。
	ErrInvalid = errors.New("schemavault: invalid")
	// ErrConflict 表示版本号冲突或重复登记。
	ErrConflict = errors.New("schemavault: conflict")
	// ErrCanceled 表示上下文已取消，写路径未留下任何记录。
	ErrCanceled = errors.New("schemavault: canceled")
	// ErrIncompat 表示模式体与已登记版本不兼容（仅 Compat 检查返回）。
	ErrIncompat = errors.New("schemavault: incompatible")
	// ErrDeprecated 表示目标版本已被废弃，拒绝再操作。
	ErrDeprecated = errors.New("schemavault: deprecated")
)

// IsCanceled 判断错误是否由上下文取消引起。
func IsCanceled(err error) bool {
	return err == ErrCanceled
}

// IsNotFound 判断错误是否为「不存在」。
func IsNotFound(err error) bool {
	return err == ErrNotFound
}
