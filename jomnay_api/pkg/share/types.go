package share

// UserContext is the logged-in user, read from the JWT by the middleware
type UserContext struct {
	UserID int64
	Email  string
}

const UserContextKey = "UserContext"
