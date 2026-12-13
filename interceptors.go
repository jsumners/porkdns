package porkdns

import "net/http"

// Interceptor is a function that can perform actions on a request before and/or
// after sending.
type Interceptor func(http.RoundTripper) InterceptorRT

// InterceptorRT implements the [http.RoundTripper] interface and simplifies
// creating new middlewares by eliminating the need for middlewares to implement
// the interface.
type InterceptorRT func(*http.Request) (*http.Response, error)

func (irt InterceptorRT) RoundTrip(req *http.Request) (*http.Response, error) {
	return irt(req)
}

// InterceptorChain is a series of [Interceptor] functions that will be applied
// on each request. A chain should be supplied as the [http.Client.Transport]
// on a http client.
func InterceptorChain(rt http.RoundTripper, interceptors ...Interceptor) http.RoundTripper {
	if rt == nil {
		rt = http.DefaultTransport
	}

	for _, interceptor := range interceptors {
		rt = interceptor(rt)
	}

	return rt
}

func AuthInterceptor(apiKey, secretApiKey string) Interceptor {
	return func(rt http.RoundTripper) InterceptorRT {
		return func(req *http.Request) (*http.Response, error) {
			req.Header.Set("x-api-key", apiKey)
			req.Header.Set("x-secret-api-key", secretApiKey)
			return rt.RoundTrip(req)
		}
	}
}
