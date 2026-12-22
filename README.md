# 🚀 config-sidecar

A powerful sidecar that automatically generates configuration files from Kubernetes resources (Ingress, Gateway API HTTPRoute, Service) or Docker containers (via Traefik labels). ⚡

## ⚠️ WARNING

This is a fork of the great `gatus-sidecar` project and has been enhanced with functionality described below. I'm personally only using it in Docker mode and I am automerging Renovate updates to the Kubernetes parts. I hope to find contributors that see the value of these extra functionalities too and are happy to test the functionalities against Kubernetes and test the automerged updates to the Kubernetes-side of the project. Happy to look into any opened PRs or issues with feedback of something that broke.

## 🔍 Overview

config-sidecar is a lightweight Go application that supports two operating modes and multiple output providers:

- **Kubernetes mode** (default): Watches Kubernetes resources and automatically generates configuration
- **Docker mode**: Watches Docker containers and generates configuration from Traefik labels or explicit `gatus.url` labels

Output is controlled by the **provider** flag:

- **`gatus`** (default): Generates [Gatus](https://github.com/TwiN/gatus) monitoring endpoint YAML
- **`unbound`**: Generates [Unbound](https://nlnetlabs.nl/projects/unbound/) local DNS records from discovered hostnames

This eliminates the need to manually maintain monitoring or DNS configurations for your web services and infrastructure. 🎯

## ✨ Features

- **🔌 Provider Architecture**: Pluggable output providers — use the same discovery engine with different backends
- **🔄 Multi-Resource Support**: Supports Kubernetes Ingress, Gateway API HTTPRoute, Service resources, and Docker containers
- **🐳 Docker Mode**: Watches Docker containers and generates configuration from Traefik labels
- **🔍 Automatic Discovery**: Watches for resource changes and dynamically updates configuration
- **🎛️ Flexible Filtering**: Filter resources by namespace, gateway name, or ingress class
- **📋 Template Support**: Override default configurations using Kubernetes annotations or Docker labels
- **🏗️ Gateway Inheritance**: HTTPRoutes automatically inherit annotations from their parent gateway
- **🏗️ Ingress Inheritance**: Ingress automatically inherit annotations from their parent ingress class
- **👥 Auto-Grouping**: Automatically group endpoints by namespace (Services) or gateway/ingress class (HTTPRoutes/Ingresses)
- **⚡ Zero Downtime**: Hot-reload configurations without restarting the consumer application
- **🪶 Lightweight**: Minimal resource footprint with efficient API watching
- **🎯 Selective Processing**: Enable/disable monitoring per resource with annotations or labels

## 📦 Installation

### 🐳 Using Docker

```bash
docker pull ghcr.io/devsecninja/config-sidecar:latest
```

[`build.yml`](.github/workflows/build.yml) publishes this fork, including Docker mode, for `linux/amd64`. Releases follow [semantic versioning](https://semver.org): Release Please opens a release pull request from the Conventional Commits on `main`; merging it creates a draft GitHub Release and its `vX.Y.Z` tag. That tag publishes the image as `X.Y.Z` (without the `v`), with its 12-character commit SHA as a second tag, moves `latest` unless a newer release already holds it, and then publishes the release with the image digest in its notes. A release tag never moves; pin it with its digest. Pushes to `main` that are not released publish nothing. A build is published only after the unit tests pass and Trivy finds no fixable HIGH or CRITICAL vulnerability. The image is not soaked, so apply your own soak to new releases. It runs as UID 65532 on a [Docker Hardened Images](https://www.docker.com/products/hardened-images/) static base with no shell.

Verify the build provenance of the digest you pin:

```bash
gh attestation verify oci://ghcr.io/devsecninja/config-sidecar@sha256:<digest> --owner DevSecNinja
```

### 🔨 Building from Source

```bash
git clone https://github.com/home-operations/config-sidecar.git
cd config-sidecar
go build -o config-sidecar cmd/root.go
```

## 🛠️ Usage

### ⚙️ Command Line Options

```bash
config-sidecar [options]
```

| Flag | Default | Description |
|------|---------|-------------|
| `--namespace` | `""` | Namespace to watch (empty for all namespaces) |
| `--gateway-name` | `""` | Gateway name to filter HTTPRoutes |
| `--ingress-class` | `""` | Ingress class to filter Ingresses |
| `--enable-httproute` | `false` | Enable HTTPRoute endpoint creation |
| `--enable-ingress` | `false` | Enable Ingress endpoint creation |
| `--enable-service` | `false` | Enable Service endpoint creation |
| `--auto-httproute` | `false` | Automatically create endpoints for HTTPRoutes |
| `--auto-ingress` | `false` | Automatically create endpoints for Ingresses |
| `--auto-service` | `false` | Automatically create endpoints for Services |
| `--output` | `/config/config-sidecar.yaml` | File to write generated output |
| `--default-interval` | `1m` | Default interval value for endpoints |
| `--annotation-config` | `gatus.home-operations.com/endpoint` | Annotation key for YAML config override |
| `--annotation-enabled` | `gatus.home-operations.com/enabled` | Annotation key for enabling/disabling resource processing |
| `--mode` | `kubernetes` | Operating mode: `kubernetes` or `docker` |
| `--docker-host` | `""` | Docker host (uses `DOCKER_HOST` env / default socket if empty) |
| `--docker-default-protocol` | `https` | Default protocol for Docker container URLs |
| `--docker-default-group` | `""` | Default group name for Docker container endpoints (empty to disable auto-grouping) |
| `--label-config` | `gatus.endpoint` | Docker label key for YAML template override |
| `--label-enabled` | `gatus.enabled` | Docker label key for enabling/disabling container processing |
| `--label-group` | `gatus.group` | Docker label key for per-container group name |
| `--health-file` | `/tmp/config-sidecar.health` | Docker mode: health state file the sidecar writes and `config-sidecar healthcheck` reads |
| `--provider` | `gatus` | Output provider: `gatus` or `unbound` |
| `--unbound-default-ip` | `""` | IP address written into every Unbound `local-data` record |
| `--unbound-record-type` | `A` | DNS record type for Unbound records (e.g. `A`, `AAAA`) |
| `--unbound-ttl` | `0` | TTL (seconds) for Unbound DNS records; `0` omits the TTL field |

### 🌐 HTTPRoute Mode

Monitor Gateway API HTTPRoute resources:

```bash
config-sidecar --auto-httproute --gateway-name=my-gateway
```

### 🔀 Ingress Mode

Monitor Kubernetes Ingress resources:

```bash
config-sidecar --auto-ingress --ingress-class=nginx
```

### 🔧 Service Mode

Monitor Kubernetes Service resources:

```bash
config-sidecar --auto-service --namespace=production
```

### 📊 Multi-Resource Mode

Monitor all resource types simultaneously:

```bash
config-sidecar --auto-httproute --auto-ingress --auto-service
```

### 🐳 Docker Mode

Monitor Docker containers with Traefik labels:

```bash
config-sidecar --mode=docker --output=/config/config-sidecar.yaml
```

Containers with Traefik router labels (`traefik.http.routers.*.rule`) are automatically discovered. Containers without Traefik labels are ignored unless they have an explicit `gatus.url` label. Use `gatus.enabled=false` to opt out a specific container.

#### Health check

In Docker mode the sidecar writes its health to `--health-file` (default `/tmp/config-sidecar.health`). It writes its output at startup even when it finds no endpoints, which replaces output left by an earlier run. It is healthy once that write succeeded, while it watches Docker events and its last output write succeeded, so a failed write, for example to an output file it may not write, makes the container unhealthy instead of failing silently. `config-sidecar healthcheck` reads that file and exits 0 only when the sidecar is healthy. The image runs it as its `HEALTHCHECK`; if you change the path, pass the same `--health-file` to both. Kubernetes mode writes no health file, so the check does not apply there.

#### Running as non-root

The image runs as UID and GID `65532` and has no shell. Three things need care:

- **Docker API access.** Don't mount `/var/run/docker.sock` into the sidecar: the socket belongs to root and the `docker` group, so UID 65532 can't use it. Point `DOCKER_HOST` at a read-only socket proxy over TCP instead, with only the container list and events endpoints enabled, on an internal network that only the sidecar shares, as in the [Docker Compose example](#-docker-compose-with-gatus). The proxy has no authentication, so any container that can reach it can read other containers' details, including their environment variables.
- **Output volume.** The image ships an empty `/config` owned by `65532`. Mount a new, empty named volume there: Docker copies that ownership into the volume, so the sidecar can write without a root init container. Start the sidecar before any other container that mounts the same volume, and mount it elsewhere in those containers, so they don't initialize the volume first. A bind mount keeps the host directory's ownership, so it has to be writable by UID 65532.
- **Read-only root filesystem.** The sidecar writes its health file to `/tmp` by default. With `read_only: true`, mount a tmpfs there (`tmpfs: [/tmp]`, as in the example below) or point `--health-file` at another writable path. Without one, the health file is never written and the check reports the container unhealthy.

### 🔌 Unbound DNS Provider

Generate [Unbound](https://nlnetlabs.nl/projects/unbound/) `local-data` DNS records for all discovered hostnames:

```bash
# Docker mode — create Unbound records for every Traefik-labelled container
config-sidecar \
  --mode=docker \
  --provider=unbound \
  --unbound-default-ip=192.168.1.10 \
  --output=/etc/unbound/sidecar.conf

# Kubernetes mode — create Unbound records for every HTTPRoute hostname
config-sidecar \
  --auto-httproute \
  --provider=unbound \
  --unbound-default-ip=10.0.0.1 \
  --unbound-record-type=A \
  --unbound-ttl=300 \
  --output=/etc/unbound/sidecar.conf
```

The generated file looks like:

```
# Generated by sidecar at 2024-01-01T00:00:00Z
local-data: "api.example.com. A 192.168.1.10"
local-data: "app.example.com. A 192.168.1.10"
```

Include the file in your Unbound configuration:

```
server:
    include: "/etc/unbound/sidecar.conf"
```

## ⚙️ Configuration

### 🚀 Basic Endpoint Generation

The sidecar automatically generates Gatus endpoint configurations based on the resources found in your Kubernetes cluster:

**HTTPRoute Example**: An HTTPRoute with hostname `api.example.com` would generate:

```yaml
endpoints:
  - name: "api-route"
    url: "https://api.example.com"
    interval: 1m
```

**Service Example**: A Service named `database` would generate:

```yaml
endpoints:
  - name: "database"
    url: "tcp://database.default.svc:5432"
    interval: 1m
    conditions:
      - "[CONNECTED] == true"
```

### 🏷️ Resource Selection Modes

The sidecar can operate in different modes based on your needs:

1. **Automatic Mode**: Use `--auto-httproute`, `--auto-ingress`, or `--auto-service` to automatically process all resources of that type
2. **Annotation-Based**: Without the auto flags, only resources with specific annotations are processed
3. **Hybrid Mode**: Combine both approaches for fine-grained control

### 🎯 Selective Processing with Annotations

Control which resources should be monitored using the enabled annotation:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: api-route
  annotations:
    gatus.home-operations.com/enabled: "true"  # Enable monitoring
spec:
  # ... HTTPRoute spec
```

Set to `"false"` or `"0"` to disable monitoring for a specific resource.

### 🏗️ Gateway Inheritance

HTTPRoutes automatically inherit annotations from their parent Gateway. This allows you to set common monitoring configurations at the Gateway level:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: production-gateway
  annotations:
    gatus.home-operations.com/endpoint: |
      interval: 30s
      alerts:
        - type: slack
          webhook-url: "https://hooks.slack.com/..."
spec:
  # ... Gateway spec
---
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: api-route
  annotations:
    gatus.home-operations.com/endpoint: |
      conditions:
        - "[STATUS] == 200"
        - "[RESPONSE_TIME] < 500"
spec:
  parentRefs:
    - name: production-gateway
  hostnames:
    - api.example.com
  # ... rest of HTTPRoute spec
```
The resulting endpoint will have both Gateway and HTTPRoute configurations merged.

### 🏗️ Ingress Inheritance

Ingresses automatically inherit annotations from their parent IngressClass. This allows you to set common monitoring configurations at the IngressClass level:

```yaml
apiVersion: networking.k8s.io/v1
kind: IngressClass
metadata:
  name: internal
  annotations:
    gatus.home-operations.com/endpoint: |
      interval: 30s
      alerts:
        - type: slack
          webhook-url: "https://hooks.slack.com/..."
spec:
  # ... IngressClass spec
---
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: ingressapp
  annotations:
    gatus.home-operations.com/endpoint: |
      conditions:
        - "[STATUS] == 200"
        - "[RESPONSE_TIME] < 500"
spec:
  ingressClassName: internal
  rules:
  # ... rest of Ingress spec
```

The resulting endpoint will have both IngressClass and Ingress configurations merged.

### 🔧 Custom Configuration via Annotations

You can override the default configuration by adding the annotation specified in `--annotation-config` to your Kubernetes resources:

```yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: api-route
  annotations:
    gatus.home-operations.com/endpoint: |
      interval: 30s
      conditions:
        - "[STATUS] == 200"
        - "[RESPONSE_TIME] < 500"
      alerts:
        - type: slack
          webhook-url: "https://hooks.slack.com/..."
spec:
  hostnames:
    - api.example.com
  # ... rest of HTTPRoute spec
```

#### 🔧 Service Monitoring Example

```yaml
apiVersion: v1
kind: Service
metadata:
  name: redis
  annotations:
    gatus.home-operations.com/enabled: "true"
    gatus.home-operations.com/endpoint: |
      interval: 15s
      conditions:
        - "[CONNECTED] == true"
        - "[RESPONSE_TIME] < 100"
spec:
  ports:
    - port: 6379
  # ... rest of Service spec
```

#### 🌐 Ingress Monitoring Example

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: web-app
  annotations:
    kubernetes.io/ingress.class: "nginx"
    gatus.home-operations.com/endpoint: |
      interval: 2m
      conditions:
        - "[STATUS] == 200"
        - "[CERTIFICATE_EXPIRATION] > 72h"
spec:
  rules:
    - host: webapp.example.com
  # ... rest of Ingress spec
```

## 🏷️ Docker Labels

In Docker mode, container labels control endpoint generation:

| Label | Description |
|-------|-------------|
| `traefik.http.routers.<name>.rule` | Traefik router rule — `Host(\`hostname\`)` is parsed to extract the URL |
| `traefik.http.routers.<name>.tls` | Set to `true` to force HTTPS |
| `traefik.http.routers.<name>.entrypoints` | If set to `websecure` or `https`, forces HTTPS |
| `gatus.url` | Explicit URL (overrides Traefik label extraction) |
| `gatus.enabled` | Set to `false` or `0` to exclude the container |
| `gatus.group` | Group name for this container (overrides `--docker-default-group` and any `group` in `gatus.endpoint`) |
| `gatus.endpoint` | YAML template to override default endpoint config (same format as the Kubernetes annotation) |

### 🏷️ Docker Label Examples

Basic container with Traefik labels (auto-detected):

```yaml
services:
  myapp:
    image: myapp:latest
    labels:
      traefik.http.routers.myapp.rule: "Host(`myapp.example.com`)"
      traefik.http.routers.myapp.tls: "true"
```

Container with custom endpoint config:

```yaml
services:
  myapp:
    image: myapp:latest
    labels:
      traefik.http.routers.myapp.rule: "Host(`myapp.example.com`)"
      traefik.http.routers.myapp.tls: "true"
      gatus.endpoint: |
        group: infrastructure
        interval: 30s
        conditions:
          - "[STATUS] == 200"
          - "[RESPONSE_TIME] < 1000"
```

Container with per-container group label:

```yaml
services:
  myapp:
    image: myapp:latest
    labels:
      traefik.http.routers.myapp.rule: "Host(`myapp.example.com`)"
      traefik.http.routers.myapp.tls: "true"
      gatus.group: "web-apps"
```

Container with explicit URL (no Traefik needed):

```yaml
services:
  myapp:
    image: myapp:latest
    labels:
      gatus.url: "https://myapp.example.com/health"
```

## 🚀 Deployment Examples

### 🐳 Docker Compose with Gatus

The restart policies and the `service_healthy` conditions in this example are required, not optional: without them the sidecar can exit before the proxy accepts connections, or Gatus before the sidecar has written its first output, and stay down.

```yaml
services:
  gatus:
    image: ghcr.io/twin/gatus:latest
    depends_on:
      # Healthy once the sidecar has written its first output
      config-sidecar:
        condition: service_healthy
    # Gatus exits on a configuration without endpoints; restart if the
    # sidecar's output disappears or the stack starts in another order
    restart: unless-stopped
    environment:
      # Gatus merges every YAML file under this directory, subdirectories included
      - GATUS_CONFIG_PATH=/config
    ports:
      - "8080:8080"
    volumes:
      # Replaces the sample config.yaml bundled in the Gatus image
      - ./config.yaml:/config/config.yaml:ro
      - sidecar-output:/config/sidecar:ro

  config-sidecar:
    image: ghcr.io/devsecninja/config-sidecar:latest
    depends_on:
      docker-proxy:
        condition: service_healthy
    # Retries if the proxy's API is not reachable yet
    restart: unless-stopped
    command:
      - --mode=docker
      - --docker-default-group=Docker
      - --output=/config/config-sidecar.yaml
    environment:
      - DOCKER_HOST=tcp://docker-proxy:2375
    networks:
      - docker-api
    read_only: true
    tmpfs:
      - /tmp
    volumes:
      - sidecar-output:/config

  # Read-only Docker API for the sidecar; the only container with the socket.
  # Only the sidecar shares its network: the API has no authentication, and
  # container inspection can expose other containers' environment variables.
  # Pin it by digest. This is the pin DevSecNinja/truenas-apps ran on 2026-12-21;
  # take the current one from its services/gatus/compose.yaml.
  docker-proxy:
    image: docker.io/linuxserver/socket-proxy:version-3.4.9-r0@sha256:0d164a964d46a6981b97fd82809175f7348720f43db7b54856aebbfbfb3c35f2
    environment:
      - CONTAINERS=1
      - EVENTS=1
      - POST=0
    networks:
      - docker-api
    read_only: true
    tmpfs:
      - /run
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock:ro
    healthcheck:
      test: ["CMD", "wget", "--spider", "-q", "http://127.0.0.1:2375/_ping"]
      interval: 5s
      timeout: 5s
      retries: 3

  # Example monitored service
  whoami:
    image: traefik/whoami
    labels:
      traefik.http.routers.whoami.rule: "Host(`whoami.example.com`)"
      traefik.http.routers.whoami.tls: "true"

networks:
  docker-api:
    internal: true

volumes:
  sidecar-output:
```

### ☸️ Kubernetes Deployment with Gatus

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gatus
spec:
  replicas: 1
  selector:
    matchLabels:
      app: gatus
  template:
    metadata:
      labels:
        app: gatus
    spec:
      serviceAccountName: config-sidecar  # Required for Kubernetes API access
      containers:
      - name: gatus
        image: ghcr.io/twin/gatus:latest
        ports:
        - containerPort: 8080
        volumeMounts:
        - name: gatus-config
          mountPath: /config
      - name: config-sidecar
        image: ghcr.io/home-operations/config-sidecar:latest
        args:
        - --auto-httproute
        - --auto-ingress
        - --auto-service
        - --auto-group
        - --gateway-name=production-gateway
        - --output=/config/config-sidecar.yaml
        volumeMounts:
        - name: gatus-config
          mountPath: /config
      volumes:
      - name: gatus-config
        emptyDir: {}
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: config-sidecar
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: config-sidecar
rules:
- apiGroups: [""]
  resources: ["services"]
  verbs: ["get", "list", "watch"]
- apiGroups: ["networking.k8s.io"]
  resources: ["ingresses", "ingressclasses"]
  verbs: ["get", "list", "watch"]
- apiGroups: ["gateway.networking.k8s.io"]
  resources: ["httproutes", "gateways"]
  verbs: ["get", "list", "watch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: config-sidecar
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: config-sidecar
subjects:
- kind: ServiceAccount
  name: config-sidecar
  namespace: default  # Update to your deployment namespace
```

### 🎯 Namespace-Scoped Deployment

For monitoring resources in a specific namespace:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gatus
  namespace: monitoring
spec:
  replicas: 1
  selector:
    matchLabels:
      app: gatus
  template:
    metadata:
      labels:
        app: gatus
    spec:
      containers:
      - name: gatus
        image: ghcr.io/twin/gatus:latest
        ports:
        - containerPort: 8080
        volumeMounts:
        - name: gatus-config
          mountPath: /config
      - name: config-sidecar
        image: ghcr.io/home-operations/config-sidecar:latest
        args:
        - --namespace=production
        - --auto-httproute
        - --auto-service
        - --output=/config/config-sidecar.yaml
        volumeMounts:
        - name: gatus-config
          mountPath: /config
      volumes:
      - name: gatus-config
        emptyDir: {}
```

## 💻 Development

### 📋 Prerequisites

- Go 1.25 or later
- Kubernetes cluster access (for Kubernetes mode)
- kubectl configured (for Kubernetes mode)
- Docker daemon access (for Docker mode)
- Access to Gateway API CRDs (if using HTTPRoute monitoring)

### 🏗️ Building

```bash
go mod download
go build -o config-sidecar cmd/root.go
```

### 🧪 Testing

The project includes comprehensive controller logic for handling multiple resource types:

- **HTTPRoute Controller**: Monitors Gateway API HTTPRoute resources with parent Gateway annotation inheritance
- **Ingress Controller**: Monitors traditional Kubernetes Ingress resources with parent IngressClass annotation inheritance
- **Service Controller**: Monitors Kubernetes Service resources for infrastructure monitoring
- **Docker Controller**: Monitors Docker containers via Traefik labels and explicit `gatus.url` labels
- **State Manager**: Centralizes endpoint state management and YAML generation

Run unit tests:

```bash
go test ./...
```

Run integration tests (requires a running Docker daemon). They use the image pinned as `INTEGRATION_TEST_IMAGE` in `.github/workflows/ci.yaml` and skip when the variable isn't set:

```bash
export INTEGRATION_TEST_IMAGE="$(sed -n 's/^ *INTEGRATION_TEST_IMAGE: *//p' .github/workflows/ci.yaml)"
docker pull "${INTEGRATION_TEST_IMAGE}"
go test -tags=integration -v ./internal/docker/
```

### 🛠️ Local Development

To run the sidecar locally against a Kubernetes cluster:

```bash
# Build the binary
go build -o config-sidecar cmd/root.go

# Run with auto-discovery enabled (requires KUBECONFIG)
./config-sidecar --auto-httproute --auto-service --output=./gatus-config.yaml

# Or run with selective monitoring
./config-sidecar --namespace=default --gateway-name=my-gateway
```

## 🏗️ Architecture

```text
┌─────────────────┐    ┌──────────────────────────────────┐    ┌─────────────────┐
│   Kubernetes    │    │           sidecar                │    │     Gatus       │
│   API Server    │◄───┤                                  ├───►│   Monitoring    │
│                 │    │  Mode:                           │    │                 │
│ ▪ HTTPRoutes    │    │  ▪ kubernetes                    │    │ ▪ Reads config  │
│ ▪ Gateways      │    │  ▪ docker                        │    │ ▪ Monitors URLs │
│ ▪ Ingresses     │    │                                  │    │ ▪ Sends alerts  │
│ ▪ Services      │    │  Provider:                       │    │ ▪ Health checks │
├─────────────────┤    │  ▪ gatus  → Gatus YAML           │    └─────────────────┘
│   Docker        │◄───┤  ▪ unbound→ Unbound local-data   │    ┌─────────────────┐
│   Daemon        │    │                                  ├───►│     Unbound     │
│                 │    │  Discovers services, extracts    │    │   DNS Server    │
│ ▪ Containers    │    │  hostnames, writes output file   │    │                 │
│ ▪ Traefik labels│    │                                  │    │ ▪ local-data    │
└─────────────────┘    └──────────────────────────────────┘    └─────────────────┘
```

The sidecar operates by:

1. **👀 Watching** Kubernetes resources via the API server, or Docker containers via the Docker daemon
2. **🔗 Inheriting** Annotations from parent resources (Gateway → HTTPRoute, IngressClass → Ingress) in Kubernetes mode
3. **⚡ Processing** Resource/container events (create, update, delete, start, stop) in real-time
4. **🎛️ Filtering** Resources based on configuration flags, annotations, or Docker labels
5. **📝 Rendering** Configuration via the active **provider** (`gatus` or `unbound`)
6. **💾 Writing** Files to a shared volume consumed by the target application
7. **🔄 Updating** Configurations dynamically without restarting the target application

### 🔌 Provider Architecture

The output format is decoupled from the discovery mechanism through the `Provider` interface:

```
internal/provider/
  provider.go          # Provider interface: Name() + Render([]*Endpoint) ([]byte, error)
  gatus/
    gatus.go           # Generates Gatus-compatible YAML (endpoints: [...])
  unbound/
    unbound.go         # Generates Unbound local-data DNS records
```

Any number of providers can be added without touching the discovery or state management code. The active provider is selected via `--provider` at startup.

### 🎯 Resource Processing Logic

```text
┌─────────────┐    ┌────────────────┐    ┌──────────────┐    ┌────────────────┐
│  Resource   │───►│ Annotation     │───►│   Endpoint   │───►│   Provider     │
│  Discovery  │    │ Processing     │    │  Generation  │    │  Rendering     │
│             │    │                │    │              │    │                │
│ ▪ Auto Mode │    │ ▪ Parent merge │    │ ▪ URL extract│    │ ▪ gatus YAML   │
│ ▪ Selective │    │ ▪ Template     │    │ ▪ Conditions │    │ ▪ Unbound conf │
│ ▪ Filtered  │    │ ▪ Enabled      │    │ ▪ Grouping   │    │ ▪ ...          │
└─────────────┘    └────────────────┘    └──────────────┘    └────────────────┘
```

## 🤝 Contributing

1. Fork the repository 🍴
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request 🎉

## 📄 License

This project is licensed under the GNU Affero General Public License v3.0; see the [LICENSE](LICENSE) file. The source of every published image is the commit in its `org.opencontainers.image.revision` label.

The published image also contains the Go standard library (BSD-3-Clause), Go modules such as the Kubernetes and Moby clients (mostly Apache-2.0, some MIT), and the Docker Hardened Images base `dhi.io/static`. Its image definitions are [Apache-2.0](https://github.com/docker-hardened-images/catalog/blob/main/LICENSE.txt), its CA certificates are MPL-2.0 AND MIT, and its base layout data and time zone data keep their own licenses. The image label `org.opencontainers.image.licenses` is `AGPL-3.0-only AND Apache-2.0 AND BSD-3-Clause AND MIT AND MPL-2.0`. It names the main components only; the image SBOM lists the licenses of the packages and Go modules it detects. The license notices in the base layers are kept unchanged. Using these names implies no endorsement by Docker or by the upstream project.

## 🔗 Related Projects

- [Gatus](https://github.com/TwiN/gatus) - The monitoring solution the `gatus` provider targets 📊
- [Unbound](https://nlnetlabs.nl/projects/unbound/) - The DNS resolver the `unbound` provider targets 🌐
- [Kubernetes Gateway API](https://gateway-api.sigs.k8s.io/) - Next generation of Kubernetes ingress ⚡
