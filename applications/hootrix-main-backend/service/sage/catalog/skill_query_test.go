package catalog

import "testing"

func TestNormalizeSkillSearchQuery_emailChinese(t *testing.T) {
	got := NormalizeSkillSearchQuery("邮件发送 skills")
	want := "send email email smtp mail"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
