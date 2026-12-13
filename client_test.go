package porkdns

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
)

func Test_New(t *testing.T) {
	client, err := New()
	assert.ErrorIs(t, err, ErrAuthRequired)
	assert.Nil(t, client)

	client, err = New(WithApiKey("key"), WithApiKey("apk-key"))
	assert.ErrorIs(t, err, ErrAuthRequired)
	assert.Nil(t, client)

	client, err = New(WithApiKey("api-key"), WithSecretApiKey("secret-key"))
	assert.Nil(t, err)
	assert.NotNil(t, client)
	assert.Equal(t, "api-key", client.apiKey)
	assert.Equal(t, "secret-key", client.secretApiKey)
}

func TestClient_post(t *testing.T) {
	t.Run("issues plain request", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
			assert.Equal(t, req.Method, http.MethodPost)

			var body map[string]any
			input, err := io.ReadAll(req.Body)
			assert.Nil(t, err)
			err = json.Unmarshal(input, &body)
			assert.Nil(t, err)
			assert.Nil(t, body["dryRun"])
			assert.Equal(t, "test", body["foo"].(string))

			io.WriteString(res, `ok`)
		}))
		defer server.Close()

		baseUrl, _ := url.Parse(server.URL)
		client := Client{
			http:         resty.New(),
			BaseUrl:      *baseUrl,
			apiKey:       "apikey",
			secretApiKey: "secretkey",
		}
		input := struct {
			Foo string `json:"foo"`
		}{Foo: "test"}

		code, payload, err := client.post("/", input, RequestOptions{})
		assert.Equal(t, code, 200)
		assert.NotNil(t, payload)
		assert.Nil(t, err)
	})

	t.Run("passes along dryRun", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
			assert.Equal(t, req.Method, http.MethodPost)

			var body map[string]any
			input, err := io.ReadAll(req.Body)
			assert.Nil(t, err)
			err = json.Unmarshal(input, &body)
			assert.Nil(t, err)
			assert.Equal(t, true, body["dryRun"].(bool))

			io.WriteString(res, `ok`)
		}))
		defer server.Close()

		baseUrl, _ := url.Parse(server.URL)
		client := Client{
			http:         resty.New(),
			BaseUrl:      *baseUrl,
			apiKey:       "apikey",
			secretApiKey: "secretkey",
		}
		input := struct {
			Foo string `json:"foo"`
		}{Foo: "test"}

		code, payload, err := client.post("/", input, RequestOptions{DryRun: true})
		assert.Equal(t, code, 200)
		assert.NotNil(t, payload)
		assert.Nil(t, err)
	})
}
