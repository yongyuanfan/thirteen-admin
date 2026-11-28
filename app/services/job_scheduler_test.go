package services

import (
	"testing"

	"thirteen-admin/app/models"
	"thirteen-admin/internal/base/model"
)

func TestNormalizeCron(t *testing.T) {
	cases := map[string]string{
		"0/10 * * * * ?":   "0/10 * * * * *",
		"0 0 3 * * ?":      "0 0 3 * * *",
		"0 0 3 * * * 2026": "0 0 3 * * *",
		"*/5 * * * *":      "*/5 * * * *",
	}
	for in, want := range cases {
		if got := normalizeCron(in); got != want {
			t.Errorf("normalizeCron(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestValidateCronExpression(t *testing.T) {
	valid := []string{"0/10 * * * * ?", "0 0 3 * * *", "*/5 * * * *", "0 0 3 * * * 2026"}
	for _, expression := range valid {
		if err := ValidateCronExpression(expression); err != nil {
			t.Errorf("expected %q valid, got %v", expression, err)
		}
	}
	if err := ValidateCronExpression("not a cron"); err == nil {
		t.Fatal("expected invalid cron to fail")
	}
}

func TestJobTaskRegistry(t *testing.T) {
	if !IsValidJobTarget("heartbeat") {
		t.Fatal("heartbeat should be a valid target")
	}
	if IsValidJobTarget("os.exit") {
		t.Fatal("arbitrary target must be rejected")
	}
	if len(JobTaskNames()) == 0 {
		t.Fatal("task registry should not be empty")
	}
}

func TestJobSignatureChangesWhenCronChanges(t *testing.T) {
	base := []models.Job{{BaseModel: model.BaseModel{ID: 1}, CronExpression: "0 0 3 * * *", InvokeTarget: "heartbeat", Status: "0"}}
	changed := []models.Job{{BaseModel: model.BaseModel{ID: 1}, CronExpression: "0 0 4 * * *", InvokeTarget: "heartbeat", Status: "0"}}
	if jobSignature(base) == jobSignature(changed) {
		t.Fatal("cron change must change signature")
	}
	if jobSignature(base) != jobSignature(base) {
		t.Fatal("signature must be stable")
	}
}
