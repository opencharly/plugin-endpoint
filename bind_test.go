package endpoint

import (
	"reflect"
	"strings"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/spec"
)

func TestAnEndpointIsBoundToTheAddressItsNodeWrites(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	need := spec.BindNeed{Type: "endpoint", Name: "docs", Config: spec.Opaque{"protocol": "mcp"}}
	address := spec.Opaque{"port": float64(8811), "transport": "tcp", "protocol": "mcp", "path": "/mcp", "host": "docs.example"}
	got, failed := plugintest.Bind(t.Context(), t, plugin, spec.BindInput{
		Need: need, Provide: &spec.BindProvide{Node: "server", Config: address}, Deployment: "web",
	})
	want := spec.Binding{"endpoint": map[string]any(address), "name": "docs"}
	if failed != "" || !reflect.DeepEqual(got, want) {
		t.Errorf("bound %v, error %q, want %v", got, failed, want)
	}
	for _, c := range []struct {
		address spec.Opaque
		message string
	}{
		{spec.Opaque{"port": float64(8811), "protocol": "http"}, "the endpoint docs of server speaks http, and mcp is asked for"},
		{spec.Opaque{"port": float64(8811)}, "the endpoint docs of server speaks no protocol, and mcp is asked for"},
	} {
		got, failed = plugintest.Bind(t.Context(), t, plugin, spec.BindInput{
			Need: need, Provide: &spec.BindProvide{Node: "server", Config: c.address}, Deployment: "web",
		})
		if !strings.Contains(failed, c.message) {
			t.Errorf("the address %v: bound %v, error %q, want %q", c.address, got, failed, c.message)
		}
	}
	got, failed = plugintest.Bind(t.Context(), t, plugin, spec.BindInput{Need: need, Deployment: "web"})
	if !strings.Contains(failed, "no node provides the endpoint docs") {
		t.Errorf("an endpoint without a provider: bound %v, error %q", got, failed)
	}
}
