package main

import (
	"encoding/json"
	"fmt"
	"fundraising-web/auth"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type result struct {
	Data json.RawMessage `json:"data"`
	Meta struct {
		Code int `json:"code"`
	} `json:"meta"`
}

func api(t *testing.T, h http.Handler, method, path, body, token string, want int) json.RawMessage {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res := httptest.NewRecorder()
	h.ServeHTTP(res, req)
	if res.Code != want {
		t.Fatalf("%s %s: got %d, want %d; %s", method, path, res.Code, want, res.Body.String())
	}
	var out result
	if res.Code != 404 || strings.HasPrefix(res.Body.String(), "{") {
		if err := json.Unmarshal(res.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		if out.Meta.Code != want {
			t.Fatalf("response code mismatch: %d", out.Meta.Code)
		}
	}
	return out.Data
}
func register(t *testing.T, h http.Handler, name, email string) string {
	t.Helper()
	b := fmt.Sprintf(`{"name":%q,"occupation":"Student","email":%q,"password":"Synthetic-demo-password-123"}`, name, email)
	var data struct {
		Token string `json:"token"`
	}
	json.Unmarshal(api(t, h, "POST", "/api/v1/users", b, "", 201), &data)
	if data.Token == "" {
		t.Fatal("missing token")
	}
	return data.Token
}
func TestCrowdfundingFlow(t *testing.T) {
	t.Setenv("JWT_SECRET", strings.Repeat("test-only-", 4))
	db, err := openDatabase("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	h := newRouter(db)
	owner := register(t, h, "Owner", "owner@example.invalid")
	donor := register(t, h, "Donor", "donor@example.invalid")
	other := register(t, h, "Other", "other@example.invalid")
	t.Run("auth and validation", func(t *testing.T) {
		api(t, h, "POST", "/api/v1/users", `{"name":"Duplicate","occupation":"Student","email":"owner@example.invalid","password":"Synthetic-demo-password-123"}`, "", 409)
		api(t, h, "POST", "/api/v1/sessions", `{"email":"owner@example.invalid","password":"Synthetic-demo-password-123"}`, "", 200)
		api(t, h, "POST", "/api/v1/sessions", `{"email":"owner@example.invalid","password":"wrongpassword"}`, "", 401)
		api(t, h, "POST", "/api/v1/users", "{", "", 422)
		api(t, h, "GET", "/api/v1/users/fetch", "", "", 401)
		api(t, h, "GET", "/api/v1/users/fetch", "", "garbage", 401)
		api(t, h, "GET", "/api/v1/users/fetch", "", owner, 200)
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, auth.Claims{UserID: 1, RegisteredClaims: jwt.RegisteredClaims{Issuer: "crowdfunding-demo", ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour))}}).SignedString([]byte(strings.Repeat("test-only-", 4)))
		if err != nil {
			t.Fatal(err)
		}
		api(t, h, "GET", "/api/v1/users/fetch", "", token, 401)
	})
	body := `{"name":"Community garden","short_description":"Grow vegetables","description":"Fictional garden","perks":"Seed packet","goal_amount":1000000}`
	var cid struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	t.Run("campaign ownership and validation", func(t *testing.T) {
		api(t, h, "POST", "/api/v1/campaigns", body, "", 401)
		json.Unmarshal(api(t, h, "POST", "/api/v1/campaigns", body, owner, 201), &cid)
		if cid.ID == 0 || cid.Name != "Community garden" {
			t.Fatal("campaign data missing")
		}
		api(t, h, "PUT", fmt.Sprintf("/api/v1/campaigns/%d", cid.ID), body, other, 403)
		api(t, h, "GET", "/api/v1/campaigns/999999", "", "", 404)
	})
	path := fmt.Sprintf("/api/v1/campaigns/%d", cid.ID)
	var pledge struct {
		ID     int    `json:"id"`
		Status string `json:"status"`
	}
	t.Run("pledge validation and access", func(t *testing.T) {
		api(t, h, "POST", "/api/v1/transactions", fmt.Sprintf(`{"campaign_id":%d,"amount":-10}`, cid.ID), donor, 422)
		api(t, h, "POST", "/api/v1/transactions", `{"campaign_id":999999,"amount":50000}`, donor, 404)
		json.Unmarshal(api(t, h, "POST", "/api/v1/transactions", fmt.Sprintf(`{"campaign_id":%d,"amount":50000}`, cid.ID), donor, 201), &pledge)
		if pledge.Status != "pending" || pledge.ID == 0 {
			t.Fatal("bad pending pledge")
		}
		api(t, h, "POST", fmt.Sprintf("/api/v1/transactions/%d/confirm", pledge.ID), "", other, 404)
		api(t, h, "GET", path+"/transactions", "", other, 403)
		api(t, h, "POST", "/api/v1/transactions/notification", `{"transaction_status":"settlement"}`, "", 404)
	})
	confirm := fmt.Sprintf("/api/v1/transactions/%d/confirm", pledge.ID)
	t.Run("idempotent confirmation and protected totals", func(t *testing.T) {
		api(t, h, "POST", confirm, "", "", 401)
		var wg sync.WaitGroup
		results := make(chan int, 5)
		for i := 0; i < 5; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				req := httptest.NewRequest("POST", confirm, nil)
				req.Header.Set("Authorization", "Bearer "+donor)
				res := httptest.NewRecorder()
				h.ServeHTTP(res, req)
				results <- res.Code
			}()
		}
		wg.Wait()
		close(results)
		for status := range results {
			if status != 200 {
				t.Errorf("concurrent confirmation returned %d", status)
			}
		}
		api(t, h, "PUT", path, body, owner, 200)
		var totals struct {
			Current int `json:"current_amount"`
			Backers int `json:"backer_count"`
		}
		json.Unmarshal(api(t, h, "GET", path, "", "", 200), &totals)
		if totals.Current != 50000 || totals.Backers != 1 {
			t.Fatalf("incorrect totals: %+v", totals)
		}
		api(t, h, "GET", path+"/transactions", "", owner, 200)
		api(t, h, "GET", "/api/v1/transactions", "", donor, 200)
	})
}
