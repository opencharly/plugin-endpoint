// Package endpoint serves the capability type `endpoint`: a port that the software of a node serves.
//
// cmd/serve starts the server as a process of its own. A charly binary that carries the plugin calls NewServer in
// its own process (D-CORE-4, D-PROTO-3).
package endpoint

import (
	"context"

	"github.com/opencharly/sdk"
	"github.com/opencharly/spec/callerror"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer {
	return sdk.NewTypeServer("github.com/opencharly/plugin-endpoint", "endpoint", bind)
}

// bind answers the address of the endpoint (D-CAP-4, D-CAP-8), as the providing node writes it. A node that speaks
// another protocol than the one asked for provides no such endpoint.
func bind(_ context.Context, in spec.BindInput) (spec.Opaque, error) {
	if in.Provide == nil {
		return nil, callerror.Errorf("invalid", "no node provides the endpoint %s", in.Need.Name)
	}
	if asked, spoken := in.Need.Config["protocol"], in.Provide.Config["protocol"]; asked != spoken {
		if spoken == nil {
			spoken = "no protocol"
		}
		return nil, callerror.Errorf("invalid", "the endpoint %s of %s speaks %v, and %v is asked for", in.Need.Name, in.Provide.Node, spoken, asked)
	}
	return in.Provide.Config, nil
}
