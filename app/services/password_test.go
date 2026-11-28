package services

import "testing"

func TestValidatePassword(t *testing.T) {
	valid := []string{"Thirteen@2026", "A1b2c3d4!", "StrongPass9#"}
	for _, pwd := range valid {
		if err := ValidatePassword(pwd); err != nil {
			t.Errorf("expected %q valid, got %v", pwd, err)
		}
	}
	invalid := []string{"123456", "admin123", "password", "Ab1!", "alllowercase1", "ALLUPPERCASE1"}
	for _, pwd := range invalid {
		if err := ValidatePassword(pwd); err == nil {
			t.Errorf("expected %q invalid", pwd)
		}
	}
}

func TestRandomPasswordMeetsPolicy(t *testing.T) {
	for i := 0; i < 5; i++ {
		pwd, err := RandomPassword(16)
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		if len(pwd) != 16 {
			t.Fatalf("unexpected length %d", len(pwd))
		}
		if err := ValidatePassword(pwd); err != nil {
			t.Fatalf("generated password %q invalid: %v", pwd, err)
		}
	}
}

func TestValidateUsername(t *testing.T) {
	for _, name := range []string{"admin", "user_01", "a.b-c"} {
		if err := ValidateUsername(name); err != nil {
			t.Errorf("expected %q valid: %v", name, err)
		}
	}
	for _, name := range []string{"1user", "a", "bad name", "中文账号", ""} {
		if err := ValidateUsername(name); err == nil {
			t.Errorf("expected %q invalid", name)
		}
	}
}
