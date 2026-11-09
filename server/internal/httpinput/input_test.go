package httpinput_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/SaricLuka/stelis/server/internal/httpinput"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

type profileBody struct {
	DisplayName string `json:"displayName" validate:"required"`
	Preferences struct {
		Label string `json:"label" validate:"required"`
	} `json:"preferences"`
}

type quantityBody struct {
	Quantity int `json:"quantity" validate:"gt=0"`
}

func TestInputValidatesDifferentBodies(t *testing.T) {
	mux := http.NewServeMux()
	config := huma.DefaultConfig("Test", "1.0.0")
	config.CreateHooks = nil
	api := humago.New(mux, config)
	calls := 0
	huma.Post(api, "/profile", func(_ context.Context, input *httpinput.Input[profileBody]) (*struct{}, error) {
		calls++
		if input.Body.DisplayName != "Alice" || input.Body.Preferences.Label != "Home" {
			t.Error("handler received unexpected body")
		}
		return nil, nil
	})
	huma.Post(api, "/quantity", func(_ context.Context, _ *httpinput.Input[quantityBody]) (*struct{}, error) {
		t.Fatal("invalid body reached handler")
		return nil, nil
	})
	for _, test := range []struct {
		path, body string
		status     int
		fields     []string
	}{
		{"/profile", `{"displayName":"Alice","preferences":{"label":"Home"}}`, http.StatusNoContent, nil},
		{"/profile", `{"displayName":"","preferences":{"label":""}}`, http.StatusUnprocessableEntity, []string{"body.displayName", "body.preferences.label"}},
		{"/quantity", `{"quantity":0}`, http.StatusUnprocessableEntity, []string{"body.quantity"}},
	} {
		request := httptest.NewRequest(http.MethodPost, test.path, strings.NewReader(test.body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if response.Code != test.status {
			t.Fatalf("expected HTTP %d, got %d: %s", test.status, response.Code, response.Body.String())
		}
		if test.status == http.StatusNoContent {
			continue
		}
		var result huma.ErrorModel
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		var fields []string
		for _, issue := range result.Errors {
			fields = append(fields, issue.Location)
		}
		if !reflect.DeepEqual(fields, test.fields) {
			t.Errorf("expected fields %v, got %v", test.fields, fields)
		}
	}
	if calls != 1 {
		t.Errorf("expected one successful handler call, got %d", calls)
	}
}

func TestInputReportsInvalidValidatorUsage(t *testing.T) {
	input := httpinput.Input[string]{Body: "not a struct"}
	issues := input.Resolve(nil)
	if len(issues) != 1 {
		t.Fatalf("expected one usage error, got %v", issues)
	}
	var status huma.StatusError
	if !errors.As(issues[0], &status) || status.GetStatus() != http.StatusInternalServerError {
		t.Fatalf("expected HTTP 500 for invalid validator usage, got %v", issues)
	}
}
