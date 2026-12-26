// Command serve runs the plugin as a process of its own, on the descriptors core hands it (D-PROTO-2).
package main

import (
	endpoint "github.com/opencharly/plugin-endpoint"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Serve(endpoint.NewServer()) }
