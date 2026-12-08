package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/IoTOpen/go-lynx"
)

func TestDiscoverTopic(t *testing.T) {
	for _, tc := range []struct{ name, devices, functions, want string }{
		{"manager running", `[{"id":9}]`, `[{"meta":{"topic_read":"obj/example/temperature"}}]`, "77/obj/example/temperature"},
		{"no device", `[]`, `[]`, ""},
		{"ambiguous devices", `[{"id":3},{"id":4}]`, `[]`, ""},
		{"no function", `[{"id":9}]`, `[]`, ""},
		{"missing topic", `[{"id":9}]`, `[{"meta":{}}]`, ""},
		{"wildcard topic", `[{"id":9}]`, `[{"meta":{"topic_read":"#"}}]`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/v2/installationinfo":
					io.WriteString(w, `[{"id":1,"client_id":77}]`)
				case "/api/v2/devicex/1":
					io.WriteString(w, tc.devices)
				case "/api/v2/functionx/1":
					io.WriteString(w, tc.functions)
				default:
					t.Errorf("unexpected path: %s", r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			c := lynx.NewClient(&lynx.Options{APIBase: server.URL, Authenticator: lynx.AuthApiKey{}})
			got, err := discoverTopic(c, 1)
			if got != tc.want || (err != nil) != (tc.want == "") {
				t.Fatal(fmt.Sprintf("topic = %q, error = %v; want %q", got, err, tc.want))
			}
		})
	}
}
