package telemetry

// Protocol specifies the OTLP transport protocol.
type Protocol string

const (
	// ProtocolGRPC uses gRPC transport (default, typically port 4317).
	ProtocolGRPC Protocol = "grpc"
	// ProtocolHTTP uses HTTP/protobuf transport (typically port 4318).
	ProtocolHTTP Protocol = "http"
)

// Config holds the configuration for OpenTelemetry providers.
type Config struct {
	ServiceName string

	// Exporter configuration - both can be enabled simultaneously.
	// Set to nil to disable the exporter.
	OTLP   *OTLPConfig
	Stdout *StdoutConfig
}

// OTLPConfig configures the OTLP exporter.
type OTLPConfig struct {
	Endpoint string   // e.g., "localhost:4317" for gRPC, "localhost:4318" for HTTP
	Protocol Protocol // "grpc" (default) or "http"
	Insecure bool     // Use insecure connection (no TLS)
}

// StdoutConfig configures the stdout exporter.
type StdoutConfig struct{}
