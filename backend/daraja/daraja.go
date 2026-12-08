package daraja

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/joanouma/TakaSmart/backend/config"
)

// ErrNotConfigured is returned when required Daraja settings are missing.
var ErrNotConfigured = errors.New("daraja is not configured (check DARAJA_KEY, DARAJA_SECRET, DARAJA_SHORTCODE, DARAJA_SECURITY_CREDENTIAL, CALLBACK_BASE_URL)")

var httpClient = &http.Client{Timeout: 15 * time.Second}

// Access tokens last 1 hour; refresh a little early.
const tokenLifetime = 50 * time.Minute

var (
	tokenMu     sync.Mutex
	cachedToken string
	tokenExpiry time.Time
)

type B2CPayoutRequest struct {
	PhoneNumber string
	Amount      int // whole KES
}

// b2cRequest is the body sent to the B2C payment endpoint.
type b2cRequest struct {
	InitiatorName      string `json:"InitiatorName"`
	SecurityCredential string `json:"SecurityCredential"`
	CommandID          string `json:"CommandID"`
	Amount             int    `json:"Amount"`
	PartyA             string `json:"PartyA"`
	PartyB             string `json:"PartyB"`
	Remarks            string `json:"Remarks"`
	QueueTimeOutURL    string `json:"QueueTimeOutURL"`
	ResultURL          string `json:"ResultURL"`
	Occasion           string `json:"Occasion"`
}

// b2cResponse is the synchronous acknowledgement from Daraja.
type b2cResponse struct {
	ConversationID           string `json:"ConversationID"`
	OriginatorConversationID string `json:"OriginatorConversationID"`
	ResponseCode             string `json:"ResponseCode"`
	ResponseDescription      string `json:"ResponseDescription"`
}

// ResultCallback is the asynchronous result Daraja POSTs to ResultURL / QueueTimeOutURL.
type ResultCallback struct {
	Result struct {
		ResultType               int    `json:"ResultType"`
		ResultCode               int    `json:"ResultCode"`
		ResultDesc               string `json:"ResultDesc"`
		OriginatorConversationID string `json:"OriginatorConversationID"`
		ConversationID           string `json:"ConversationID"`
		TransactionID            string `json:"TransactionID"`
	} `json:"Result"`
}

// MinCallbackSecretLen is the shortest acceptable CALLBACK_SECRET.
const MinCallbackSecretLen = 16

// Configured reports whether the settings needed for B2C payouts are present.
func Configured(cfg *config.Config) bool {
	return cfg.DarajaKey != "" && cfg.DarajaSecret != "" &&
		cfg.DarajaShortcode != "" && cfg.DarajaSecurityCredential != "" &&
		cfg.CallbackBaseURL != "" && len(cfg.CallbackSecret) >= MinCallbackSecretLen
}

// CallbackPaths returns the URL paths Daraja posts results and timeouts to.
// The secret is embedded in the path because Daraja does not sign callbacks:
// only URLs we generated are accepted. Returns empty strings if no valid
// secret is set, so callers never register an open route.
func CallbackPaths(cfg *config.Config) (result, timeout string) {
	if len(cfg.CallbackSecret) < MinCallbackSecretLen {
		return "", ""
	}
	return "/api/mpesa/b2c/result/" + cfg.CallbackSecret,
		"/api/mpesa/b2c/timeout/" + cfg.CallbackSecret
}

// NormalizePhone converts 07XXXXXXXX, +2547XXXXXXXX or 2547XXXXXXXX to 2547XXXXXXXX.
func NormalizePhone(phone string) string {
	p := strings.NewReplacer(" ", "", "-", "", "+", "").Replace(phone)
	if strings.HasPrefix(p, "0") {
		p = "254" + p[1:]
	}
	return p
}

func accessToken(cfg *config.Config) (string, error) {
	tokenMu.Lock()
	defer tokenMu.Unlock()

	if cachedToken != "" && time.Now().Before(tokenExpiry) {
		return cachedToken, nil
	}

	req, err := http.NewRequest("GET", cfg.DarajaBaseURL+"/oauth/v1/generate?grant_type=client_credentials", nil)
	if err != nil {
		return "", err
	}
	creds := base64.StdEncoding.EncodeToString([]byte(cfg.DarajaKey + ":" + cfg.DarajaSecret))
	req.Header.Set("Authorization", "Basic "+creds)

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("token request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token request returned %d: %s", resp.StatusCode, body)
	}

	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &out); err != nil || out.AccessToken == "" {
		return "", fmt.Errorf("token response missing access_token: %s", body)
	}

	cachedToken = out.AccessToken
	tokenExpiry = time.Now().Add(tokenLifetime)
	return cachedToken, nil
}

// InitiatePayout sends a B2C payment request. It returns Daraja's ConversationID,
// which the result callback uses to identify this payout. A nil error means
// Daraja accepted the request; the final outcome arrives via the callback.
func InitiatePayout(cfg *config.Config, req B2CPayoutRequest) (string, error) {
	if !Configured(cfg) {
		return "", ErrNotConfigured
	}
	if req.Amount < 1 {
		return "", fmt.Errorf("amount must be at least 1 KES, got %d", req.Amount)
	}

	token, err := accessToken(cfg)
	if err != nil {
		return "", err
	}

	resultPath, timeoutPath := CallbackPaths(cfg)
	if resultPath == "" {
		return "", ErrNotConfigured
	}

	body, err := json.Marshal(b2cRequest{
		InitiatorName:      cfg.DarajaInitiator,
		SecurityCredential: cfg.DarajaSecurityCredential,
		CommandID:          "BusinessPayment",
		Amount:             req.Amount,
		PartyA:             cfg.DarajaShortcode,
		PartyB:             NormalizePhone(req.PhoneNumber),
		Remarks:            "TakaSmart weighbridge payment",
		QueueTimeOutURL:    cfg.CallbackBaseURL + timeoutPath,
		ResultURL:          cfg.CallbackBaseURL + resultPath,
		Occasion:           "Waste payout",
	})
	if err != nil {
		return "", err
	}

	httpReq, err := http.NewRequest("POST", cfg.DarajaBaseURL+"/mpesa/b2c/v1/paymentrequest", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Authorization", "Bearer "+token)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("b2c request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("b2c request returned %d: %s", resp.StatusCode, respBody)
	}

	var out b2cResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		return "", fmt.Errorf("invalid b2c response: %w", err)
	}
	if out.ResponseCode != "0" {
		return "", fmt.Errorf("b2c rejected (code %s): %s", out.ResponseCode, out.ResponseDescription)
	}
	return out.ConversationID, nil
}
