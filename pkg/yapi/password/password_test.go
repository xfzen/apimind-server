package password

import "testing"

func TestHashMatchesYApiAlgorithm(t *testing.T) {
	got := Hash("password123", "abc123salt")
	want := "cd4080c675e789b98f44b72e51ac31a87c467d66"
	if got != want {
		t.Fatalf("Hash()=%s want %s", got, want)
	}
}

func TestVerify(t *testing.T) {
	hashed := Hash("secret", "salt")
	if !Verify("secret", "salt", hashed) {
		t.Fatal("expected password verification to pass")
	}
	if Verify("wrong", "salt", hashed) {
		t.Fatal("expected wrong password to fail")
	}
}

func TestNewSalt(t *testing.T) {
	salt, err := NewSalt()
	if err != nil {
		t.Fatalf("NewSalt() error = %v", err)
	}
	if len(salt) != 32 {
		t.Fatalf("NewSalt() length = %d want 32", len(salt))
	}
}
