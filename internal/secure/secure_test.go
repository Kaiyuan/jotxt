package secure

import (
	"strings"
	"testing"
)

func TestPasswordHashRoundTrip(t *testing.T) {
	hash, err := HashPassword("Correct-Horse-42!")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword(hash, "Correct-Horse-42!") {
		t.Fatal("valid password rejected")
	}
	if VerifyPassword(hash, "wrong-password") {
		t.Fatal("wrong password accepted")
	}
}

func TestPasswordPolicy(t *testing.T) {
	valid := []string{"Correct-Horse-42!", "aB3$aB3$aB3$", "long-passphrase-9A!"}
	for _, password := range valid {
		if err := ValidatePassword(password); err != nil {
			t.Errorf("expected %q to pass: %v", password, err)
		}
	}
	invalid := []string{"short", "alllowercase1", "ALLUPPERCASE1", "1234567890", "aaaaaaaaaaaa"}
	for _, password := range invalid {
		if err := ValidatePassword(password); err == nil {
			t.Errorf("expected %q to fail", password)
		}
	}
}

func TestEncryptDecrypt(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	sealed, err := Encrypt(key, "sk-secret-value")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(sealed, "sk-secret-value") {
		t.Fatal("ciphertext contains plaintext")
	}
	plain, err := Decrypt(key, sealed)
	if err != nil {
		t.Fatal(err)
	}
	if plain != "sk-secret-value" {
		t.Fatalf("got %q", plain)
	}
	if _, err := Decrypt([]byte("bad-key"), sealed); err == nil {
		t.Fatal("expected an error for a bad key")
	}
}

func TestUsernameAndEmail(t *testing.T) {
	for _, name := range []string{"admin", "alice", "a_b-c"} {
		if !ValidUsername(name) {
			t.Errorf("expected %q to be valid", name)
		}
	}
	for _, name := range []string{"ab", "has space", "UPPER", "a..b", "-dash"} {
		if ValidUsername(name) {
			t.Errorf("expected %q to be invalid", name)
		}
	}
	if !ValidEmail("you@example.com") {
		t.Fatal("expected email to be valid")
	}
	if ValidEmail("not-an-email") {
		t.Fatal("expected email to be invalid")
	}
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Public Hello": "public-hello",
		"  A  B  ":     "a-b",
		"你好 世界":        "你好-世界",
		"!!!":          "note",
	}
	for input, want := range cases {
		if got := Slugify(input, 80); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", input, got, want)
		}
	}
}
