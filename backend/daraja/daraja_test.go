package daraja

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/joanouma/TakaSmart/backend/config"
)

func TestNormalizePhone(t *testing.T) {
	cases := map[string]string{
		"0712345678":     "254712345678",
		"+254712345678":  "254712345678",
		"254 712-345678": "254712345678",
		"254712345678":   "254712345678",
	}
	for in, want := range cases {
		if got := NormalizePhone(in); got != want {
			t.Errorf("NormalizePhone(%q) = %q, want %q", in, got, want)
		}
	}
}

func base64Of(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// tokenCacheReset clears the cached OAuth token so each test fetches its own.
func tokenCacheReset() {
	tokenMu.Lock()
	defer tokenMu.Unlock()
	cachedToken = ""
	tokenExpiry = time.Time{}
}

func fakeSafaricom(t *testing.T, b2cCode string) (*httptest.Server, *b2cRequest) {
	tokenCacheReset()
	t.Helper()
	var captured b2cRequest
	mux := http.NewServeMux()
	mux.HandleFunc("/oauth/v1/generate", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Basic "+base64Of("key:secret") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Write([]byte(`{"access_token":"tok123","expires_in":"3599"}`))
	})
	mux.HandleFunc("/mpesa/b2c/v1/paymentrequest", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok123" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &captured)
		json.NewEncoder(w).Encode(map[string]string{
			"ConversationID":           "conv-1",
			"OriginatorConversationID": "orig-1",
			"ResponseCode":             b2cCode,
			"ResponseDescription":      "Accept the service request successfully.",
		})
	})
	return httptest.NewServer(mux), &captured
}

func testConfig(baseURL string) *config.Config {
	return &config.Config{
		DarajaBaseURL:            baseURL,
		DarajaKey:                "key",
		DarajaSecret:             "secret",
		DarajaShortcode:          "600999",
		DarajaInitiator:          "takasmart",
		DarajaSecurityCredential: "encrypted-cred",
		CallbackBaseURL:          "https://example.test",
		CallbackSecret:           testSecret,
	}
}

const testSecret = "0123456789abcdef0123"

func TestInitiatePayoutSuccess(t *testing.T) {
	srv, captured := fakeSafaricom(t, "0")
	defer srv.Close()

	conv, err := InitiatePayout(testConfig(srv.URL), B2CPayoutRequest{PhoneNumber: "0712345678", Amount: 135})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if conv != "conv-1" {
		t.Errorf("conversation id = %q, want conv-1", conv)
	}
	if captured.PartyB != "254712345678" || captured.Amount != 135 || captured.PartyA != "600999" {
		t.Errorf("unexpected request body: %+v", captured)
	}
	if captured.ResultURL != "https://example.test/api/mpesa/b2c/result/"+testSecret {
		t.Errorf("ResultURL = %q", captured.ResultURL)
	}
	if captured.QueueTimeOutURL != "https://example.test/api/mpesa/b2c/timeout/"+testSecret {
		t.Errorf("QueueTimeOutURL = %q", captured.QueueTimeOutURL)
	}
}

func TestInitiatePayoutNoSecretNoRequest(t *testing.T) {
	cfg := testConfig("http://unused")
	cfg.CallbackSecret = "short"
	if _, err := InitiatePayout(cfg, B2CPayoutRequest{PhoneNumber: "0712345678", Amount: 10}); err != ErrNotConfigured {
		t.Fatalf("err = %v, want ErrNotConfigured for a short callback secret", err)
	}
}

func TestCallbackPathsRequireSecret(t *testing.T) {
	cfg := testConfig("http://unused")
	res, to := CallbackPaths(cfg)
	if res != "/api/mpesa/b2c/result/"+testSecret || to != "/api/mpesa/b2c/timeout/"+testSecret {
		t.Errorf("paths = %q, %q", res, to)
	}
	cfg.CallbackSecret = ""
	if res, to := CallbackPaths(cfg); res != "" || to != "" {
		t.Errorf("empty secret must yield no routes, got %q, %q", res, to)
	}
	if Configured(cfg) {
		t.Error("Configured must be false without a callback secret")
	}
}

func TestInitiatePayoutRejectedByDaraja(t *testing.T) {
	srv, _ := fakeSafaricom(t, "2001")
	defer srv.Close()
	tokenCacheReset()

	if _, err := InitiatePayout(testConfig(srv.URL), B2CPayoutRequest{PhoneNumber: "0712345678", Amount: 10}); err == nil {
		t.Fatal("expected error when Daraja returns non-zero ResponseCode")
	}
}

func TestInitiatePayoutNotConfigured(t *testing.T) {
	cfg := testConfig("http://unused")
	cfg.DarajaSecurityCredential = ""
	if _, err := InitiatePayout(cfg, B2CPayoutRequest{PhoneNumber: "0712345678", Amount: 10}); err != ErrNotConfigured {
		t.Fatalf("err = %v, want ErrNotConfigured", err)
	}
}

func TestInitiatePayoutRejectsSubShillingAmount(t *testing.T) {
	if _, err := InitiatePayout(testConfig("http://unused"), B2CPayoutRequest{PhoneNumber: "0712345678", Amount: 0}); err == nil {
		t.Fatal("expected error for zero amount")
	}
}

func TestParseResultCallback(t *testing.T) {
	body := `{"Result":{"ResultType":0,"ResultCode":0,"ResultDesc":"The service request is processed successfully.","OriginatorConversationID":"o-1","ConversationID":"c-1","TransactionID":"NLJ7RT61SV"}}`
	var cb ResultCallback
	if err := json.NewDecoder(strings.NewReader(body)).Decode(&cb); err != nil {
		t.Fatal(err)
	}
	if cb.Result.ConversationID != "c-1" || cb.Result.ResultCode != 0 {
		t.Errorf("parsed callback wrong: %+v", cb.Result)
	}
}
