package service

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func encoded(value string) string {
	return base64.StdEncoding.EncodeToString([]byte(value))
}

func TestConfigurationAndHealthResponse(t *testing.T) {
	values := map[string]string{
		"HELLO_GREETING_B64": encoded("Welcome"),
	}
	config, err := configurationFromEnv(func(name string) string { return values[name] })
	if err != nil {
		t.Fatal(err)
	}
	config.ProvisionedVersion = "10"

	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()
	serviceHandler(config).ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.Code)
	}
	var body healthResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Status != "ok" || body.Message != "Welcome from the container service." ||
		body.ProvisionedVersion != "10" {
		t.Fatalf("health response = %+v", body)
	}
}

func TestServiceAnswersOnlyGetRequests(t *testing.T) {
	handler := serviceHandler(configuration{Greeting: "Hi", BuildVersion: "build-7"})

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/health", nil))
	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status = %d, want 405", response.Code)
	}

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	var body healthResponse
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Version != "build-7" || body.Message != "Hi from the container service." {
		t.Fatalf("root response = %+v", body)
	}
}

func TestServeRequiresConfigurationAndProvisioning(t *testing.T) {
	if err := Serve(4780, func(string) string { return "" }, "v"); err == nil {
		t.Fatal("serve started without configuration")
	}
	// The provisioned-version file is absent outside the container.
	env := map[string]string{"HELLO_GREETING_B64": encoded("Hi")}
	if err := Serve(4780, func(name string) string { return env[name] }, "v"); err == nil {
		t.Fatal("serve started without provisioning metadata")
	}
}
