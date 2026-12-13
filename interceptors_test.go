package porkdns

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_AuthInterceptor(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
			assert.Equal(t, "api-key", req.Header.Get("x-api-key"))
			assert.Equal(t, "secret-key", req.Header.Get("x-secret-api-key"))
			io.WriteString(res, "ok")
		}),
	)
	defer server.Close()

	server.Client().Transport = InterceptorChain(
		nil,
		AuthInterceptor("api-key", "secret-key"),
	)
	res, err := server.Client().Get(server.URL)
	assert.Nil(t, err)
	assert.NotNil(t, res)
}
