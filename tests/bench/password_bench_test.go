package bench

// 密码哈希与验证的微基准测试。

import (
	"testing"

	"gotribe/internal/auth/password"
)

func BenchmarkPassword_Hash(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := password.Hash("MyS3cur3P@ssw0rd")
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPassword_Verify(b *testing.B) {
	hash, err := password.Hash("MyS3cur3P@ssw0rd")
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ok := password.Verify(hash, "MyS3cur3P@ssw0rd")
		if !ok {
			b.Fatal("verify failed")
		}
	}
}
