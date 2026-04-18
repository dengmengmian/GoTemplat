package password

// 本文件验证密码工具的哈希与校验能力。

import "testing"

// TestHashAndVerify 验证认证相关逻辑是否符合预期。
func TestHashAndVerify(t *testing.T) {
	hashed, err := Hash("Password123")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if !Verify(hashed, "Password123") {
		t.Fatalf("Verify() = false, want true")
	}
	if Verify(hashed, "Password124") {
		t.Fatalf("Verify() = true, want false")
	}
}

// TestValidateNew 验证认证相关逻辑是否符合预期。
func TestValidateNew(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		wantErr bool
	}{
		{name: "valid", raw: "Password123"},
		{name: "too short", raw: "Pass12", wantErr: true},
		{name: "no digit", raw: "PasswordOnly", wantErr: true},
		{name: "no letter", raw: "12345678", wantErr: true},
		{name: "leading space", raw: " Password123", wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateNew(tc.raw)
			if tc.wantErr && err == nil {
				t.Fatalf("ValidateNew() error = nil, want error")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("ValidateNew() error = %v, want nil", err)
			}
		})
	}
}
