package limiter

// Limiter is the interface shared by token-bucket and sliding-window implementations.
type Limiter interface {
	Allow(key string) bool
	AllowN(key string, n int) bool
}
