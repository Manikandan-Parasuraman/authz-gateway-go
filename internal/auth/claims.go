package auth

// Claims represents JWT token claims
type Claims struct {
	UserID string
	Roles  []string
}
