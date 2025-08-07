package middleware

import (
	"context"
	"errors"
	"net/http"
)

type MethodPermissions map[string][]string

func RequireMethodPermissions(methodPerms MethodPermissions) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, err := GetUserFromContext(r.Context())
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			requiredPerms, ok := methodPerms[r.Method]
			if !ok {
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}

			if !HasPermissions(user.Permissions, requiredPerms...) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func HasPermissions(userPerms []string, requiredPerms ...string) bool {
	permSet := map[string]struct{}{}
	for _, p := range userPerms {
		permSet[p] = struct{}{}
	}

	for _, rp := range requiredPerms {
		if _, ok := permSet[rp]; !ok {
			return false
		}
	}
	return true
}

type UserContext struct {
	ID          int64
	Permissions []string
}

func GetUserFromContext(ctx context.Context) (*UserContext, error) {
	user, ok := ctx.Value("user").(*UserContext)
	if !ok {
		return nil, errors.New("no user in context")
	}
	return user, nil
}
