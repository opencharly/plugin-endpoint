package endpoint

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestAnEndpointIsServedAndAskedForByProtocol(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#EndpointType.key":  {`"docs"`: true, `"Docs"`: false},
		"#EndpointType.need": {`{"protocol":"mcp"}`: true, `{}`: false, `{"protocol":"smtp"}`: false, `{"port":80}`: false},
		"#EndpointType.use":  {`{"protocol":"http"}`: true, `{}`: false, `{"protocol":"http","default":"x"}`: false},
		"#EndpointType.provide": {
			`{"port":8080}`:                       true,
			`{"port":8080,"protocol":"http"}`:     true,
			`{"port":53,"transport":"udp"}`:       true,
			`{"port":8080,"path":"/api"}`:         true,
			`{"port":8080,"host":"docs.example"}`: true,
			`{"protocol":"http"}`:                 false,
			`{"port":70000}`:                      false,
			`{"port":8080,"path":"api"}`:          false,
			`{"port":8080,"protocol":"smtp"}`:     false,
			`{"port":8080,"transport":"sctp"}`:    false,
		},
	})
}
