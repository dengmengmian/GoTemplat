package bench

// JWT 令牌生成与解析的微基准测试。

import (
	"testing"
	"time"

	authjwt "gotribe/internal/auth/jwt"
)

func BenchmarkJWT_GenerateAccessToken(b *testing.B) {
	m := authjwt.NewManager("benchmark-secret-that-is-32-characters-long", "bench", 15*60*time.Second)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, err := m.GenerateAccessToken(1, "bench_user", "bench-project")
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkJWT_ParseAccessToken(b *testing.B) {
	// 使用较长的 TTL 避免 benchmark 期间 token 过期
	m := authjwt.NewManager("benchmark-secret-that-is-32-characters-long", "bench", 3600*time.Second)
	token, _, err := m.GenerateAccessToken(1, "bench_user", "bench-project")
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := m.ParseAccessToken(token)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkJWT_GenerateRefreshToken(b *testing.B) {
	m := authjwt.NewManager("benchmark-secret-that-is-32-characters-long", "bench", 15*60)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := m.GenerateRefreshToken()
		if err != nil {
			b.Fatal(err)
		}
	}
}
