package desensitize

import "testing"

func TestPhone(t *testing.T) {
	tests := map[string]string{
		"":             "",
		"1234567":      "1234567",
		"13800138000":  "138****8000",
		"861380013800": "861****3800",
	}
	for in, want := range tests {
		if got := Phone(in); got != want {
			t.Errorf("Phone(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEmail(t *testing.T) {
	if got, want := Email("alice@example.com"), "a****@example.com"; got != want {
		t.Errorf("Email() = %q, want %q", got, want)
	}
	if got := Email("not-an-email"); got != "not-an-email" {
		t.Errorf("Email() should leave invalid input unchanged, got %q", got)
	}
}

func TestIDCard(t *testing.T) {
	if got, want := IDCard("110101199001011234"), "110101****1234"; got != want {
		t.Errorf("IDCard() = %q, want %q", got, want)
	}
}

func TestName(t *testing.T) {
	if got, want := Name("张三"), "张**"; got != want {
		t.Errorf("Name() = %q, want %q", got, want)
	}
	if got, want := Name("A"), "A"; got != want {
		t.Errorf("Name() = %q, want %q", got, want)
	}
}

func TestSecret(t *testing.T) {
	if got, want := Secret("supersecretvalue"), "su****ue"; got != want {
		t.Errorf("Secret() = %q, want %q", got, want)
	}
	if got, want := Secret("short"), "****"; got != want {
		t.Errorf("Secret() = %q, want %q", got, want)
	}
}

func TestContent(t *testing.T) {
	in := `{"code":"123456"} sent to 13800138000`
	want := `{"code":"******"} sent to 1**********`
	if got := Content(in); got != want {
		t.Errorf("Content() = %q, want %q", got, want)
	}
}

func TestText(t *testing.T) {
	tests := map[string]string{
		"INSERT INTO sms_history (mobile) VALUES ('13800138000')":        "INSERT INTO sms_history (mobile) VALUES ('138****8000')",
		`INSERT INTO sms_history (content) VALUES ('{"code":"123456"}')`: `INSERT INTO sms_history (content) VALUES ('{"code":"******"}')`,
	}
	for in, want := range tests {
		if got := Text(in); got != want {
			t.Errorf("Text(%q) = %q, want %q", in, got, want)
		}
	}
}
