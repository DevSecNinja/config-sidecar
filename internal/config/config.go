package config

import (
	"flag"
	"time"

	"github.com/home-operations/config-sidecar/internal/health"
)

type Config struct {
	Mode                  string
	Namespace             string
	GatewayName           string
	IngressClass          string
	EnableHTTPRoute       bool
	EnableIngress         bool
	EnableService         bool
	EnableIngressRoute    bool
	AutoHTTPRoute         bool
	AutoIngress           bool
	AutoService           bool
	AutoIngressRoute      bool
	Output                string
	DefaultInterval       time.Duration
	TemplateAnnotation    string
	EnabledAnnotation     string
	DockerHost            string
	DockerDefaultProtocol string
	DockerDefaultGroup    string
	LabelConfig           string
	LabelEnabled          string
	LabelGroup            string
	HealthFile            string

	// Provider settings
	ProviderType      string
	UnboundDefaultIP  string
	UnboundRecordType string
	UnboundTTL        int
}

func Load() *Config {
	cfg := &Config{}

	flag.StringVar(&cfg.Namespace, "namespace", "", "Namespace to watch (empty for all)")
	flag.StringVar(&cfg.GatewayName, "gateway-name", "", "Gateway name to filter HTTPRoutes (optional)")
	flag.StringVar(&cfg.IngressClass, "ingress-class", "", "Ingress class to filter Ingresses (optional)")
	flag.BoolVar(&cfg.EnableHTTPRoute, "enable-httproute", false, "Enable HTTPRoute endpoint generation")
	flag.BoolVar(&cfg.EnableIngress, "enable-ingress", false, "Enable Ingress endpoint generation")
	flag.BoolVar(&cfg.EnableService, "enable-service", false, "Enable Service endpoint generation")
	flag.BoolVar(&cfg.AutoHTTPRoute, "auto-httproute", false, "Automatically create endpoints for HTTPRoutes")
	flag.BoolVar(&cfg.AutoIngress, "auto-ingress", false, "Automatically create endpoints for Ingresses")
	flag.BoolVar(&cfg.AutoService, "auto-service", false, "Automatically create endpoints for Services")
	flag.BoolVar(&cfg.EnableIngressRoute, "enable-ingressroute", false, "Enable Traefik IngressRoute endpoint generation")
	flag.BoolVar(&cfg.AutoIngressRoute, "auto-ingressroute", false, "Automatically create endpoints for Traefik IngressRoutes")
	flag.StringVar(&cfg.Output, "output", "/config/config-sidecar.yaml", "File to write generated YAML")
	flag.DurationVar(&cfg.DefaultInterval, "default-interval", time.Minute, "Default interval value for endpoints")
	flag.StringVar(&cfg.TemplateAnnotation, "annotation-config", "gatus.home-operations.com/endpoint", "Annotation key for YAML config override")
	flag.StringVar(&cfg.EnabledAnnotation, "annotation-enabled", "gatus.home-operations.com/enabled", "Annotation key for enabling/disabling resource processing")

	flag.StringVar(&cfg.Mode, "mode", "kubernetes", "Operating mode: kubernetes or docker")
	flag.StringVar(&cfg.DockerHost, "docker-host", "", "Docker host (uses DOCKER_HOST env / default socket if empty)")
	flag.StringVar(&cfg.DockerDefaultProtocol, "docker-default-protocol", "https", "Default protocol for Docker container URLs")
	flag.StringVar(&cfg.DockerDefaultGroup, "docker-default-group", "", "Default group name for Docker container endpoints (empty to disable auto-grouping)")
	flag.StringVar(&cfg.LabelConfig, "label-config", "gatus.endpoint", "Docker label key for YAML template override")
	flag.StringVar(&cfg.LabelEnabled, "label-enabled", "gatus.enabled", "Docker label key for enabling/disabling container processing")
	flag.StringVar(&cfg.LabelGroup, "label-group", "gatus.group", "Docker label key for per-container group name")
	flag.StringVar(&cfg.HealthFile, "health-file", health.DefaultFile, "Docker mode: file the sidecar writes its health state to, read by the healthcheck subcommand")

	flag.StringVar(&cfg.ProviderType, "provider", "gatus", "Output provider type: gatus or unbound")
	flag.StringVar(&cfg.UnboundDefaultIP, "unbound-default-ip", "", "Default IP address for Unbound local-data DNS records")
	flag.StringVar(&cfg.UnboundRecordType, "unbound-record-type", "A", "DNS record type for Unbound local-data records (e.g. A, AAAA)")
	flag.IntVar(&cfg.UnboundTTL, "unbound-ttl", 0, "TTL (seconds) for Unbound DNS records; 0 omits the TTL field")

	flag.CommandLine.Init("", flag.ExitOnError)
	flag.Parse()

	return cfg
}
