package main

import (
	"fundraising-web/campaign"
	"fundraising-web/transaction"
	"fundraising-web/user"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfirmationRollsBackWhenCampaignUpdateFails(t *testing.T) {
	t.Setenv("JWT_SECRET", strings.Repeat("local-test-", 4))
	db, err := openDatabase("sqlite", filepath.Join(t.TempDir(), "rollback.db"))
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	u := user.User{Name: "Test User", Email: "rollback@example.invalid", PasswordHash: "synthetic", Role: "user"}
	if err = db.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	c := campaign.Campaign{UserID: u.ID, Name: "Test campaign", GoalAmount: 1000}
	if err = db.Create(&c).Error; err != nil {
		t.Fatal(err)
	}
	tr := transaction.Transaction{UserID: u.ID, CampaignID: c.ID, Status: "pending", Amount: 100}
	if err = db.Create(&tr).Error; err != nil {
		t.Fatal(err)
	}
	if err = db.Exec("CREATE TRIGGER reject_campaign_update BEFORE UPDATE ON campaigns BEGIN SELECT RAISE(ABORT, 'synthetic failure'); END").Error; err != nil {
		t.Fatal(err)
	}
	if _, err = transaction.NewRepository(db).ConfirmDemoPayment(tr.ID, u.ID); err == nil {
		t.Fatal("expected failure")
	}
	if err = db.First(&tr, tr.ID).Error; err != nil {
		t.Fatal(err)
	}
	if tr.Status != "pending" {
		t.Fatalf("transaction did not roll back: %s", tr.Status)
	}
	if err = db.First(&c, c.ID).Error; err != nil {
		t.Fatal(err)
	}
	if c.CurrentAmount != 0 || c.BackerCount != 0 {
		t.Fatal("campaign counters changed")
	}
}
