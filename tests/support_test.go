package tests

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"mime"
	"net/http"
	"os"
	"reflect"
	"testing"
	"time"

	"pizza-api-tests/internal/fixtures"
	"pizza-api-tests/internal/pizza"

	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/runner"
	"github.com/santhosh-tekuri/jsonschema/v5"
)

type object = fixtures.Object

//go:embed contracts.json
var contracts []byte

var schemas map[string]*jsonschema.Schema

func TestMain(m *testing.M) {
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat = true
	const resource = "https://pizza.test/contracts.json"
	if err := compiler.AddResource(resource, bytes.NewReader(contracts)); err != nil {
		panic(err)
	}
	schemas = make(map[string]*jsonschema.Schema)
	for _, name := range []string{"orders", "order", "error", "board", "step"} {
		schemas[name] = compiler.MustCompile(resource + "#/$defs/" + name)
	}
	os.Exit(m.Run())
}

func scenario(t *testing.T, name string, run func(provider.T, pizza.Client)) {
	runner.Run(t, name, func(t provider.T) {
		t.Title(name)
		baseURL := os.Getenv("API_BASE_URL")
		if baseURL == "" {
			baseURL = "http://127.0.0.1:8080"
		}
		client := pizza.Client{BaseURL: baseURL, HTTP: &http.Client{
			Timeout: 10 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}}
		run(t, client)
	})
}

func expectJSON[T any](t provider.T, res pizza.Response, err error, status int, schema string) T {
	t.Helper()
	t.Require().NoError(err)
	t.Require().Equal(status, res.Status, string(res.Body))
	contentType, _, err := mime.ParseMediaType(res.Header.Get("Content-Type"))
	t.Require().NoError(err)
	t.Require().Equal("application/json", contentType)

	var value any
	t.Require().NoError(json.Unmarshal(res.Body, &value))
	t.Require().NoError(schemas[schema].Validate(value))
	return value.(T)
}

func expectFields(t provider.T, expected, actual object) {
	t.Helper()
	for key, want := range expected {
		got, present := actual[key]
		t.Assert().True(present && reflect.DeepEqual(want, got), "поле %s: ожидается %#v, получено %#v", key, want, got)
	}
}

func expectError(t provider.T, res pizza.Response, err error, status int, path, message string) {
	t.Helper()
	body := expectJSON[object](t, res, err, status, "error")
	expectFields(t, object{"status": float64(status), "error": http.StatusText(status), "path": path}, body)
	t.Assert().Regexp(message, body["message"])
}

func expectNoContent(t provider.T, res pizza.Response, err error) {
	t.Helper()
	t.Require().NoError(err)
	t.Assert().Equal(http.StatusNoContent, res.Status, string(res.Body))
	t.Assert().Empty(res.Body)
}

func createOrder(t provider.T, api pizza.Client) object {
	t.Helper()
	address, items := fixtures.Order("1012")
	res, err := api.CreateOrder(fixtures.Payload(address, items))
	return expectJSON[object](t, res, err, http.StatusCreated, "order")
}
