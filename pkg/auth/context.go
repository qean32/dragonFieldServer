package auth

import "context"

// типизированный ключ, чтобы не конфликтовать со строковыми ключами из других пакетов
type ctxKey int

const UserIDKey ctxKey = 1

func WithUserID(ctx context.Context, id int) context.Context {
	return context.WithValue(ctx, UserIDKey, id)
}
