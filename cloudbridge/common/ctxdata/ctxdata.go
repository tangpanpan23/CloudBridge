package ctxdata

import (
	"context"
	"strconv"
)

const (
	UserIdKey = "user_id"
	UserNameKey = "user_name"
)

// SetUserIdToCtx 设置用户ID到上下文
func SetUserIdToCtx(ctx context.Context, userId int64) context.Context {
	return context.WithValue(ctx, UserIdKey, userId)
}

// GetUserIdFromCtx 从上下文获取用户ID
func GetUserIdFromCtx(ctx context.Context) string {
	if ctx.Value(UserIdKey) != nil {
		if userId, ok := ctx.Value(UserIdKey).(int64); ok {
			return strconv.FormatInt(userId, 10)
		}
		if userId, ok := ctx.Value(UserIdKey).(string); ok {
			return userId
		}
	}
	return ""
}

// SetUserNameToCtx 设置用户名到上下文
func SetUserNameToCtx(ctx context.Context, userName string) context.Context {
	return context.WithValue(ctx, UserNameKey, userName)
}

// GetUserNameFromCtx 从上下文获取用户名
func GetUserNameFromCtx(ctx context.Context) string {
	if ctx.Value(UserNameKey) != nil {
		if userName, ok := ctx.Value(UserNameKey).(string); ok {
			return userName
		}
	}
	return ""
}
