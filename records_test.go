package porkdns

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Record(t *testing.T) {
	// These fixtures represent a record as returned from the Porkbun API.
	const fixture1 = `{"id":"id1","name":"name1","type":"A","content":"1.2.3.4","ttl":"600","prio":null,"notes":null}`
	const fixture2 = `{"id":"id1","name":"name1","type":"A","content":"1.2.3.4","ttl":"600","prio":"1","notes":"notes1"}`

	t.Run("marshal", func(t *testing.T) {
		record := DnsRecord{
			Id:       "id1",
			Name:     "name1",
			Type:     "A",
			Content:  "1.2.3.4",
			Ttl:      600,
			Priority: nil,
			Notes:    nil,
		}
		found, err := json.Marshal(record)
		assert.Nil(t, err)
		assert.Equal(t, fixture1, string(found))

		record = DnsRecord{
			Id:       "id1",
			Name:     "name1",
			Type:     "A",
			Content:  "1.2.3.4",
			Ttl:      600,
			Priority: new(Priority(1)),
			Notes:    new("notes1"),
		}
		expected := `{"id":"id1","name":"name1","type":"A","content":"1.2.3.4","ttl":"600","prio":1,"notes":"notes1"}`
		found, err = json.Marshal(record)
		assert.Nil(t, err)
		assert.Equal(t, expected, string(found))
	})

	t.Run("unmarshal", func(t *testing.T) {
		var found DnsRecord

		expected := DnsRecord{
			Id:       "id1",
			Name:     "name1",
			Type:     "A",
			Content:  "1.2.3.4",
			Ttl:      600,
			Priority: nil,
			Notes:    nil,
		}
		err := json.Unmarshal([]byte(fixture1), &found)
		assert.Nil(t, err)
		assert.Equal(t, expected, found)

		expected = DnsRecord{
			Id:       "id1",
			Name:     "name1",
			Type:     "A",
			Content:  "1.2.3.4",
			Ttl:      600,
			Priority: new(Priority(1)),
			Notes:    new("notes1"),
		}
		err = json.Unmarshal([]byte(fixture2), &found)
		assert.Nil(t, err)
		assert.Equal(t, expected, found)
	})
}

func TestClient_GetDomainRecords(t *testing.T) {
	t.Run("success case", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
			assert.Equal(
				t,
				strings.HasSuffix(req.URL.String(), "/dns/retrieve/example.com"),
				true,
			)
			io.WriteString(
				res,
				`{"status":"SUCCESS","records":[{"id":"id1","name":"example.com","type":"A","content":"1.2.3.4","ttl":"600","prio":null,"notes":null}]}`,
			)
		}))
		defer server.Close()

		baseUrl, _ := url.Parse(server.URL)
		client, _ := New(
			WithApiKey("key-123456"),
			WithSecretApiKey("secret-key-123456"),
			WithBaseUrl(*baseUrl),
		)

		found, err := client.GetDomainRecords("example.com")
		assert.Nil(t, err)
		expected := []DnsRecord{
			{Id: "id1", Name: "example.com", Type: "A", Ttl: 600, Content: "1.2.3.4"},
		}
		assert.Equal(t, expected, found)
	})

	t.Run("error case", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
			io.WriteString(res, `[`)
		}))
		defer server.Close()

		baseUrl, _ := url.Parse(server.URL)
		client, _ := New(
			WithApiKey("key-123456"),
			WithSecretApiKey("secret-key-123456"),
			WithBaseUrl(*baseUrl),
		)

		found, err := client.GetDomainRecords("example.com")
		assert.Nil(t, found)
		assert.ErrorIs(t, err, ErrParseResFailed)
	})
}

func TestClient_GetRecordById(t *testing.T) {
	t.Run("success case", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
			assert.Equal(
				t,
				strings.HasSuffix(req.URL.String(), "/dns/retrieve/example.com/id1"),
				true,
			)
			io.WriteString(
				res,
				`{"status":"SUCCESS","records":[{"id":"id1","name":"example.com","type":"A","content":"1.2.3.4","ttl":"600","prio":null,"notes":null}]}`,
			)
		}))
		defer server.Close()

		baseUrl, _ := url.Parse(server.URL)
		client, _ := New(
			WithApiKey("key-123456"),
			WithSecretApiKey("secret-key-123456"),
			WithBaseUrl(*baseUrl),
		)

		found, err := client.GetRecordById("example.com", "id1")
		assert.Nil(t, err)
		expected := []DnsRecord{
			{Id: "id1", Name: "example.com", Type: "A", Ttl: 600, Content: "1.2.3.4"},
		}
		assert.Equal(t, expected, found)
	})
}
