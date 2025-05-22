package ctx_key

import "context"

type UserContextKey string

const UserKey UserContextKey = "userID"

func GetUser(ctx context.Context) string {
	if userID, ok := ctx.Value(UserKey).(string); ok {
		return userID
	}
	return ""
}

func SetUser(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, UserKey, userID)
}
