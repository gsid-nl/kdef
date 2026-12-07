# Block Types

## `root.kdef` — Multi-Project Root

The `root.kdef` file is the entry point for multi-app repositories. It defines namespaces, service accounts, ingress defaults, and lists all sub-projects with their configuration.

```hcl
# root.kdef

namespaces = ["production", "staging"]

service_account "default" {
  image_pull_secrets = ["registrykey"]
}

# Optional: scope a service_account to a specific namespace.
# When a scoped block exists, it wins over the default for that namespace.
# Useful when the same SA name (e.g. "default") needs different
# image_pull_secrets per namespace.
service_account "default" {
  namespace          = "monitoring"
  image_pull_secrets = ["monitoring-registry"]
}

ingress_defaults {
  tls    = true
  issuer = "letsencrypt-production"
  class  = "nginx"                     # default ingressClassName for every ingress block
  annotations = {
    "nginx.ingress.kubernetes.io" = {
      "force-ssl-redirect" = "true"
    }
  }
}

# Global defaults (overridable per deployment and via CLI)
env = "production"
set = { "replicas" = "3" }

deployments = {
  "api" = {
    path            = "api"
    namespace       = "production"
    service_account = "default"
  }
  "api-staging" = {
    path            = "api"           # same app, different config
    namespace       = "staging"
    service_account = "default"
    env             = "staging"       # overrides global env
    set             = { "replicas" = "1" }
  }
  "worker" = {
    path      = "worker"
    namespace = "production"
  }
}
```

```
repo/
  root.kdef
  api/
    vars.kdef
    app.kdef
  worker/
    app.kdef
```

### Generated resources

- **Namespace** manifests for each entry in `namespaces`
- **ServiceAccount** manifests (with `imagePullSecrets`) in each namespace where they're referenced

### Namespace and service account injection

- `namespace` from a deployment entry is injected into all blocks (deployments, cronjobs, configmaps, secrets, etc.) that don't already specify one
- `service_account` is injected into deployments and cronjobs that don't already specify one
- Individual `.kdef` files can override the namespace, but it must be in the `namespaces` list
- Every resource must have a namespace — either from root.kdef or the `.kdef` file

### Override precedence (highest wins)

| Setting | CLI flags | Per-deployment in root.kdef | Global in root.kdef |
|---------|-----------|----------------------------|---------------------|
| `env`   | `--env`   | `env = "staging"`          | `env = "production"`|
| `set`   | `--set`   | `set = { ... }`            | `set = { ... }`     |

### Validation

- Namespace must be in the `namespaces` list (if defined)
- Service account must be defined as a `service_account` block (if referenced)
- Every resource must have a namespace: a missing namespace is an error
- No two resources may share a kind, name and namespace. Two entries with the same `path` therefore need different namespaces. The Service a workload generates counts too, so a deployment and a statefulset of the same name in one namespace collide. Every duplicate is listed with where both copies came from (a file, or a `root.kdef` entry), and nothing renders until they are resolved. The same check runs without `root.kdef`.

All CLI commands work transparently:

```bash
kdef render --dir repo              # renders all apps
kdef validate --dir repo            # validates all apps
kdef diff --dir repo --env staging  # diffs all apps against cluster
kdef apply --dir repo --env prod    # applies all apps
```

### `ingress_defaults` — shared ingress settings

`ingress_defaults` is a root-level block (valid in `root.kdef`, `vars.kdef`, or an imported file). Every `ingress {}` block inherits its values; anything set on the ingress block itself wins.

| Attribute | Description |
| --- | --- |
| `mode` | `"ingress"` (default) or `"gateway"` — see below |
| `class` | Default `ingressClassName` (classic mode, defaults to `nginx`) |
| `gateway` | Gateway resource name (gateway mode) |
| `gateway_namespace` | Namespace of the Gateway resource (gateway mode, optional) |
| `tls` | Enable TLS on all ingress blocks |
| `tls_secret` | Default TLS secret name |
| `issuer` | Default cert-manager issuer |
| `annotations` | Default annotations, merged with per-ingress annotations (supports nesting) |

#### Ingress modes

With the default `mode = "ingress"`, each `ingress {}` block renders a classic `networking.k8s.io/v1` Ingress.

With `mode = "gateway"`, the same `ingress {}` blocks render Gateway API `HTTPRoute` resources (`gateway.networking.k8s.io/v1`) attached to the Gateway named by `gateway`. Hosts become `hostnames`, the backend service and port become the rule's `backendRef`, and annotations are copied onto the HTTPRoute. Certificates are still generated from `tls`/`issuer` as usual.

```hcl
# root.kdef

ingress_defaults {
  mode              = "gateway"
  gateway           = "public-gateway"
  gateway_namespace = "gateway-system"
  tls               = true
  issuer            = "letsencrypt-production"
}
```

The mode is repo-wide: switching it re-renders every ingress in the tree, so no `.kdef` app files need to change.

---

## `images`: Image Registry

An `images {}` block is a lookup table of container images. Each key is a short name of your choosing, each value the full image reference. Containers point at the short name with `image("name")`, so the registry, path and tag of every image live in one place and a version bump is a one-line change.

By convention the block lives in its own `images.kdef` next to the deployments. The file name carries no meaning: kdef reads `images {}` blocks from every `.kdef` file in the directory.

```hcl
# images.kdef
images {
  api           = "registry.example.com/my-app/api:1.4.2"
  worker        = "registry.example.com/my-app/worker:1.4.2"
  nginx         = "nginx:1.27-alpine"
  node-exporter = "quay.io/prometheus/node-exporter:v1.8.2"
}
```

```hcl
# api.kdef
deployment "api" {
  container "api" {
    image = image("api")       # registry.example.com/my-app/api:1.4.2
  }

  container "nginx" {
    image = image("nginx")     # nginx:1.27-alpine
  }
}
```

Rules:

- **Literal strings only.** The registry is read before variables exist, so a value like `"api:${var.tag}"` fails with `Variables not allowed`. When a tag has to vary per environment, write the reference on the container instead: `image = "registry.example.com/my-app/api:${var.api_tag}"`.
- **Unknown names fail the render** with `image "apii" not found; define it in an images {} block`.
- **Blocks merge per directory.** Several files may each hold an `images {}` block. When two files in the same directory define the same name, the file that sorts last alphabetically wins without a warning.
- **Scoped by directory.** A project sees the `images {}` blocks in its own directory and, under a `root.kdef`, in every directory above it up to the root, with the closest one winning. See [Functions: scoping](functions.md#scoping-in-multi-project-repositories).
- **Not carried by `import` or `--env`.** `import = [...]` in `vars.kdef` brings in variables and `ingress_defaults` only, and `environments/<env>.kdef` cannot change an image. To share images across projects, put the block in a common ancestor directory under `root.kdef`.

`image()` takes any string expression, so `image(var.cache_image)` picks an entry by variable.

---

## `deployment` — Kubernetes Deployment

The primary block type. Defines a Deployment with explicit containers, an optional Service, and zero or more Ingresses (one resource per `ingress {}` block).

```hcl
deployment "web" {
  namespace          = "production"
  image_pull_secrets = ["registry-secret"]
  service_account    = "web-sa"

  # Custom labels and selector (for existing deployments)
  selector = { "app" = "web" }
  labels   = { "app" = "web" }

  scale {
    replicas = 3
  }

  # --- Containers ---

  container "web" {
    image             = "my-registry/web:${var.image_tag}"
    image_pull_policy = "Always"
    working_dir       = "/app"

    port "8080" "http" {
      health        = "/health"     # HTTP liveness probe
      ready         = "/ready"      # HTTP readiness probe
      initial_delay = 5
      period        = 10
    }

    # Or use TCP probes
    port "9000" "grpc" {
      tcp_health = true
      tcp_ready  = true
    }

    # Explicit probes (liveness/readiness/startup) with exec, TCP, or HTTP.
    # When present, these override any port-shorthand probes above.
    probes {
      liveness {
        exec          = ["pgrep", "worker"]
        initial_delay = 30
        period        = 10
      }
      readiness {
        http_get {
          path = "/ready"
          port = 8080
        }
      }
      startup {
        tcp_socket_port   = 8080
        failure_threshold = 30
      }
    }

    # Container lifecycle hooks
    lifecycle {
      pre_stop {
        exec = ["/bin/sh", "-c", "sleep 10"]
      }
      # post_start { http_get { path = "/warmup" port = 8080 } }
    }

    env {
      APP_ENV      = var.environment
      DATABASE_URL = secret("db-credentials", "url")
    }

    env_from {
      config_map = "app-config"
    }

    env_from {
      secret = "app-secrets"
      prefix = "SECRET_"
    }

    resources {
      cpu               = "200m..1000m"    # request..limit
      memory            = "256Mi..512Mi"
      ephemeral_storage = "1Gi..2Gi"
    }

    volume "config" {
      mount_path = "/etc/app/config.yaml"
      sub_path   = "config.yaml"
      config_map = "app-config"
    }

    volume "data" {
      mount_path = "/data"
      host_path  = "/mnt/data"
    }

    volume "cache" {
      mount_path = "/tmp"
      empty_dir  = true
      size_limit = "1Gi"              # optional: emptyDir sizeLimit
    }

    volume "certs" {
      mount_path = "/etc/tls"
      secret     = "tls-certs"
      read_only  = true
    }

    volume "storage" {
      mount_path = "/var/storage"
      pvc        = "my-pvc"
    }

    security_context {
      run_as_user     = 1000
      run_as_group    = 1000
      run_as_non_root = true
      read_only_root  = true
      allow_privilege_escalation = false
      drop_capabilities          = ["ALL"]
      # add_capabilities         = ["NET_BIND_SERVICE"]
      # seccomp_profile          = "RuntimeDefault"   # also possible per container
    }
  }

  container "nginx" {
    image = "nginx:stable-alpine"

    port "80" "http" {
      tcp_health = true
    }

    resources {
      cpu    = "100m..500m"
      memory = "64Mi..256Mi"
    }

    volume "shared" {
      mount_path = "/var/www/html"
      empty_dir  = true
    }
  }

  # --- Init Containers ---

  init "warmup" {
    image             = "my-registry/web:${var.image_tag}"
    image_pull_policy = "Always"
    command = [
      "/bin/sh",
      "-c",
      "php bin/console cache:warmup",
    ]
    volumes = ["shared"]    # reference deployment-level volumes by name

    env_from {
      config_map = "app-config"
    }

    security_context {
      run_as_user = 0
    }
  }

  # --- Pod-level Security Context ---

  security_context {
    fs_group            = 1000
    supplemental_groups = [992]   # optional: extra GIDs, e.g. the host's render group
    seccomp_profile     = "RuntimeDefault"   # optional: RuntimeDefault, Unconfined or localhost/<path>
  }

  automount_service_account_token = false   # optional: no service account token in the pod

  # --- Service ---

  service {
    name = "web-svc"                # defaults to deployment name
    port "80" "http" {}             # port 80, targetPort 80
    port "443" "https" {
      target = 8443                 # port 443 → targetPort 8443
    }
  }

  # --- Ingress ---
  #
  # A deployment may have one or more `ingress {}` blocks. Each block produces
  # one Kubernetes Ingress resource (and, when `tls = true` without an explicit
  # `tls_secret`, one cert-manager Certificate). With
  # `ingress_defaults { mode = "gateway" }` the same blocks produce Gateway API
  # HTTPRoutes instead — see "Ingress modes" above.
  #
  # Resource naming rules:
  #   - First block, no `name`  →  uses the deployment name (e.g. "web")
  #   - Later blocks, no `name` →  appended with -2, -3, ... (e.g. "web-2")
  #   - Set `name = "..."` to override explicitly
  #
  # kdef rejects (at parse time) any two ingresses whose resolved resource
  # names — or whose derived cert-manager Certificate secret names — would
  # collide within the same namespace. If you hit a Certificate collision,
  # either change the first host of one block or set `tls_secret` to BYO the
  # secret and skip Certificate generation.

  ingress {
    name         = "web"                # K8s resource name (override)
    service_name = "web-svc"            # backend service
    port         = 80                   # backend port
    host         = "web.example.com"
    class        = "nginx"              # ingressClassName (defaults to "nginx")
    tls          = true
    tls_secret   = "web-tls"            # existing TLS secret
    # Or use cert-manager:
    # issuer = "letsencrypt-production"

    annotations = {
      "nginx.ingress.kubernetes.io" = {
        "proxy-body-size"    = "50m"
        "ssl-redirect"       = "true"
        "proxy-read-timeout" = "120"
      }
    }

    # Optional: send a path prefix to another backend. service_name and port
    # above stay the backend for "/". See "Ingress paths" below.
    path "/api" {
      service_name = "api-svc"
      port         = 8080
    }
  }

  # A second ingress on the same deployment — e.g. an apex → www redirect.
  # Resource name is auto-suffixed: this becomes "web-2".
  ingress {
    host = "example.com"
    annotations = {
      "nginx.ingress.kubernetes.io/permanent-redirect" = "https://www.example.com$request_uri"
    }
  }

  # Multiple hosts on a single Ingress resource.
  # Resource name is auto-suffixed: "web-3".
  ingress {
    hosts = [
      "web.example.com",
      "www.example.com",
      "app.example.com",
    ]
    tls        = true
    tls_secret = "wildcard-tls"
  }

  # --- Autoscaling (HPA) ---

  autoscale {
    min = 2
    max = 10
    cpu = 70       # target CPU utilization %
    memory = 80    # target memory utilization %
  }

  # --- Rollout & history ---

  rollout {
    history_limit     = 3               # old ReplicaSets to keep (K8s default: 10); revision_history_limit is the older name
    strategy          = "RollingUpdate" # or "Recreate"
    max_surge         = "25%"           # int or percentage string
    max_unavailable   = 1
    progress_deadline = 600             # seconds before rollout is marked failed
  }

  # --- Raw YAML Escape Hatch ---

  raw = <<-EOT
    spec:
      template:
        spec:
          terminationGracePeriodSeconds: 60
          topologySpreadConstraints:
          - maxSkew: 1
            topologyKey: kubernetes.io/hostname
            whenUnsatisfiable: DoNotSchedule
  EOT
}
```

**No `service {}` block = no Service generated** (worker-style deployment):

```hcl
deployment "queue-consumer" {
  container "consumer" {
    image   = "my-registry/api:${var.image_tag}"
    command = ["php", "bin/console", "messenger:consume", "async"]
  }

  scale {
    replicas = 2
  }
}
```

## `daemonset` — Kubernetes DaemonSet

Runs one pod per node. Useful for log collectors, metrics agents, and node-level networking components.

The `daemonset` block accepts the same `container`, `init`, `volume`, `security_context`, `service`, and `toleration` sub-blocks as `deployment`, plus an optional top-level `node_selector`. It does **not** support `scale`, `autoscale`, or `ingress`.

```hcl
daemonset "promtail" {
  namespace       = "logs"
  service_account = "promtail"

  container "promtail" {
    image = "grafana/promtail:2.9.3"
    args  = ["-config.file=/etc/promtail/promtail.yaml"]

    port "9080" "http-metrics" {}

    env {
      HOSTNAME = field_ref("spec.nodeName")
    }

    volume "config" {
      mount_path = "/etc/promtail"
      config_map = "promtail-config"
    }

    volume "run" {
      mount_path     = "/run/promtail"
      host_path      = "/run/promtail"
      host_path_type = "DirectoryOrCreate"
    }

    volume "varlog" {
      mount_path = "/var/log"
      host_path  = "/var/log"
      read_only  = true
    }

    security_context {
      privileged  = true
      run_as_user = 0
    }

    resources {
      cpu    = "50m..200m"
      memory = "128Mi..256Mi"
    }
  }

  toleration { effect = "NoSchedule" operator = "Exists" }
  toleration { effect = "NoExecute"  operator = "Exists" }
}
```

## `statefulset` — Kubernetes StatefulSet

Manages pods with stable identities (`pod-0`, `pod-1`, …) and per-pod persistent storage via `volume_claim` templates. Use for databases, message brokers, and other stateful workloads.

A StatefulSet requires a `service_name` pointing at a governing headless Service. If you declare a `service` block whose name matches `service_name`, kdef emits it as a headless Service (`clusterIP: None`).

```hcl
statefulset "postgres" {
  namespace    = "production"
  service_name = "postgres"

  scale {
    replicas = 3
  }

  container "postgres" {
    image = "postgres:16"

    port "5432" "pg" {
      tcp_ready = true
    }

    env {
      POSTGRES_PASSWORD = secret("postgres", "password")
    }

    volume "data" {
      mount_path = "/var/lib/postgresql/data"
    }
  }

  # Per-pod persistent storage
  volume_claim "data" {
    mount_path    = "/var/lib/postgresql/data"
    storage       = "50Gi"
    storage_class = "fast-ssd"
    access_modes  = ["ReadWriteOnce"]
  }

  # Governing headless service (matches service_name → emitted as ClusterIP=None)
  service {
    port "5432" "pg" {}
  }
}
```

### Attributes

| Attribute               | Description                                                     |
|-------------------------|-----------------------------------------------------------------|
| `service_name`          | Name of the governing headless Service (required by Kubernetes)|
| `pod_management_policy` | `OrderedReady` (default) or `Parallel`                          |

### `volume_claim` block

Declares a `volumeClaimTemplates` entry. Each replica gets its own PVC named `<template>-<sts>-<ordinal>`.

| Attribute        | Required | Description                           |
|------------------|----------|---------------------------------------|
| `mount_path`     | yes      | Mount path inside the container       |
| `storage`        | yes      | Storage size (e.g. `"10Gi"`)          |
| `storage_class`  |          | StorageClass name                     |
| `access_modes`   |          | Defaults to `["ReadWriteOnce"]`       |
| `sub_path`       |          | Subpath within the volume             |
| `read_only`      |          | Mount as read-only                    |

## `cronjob` — Kubernetes CronJob

```hcl
cronjob "send-reminders" {
  namespace          = "production"
  schedule           = "*/5 * * * *"
  image              = "my-registry/api:${var.image_tag}"
  image_pull_policy  = "Always"
  image_pull_secrets = ["regcred"]
  container_name     = "my-custom-name"    # defaults to cronjob name

  command = [
    "/bin/sh",
    "-c",
    "php bin/console app:send-reminders",
  ]

  concurrency = "Forbid"    # Allow, Forbid, Replace
  deadline    = "4m"         # startingDeadlineSeconds
  restart     = "OnFailure"  # OnFailure (default), Never
  suspend     = false        # when true, k8s skips scheduled runs (default false)

  history_limit        = 2   # successful Jobs to keep (K8s default 3)
  failed_history_limit = 2   # failed Jobs to keep (K8s default 1)

  env {
    APP_NAME = "reminder-worker"
  }

  env_from {
    config_map = "app-config"
  }

  resources {
    cpu    = "100m..500m"
    memory = "128Mi..256Mi"
  }
}
```

## `configmap` — Kubernetes ConfigMap

```hcl
configmap "app-config" {
  namespace = "production"

  data = {
    "APP_ENV"  = "production"
    "APP_NAME" = "my-app"
  }
}

# Load files from disk
configmap "nginx-config" {
  namespace = "production"

  data = {
    "nginx.conf" = file("configs/nginx.conf")
  }
}
```

## `ingress` — Standalone Ingress

An `ingress` block can also stand on its own at the top level, outside any workload. This is the same block as the nested `ingress {}` inside a deployment, with two differences: it takes a label, and it carries its own namespace.

Use it when ingresses outnumber workloads, or when the list of hosts is data rather than something hand-written: many domains pointing at a single service, a tenant list generated from a database and committed as a values file. An Ingress only names a Service in Kubernetes, so nothing about it requires a workload block to sit in.

```hcl
ingress "cms-example-com" {
  namespace    = "cms"                # optional; injected from root.kdef when omitted
  service_name = "cms-public-svc"     # required
  port         = 80                   # required
  hosts        = ["example.com", "www.example.com"]
  tls          = true
}
```

Rules specific to the standalone form:

- **The label is the resource name.** An explicit `name = "..."` wins over the label, which is how you derive a name inside a `for` loop: HCL does not allow interpolation in block labels.
- **`service_name` and `port` are required.** A nested block borrows both from its workload; a standalone block has nothing to borrow from, so kdef errors at parse time rather than silently emitting a `:80` backend.
- **`namespace` follows the usual injection rules.** Set it on the block, or let the `namespace` from the block's `root.kdef` entry fill it in.
- Everything else — `tls`, `tls_secret`, `issuer`, `class`, `annotations`, `host`/`hosts` — behaves exactly as in the nested form, `ingress_defaults` included.
- The `app.kubernetes.io/name` label on the generated Ingress and Certificate is set to `service_name`, so a standalone ingress still groups with the workload it fronts.
- Collision detection is shared with nested blocks: two ingresses that resolve to the same resource name, or that would derive the same cert-manager Certificate secret name, are rejected within a namespace regardless of which form they were written in.

Combined with `for`, this is how a generated domain list becomes ingresses — see [conditionals-and-loops.md](conditionals-and-loops.md).

`kdef import` still emits nested `ingress {}` blocks under the workload owning the matching Service; it does not produce standalone blocks.

### Ingress paths: `path` blocks

By default an ingress block routes everything (`/`) on its hosts to one backend. A `path`
block, in a nested or a standalone ingress block, sends a path prefix somewhere else:

```hcl
ingress "app-example-com" {
  service_name = "web-svc"        # backend for /
  port         = 8080
  host         = "app.example.com"
  tls          = true

  path "/api" {
    service_name = "api-svc"
    port         = 8080
  }

  path "/live" {
    service_name = "live-svc"     # port: the block's own, 8080
  }
}
```

- The label is the path prefix. It must start with `/`, and `/` itself is not a path block:
  that is what the ingress block's own `service_name` and `port` are for.
- A path may appear only once per ingress block; `/api` and `/api/` count as the same path.
- `service_name` and `port` are both optional and fall back to the ingress block's own backend.
- Matching is by prefix on whole path segments: `/api` takes `/api` and `/api/x`, not `/apix`.
- Output: every host gets one path per block plus `/`, longest path first. In gateway mode the
  HTTPRoute gets one rule per path (a `PathPrefix` match) plus one for `/`.
- `kdef import` turns the extra paths of an Ingress (from its first rule) back into `path`
  blocks.

## `secret` — Kubernetes Secret

Define plain Kubernetes Secrets. Generates `v1/Secret` manifests using `stringData` (Kubernetes handles the base64 encoding).

```hcl
secret "db-credentials" {
  namespace = "production"
  type      = "Opaque"    # optional, defaults to "Opaque"

  data = {
    username = "admin"
    password = var.db_password
  }
}
```

Supports all standard Kubernetes secret types:

| Type | Description |
|------|-------------|
| `Opaque` | Default, arbitrary key-value data |
| `kubernetes.io/tls` | TLS certificate and key |
| `kubernetes.io/dockerconfigjson` | Docker registry credentials |
| `kubernetes.io/basic-auth` | Basic authentication credentials |
| `kubernetes.io/ssh-auth` | SSH authentication credentials |

Load file contents with `file()`:

```hcl
secret "tls-certs" {
  namespace = "production"
  type      = "kubernetes.io/tls"

  data = {
    "tls.crt" = file("certs/server.crt")
    "tls.key" = file("certs/server.key")
  }
}
```

Pairs naturally with `secret()` references in deployments:

```hcl
secret "db-credentials" {
  namespace = "production"
  data = {
    DATABASE_URL = var.database_url
  }
}

deployment "api" {
  namespace = "production"
  container "api" {
    image = image("api")
    env {
      DATABASE_URL = secret("db-credentials", "DATABASE_URL")
    }
  }
}
```

> **Note:** Secret values are stored in plaintext in `.kdef` files. For secrets that must be safe to commit to git, use [`sealedsecret`](#sealedsecret--bitnami-sealed-secret) instead.

---

## `sealedsecret` — Bitnami Sealed Secret

Define encrypted secrets that are safe to commit to git. Generates [Bitnami SealedSecret](https://github.com/bitnami-labs/sealed-secrets) CRD manifests.

```hcl
sealedsecret "db-credentials" {
  namespace = "production"
  type      = "Opaque"    # optional, defaults to "Opaque"

  data = {
    DATABASE_URL = "AgBy3i4OJSWK+PiTySYZZA9rO43cGDEq..."
    PASSWORD     = "AgCE9F2h7GKJF8mL3nP5rS7tV9xB2dH4..."
  }
}
```

The values in `data` are kubeseal-encrypted ciphertexts. Use `kdef seal` to encrypt plaintext values. The sealed-secrets controller in your cluster decrypts them into regular Kubernetes Secrets at deploy time.

Pairs naturally with `secret()` references in deployments:

```hcl
sealedsecret "db-credentials" {
  namespace = "production"
  data = {
    DATABASE_URL = "AgBy3i4OJSWK+PiTySYZZA9rO43cGDEq..."
  }
}

deployment "api" {
  namespace = "production"
  container "api" {
    image = image("api")
    env {
      DATABASE_URL = secret("db-credentials", "DATABASE_URL")
    }
  }
}
```

## `persistentvolumeclaim` — Persistent Volume Claim

Define PersistentVolumeClaims to request storage from the cluster.

```hcl
persistentvolumeclaim "app-data" {
  namespace     = "production"
  storage_class = "gp3"
  access_modes  = ["ReadWriteOnce"]
  storage       = "10Gi"
}
```

| Attribute       | Required | Description                                                    |
|-----------------|----------|----------------------------------------------------------------|
| `namespace`     | no       | Kubernetes namespace                                           |
| `storage_class` | no       | StorageClass name (omit to use cluster default)                |
| `access_modes`  | no       | List of access modes (default: `["ReadWriteOnce"]`)            |
| `storage`       | **yes**  | Storage size, e.g. `"5Gi"`, `"500Mi"`                         |

Valid access modes: `ReadWriteOnce`, `ReadOnlyMany`, `ReadWriteMany`, `ReadWriteOncePod`.

Pairs naturally with `pvc` volume references in deployments:

```hcl
persistentvolumeclaim "app-data" {
  namespace     = "production"
  storage_class = "gp3"
  storage       = "10Gi"
}

deployment "api" {
  namespace = "production"
  container "api" {
    image = image("api")
  }

  volume "data" {
    mount_path = "/data"
    pvc        = "app-data"
  }
}
```

## `clusterrole` — Kubernetes ClusterRole

Cluster-scoped RBAC. Use `rule {}` sub-blocks to list policy rules.

```hcl
clusterrole "promtail" {
  rule {
    api_groups = [""]
    resources  = ["nodes", "nodes/proxy", "services", "endpoints", "pods"]
    verbs      = ["get", "watch", "list"]
  }

  rule {
    non_resource_urls = ["/metrics"]
    verbs             = ["get"]
  }
}
```

If `api_groups` is omitted and `resources` is set, it defaults to `[""]` (the core API group).

## `clusterrolebinding` — Kubernetes ClusterRoleBinding

Binds a ClusterRole to one or more subjects (typically ServiceAccounts). Use a `role_ref {}` block and one or more `subject {}` blocks.

```hcl
clusterrolebinding "promtail" {
  role_ref {
    name = "promtail"  # kind defaults to "ClusterRole"
  }

  subject {
    # kind defaults to "ServiceAccount"
    name      = "promtail"
    namespace = "logs"
  }
}
```

## `crd`: Kubernetes CustomResourceDefinition

Declares a custom resource type. The label is the CRD name, which Kubernetes requires to be `<plural>.<group>`; kdef takes the plural and the group from it.

```hcl
crd "volumes.storage.example.com" {
  kind        = "Volume"
  scope       = "Cluster"      # "Namespaced" (default) or "Cluster"
  short_names = ["wfv"]
  categories  = ["storage"]

  version "v1alpha1" {
    schema             = file("volume.schema.yaml")
    status_subresource = true

    column "Nodes" {
      type      = "string"
      json_path = ".spec.replicas[*].node"
    }
  }
}
```

| Attribute | Default | |
|---|---|---|
| `kind` | required | Kind of the custom resource |
| `scope` | `"Namespaced"` | or `"Cluster"` |
| `singular` | lowercase `kind` | |
| `list_kind` | `kind` + `"List"` | |
| `short_names`, `categories` | none | lists |

Each `version "<name>"` block:

- `served`: default `true`.
- `storage`: default `true` when it is the only version. With several versions exactly one must set it.
- `schema`: the `openAPIV3Schema`, either as YAML or JSON text (usually `file("x.yaml")` or a heredoc) or as an HCL object. It is passed through unchanged. Without it the version accepts any fields (`type: object` with `x-kubernetes-preserve-unknown-fields: true`).
- `status_subresource`: adds `subresources.status`, so the status can only be written through `/status`.
- `column "<name>" {}`: an extra `kubectl get` column with `type` (`integer`, `number`, `string`, `boolean`, `date`) and `json_path`, both required, plus optional `description`, `format` and `priority`.

A CRD is cluster-scoped: it gets no namespace, and it renders before every other resource so the custom resources that use it can be applied in the same run.

## `csidriver`: Kubernetes CSIDriver

Tells kubelet how to talk to a CSI driver. The label is the driver name.

```hcl
csidriver "files.example.com" {
  lifecycle_modes = ["Ephemeral"]   # "Persistent" and/or "Ephemeral"
  fs_group_policy = "None"          # "None", "File", "ReadWriteOnceWithFSType"
}
```

`attach_required`, `pod_info_on_mount` and `requires_republish` default to `false`.

## Volumes: CSI and mount propagation

A `volume` can also be an inline CSI volume, and any volume can set how mounts propagate:

```hcl
volume "data" {
  mount_path        = "/data/cms"
  csi_driver        = "files.example.com"
  csi_attributes    = { bucket = "shop", uid = "1000", gid = "1000" }
  csi_secret        = "files-shop"    # nodePublishSecretRef, in the pod's namespace
  read_only         = false
  mount_propagation = "HostToContainer"   # "None" (default), "HostToContainer", "Bidirectional"
}
```

A CSI node plugin's own DaemonSet mounts the kubelet pods directory with `mount_propagation = "Bidirectional"` (and a privileged `security_context`); pods using a FUSE-backed CSI volume mount it with `HostToContainer`, so a mount the driver re-creates after a restart reaches them.

## Pod scheduling: `toleration`, `node_selector`, host namespaces

All workload block types (`deployment`, `daemonset`, `statefulset`, `cronjob`) accept:

- `node_selector` — map; pods only schedule on nodes whose labels match.
- `toleration {}` — zero or more sub-blocks; tolerate node taints.
- `host_network`, `host_pid`, `host_ipc` — bool; share the host's network / PID / IPC namespace. Typical for DaemonSets that need node-level visibility (node-exporter, log collectors, CNI agents).
- `dns_policy` — `ClusterFirst` (K8s default), `ClusterFirstWithHostNet` (use this with `host_network`), `Default`, or `None`.

```hcl
daemonset "node-exporter" {
  namespace    = "monitoring"
  host_network = true
  host_pid     = true
  dns_policy   = "ClusterFirstWithHostNet"

  container "exporter" {
    image = "quay.io/prometheus/node-exporter:v1.8.0"
    args  = [
      "--path.rootfs=/host",
      "--web.listen-address=:9100",
    ]
    port "9100" "metrics" { tcp_ready = true }

    volume "rootfs" {
      mount_path = "/host"
      host_path  = "/"
      read_only  = true
    }
  }

  toleration { operator = "Exists" effect = "NoSchedule" }
}
```

```hcl
daemonset "gpu-driver" {
  namespace     = "kube-system"
  node_selector = { "gpu" = "nvidia" }

  toleration {
    key      = "nvidia.com/gpu"
    operator = "Exists"
    effect   = "NoSchedule"
  }

  container "driver" {
    image = "nvidia/driver:550"
    security_context {
      privileged = true
    }
  }
}
```

### `node_affinity`: schedule by node label expressions

`node_selector` only matches labels that equal a value. A `node_affinity` block takes one
label expression with any operator Kubernetes knows, so it can also keep pods off nodes that
have a label. Every workload type accepts zero or more of them.

- `key` (required): the node label.
- `operator` (required): `In`, `NotIn`, `Exists`, `DoesNotExist`, `Gt` or `Lt`.
- `values`: a list of strings. `In` and `NotIn` need at least one, `Gt` and `Lt` exactly one
  whole number, `Exists` and `DoesNotExist` none.
- `weight`: 1 to 100. Without it the expression is required; with it, a preference.

All required blocks of a workload must match together: they become the expressions of one
node selector term. Each weighted block becomes a preference of its own. For several terms
that are tried in turn (OR), or match fields, use `raw`.

```hcl
deployment "api" {
  # Not on the storage nodes.
  node_affinity {
    key      = "gsid.nl/storage"
    operator = "DoesNotExist"
  }

  # Rather on the fast nodes.
  node_affinity {
    key      = "gsid.nl/tier"
    operator = "In"
    values   = ["fast"]
    weight   = 50
  }

  container "api" {
    image = "my-registry/api:1.0"
  }
}
```

## Pod hardening: seccomp, capabilities, service account token

- `automount_service_account_token = false` (workload level, every workload type): no token of
  the service account in the pod, for apps that never talk to the Kubernetes API.
- `seccomp_profile` in `security_context`: `"RuntimeDefault"`, `"Unconfined"`, or
  `"localhost/<path>"` for a profile in the kubelet's seccomp directory. In the workload's
  `security_context` it applies to the whole pod; in a container's, to that container only.
- `allow_privilege_escalation`, `add_capabilities` and `drop_capabilities` in a container's
  (or init container's) `security_context`. Capability names go without the
  `CAP_` prefix, such as `"ALL"` or `"NET_BIND_SERVICE"`.

A `cronjob` has a single container, so its one `security_context` belongs to that container,
`seccomp_profile` included.

```hcl
deployment "app" {
  automount_service_account_token = false

  security_context {
    seccomp_profile = "RuntimeDefault"
  }

  container "app" {
    image = "my-registry/app:1.0"

    security_context {
      run_as_non_root            = true
      read_only_root             = true
      allow_privilege_escalation = false
      drop_capabilities          = ["ALL"]
    }
  }
}
```

## Devices: GPUs and other extended resources

A container gets a device that a device plugin offers (a GPU, a render node,
an FPGA) with `devices` in its `resources` block: the extended resource name,
always with a domain, and how many. It is rendered as a limit only; Kubernetes
uses the limit as the request for extended resources, and only schedules the
pod on a node that has one free.

When the device node belongs to a group on the host (such as `render` for
`/dev/dri/renderD128`), a non-root container also needs that group:
`supplemental_groups` in the pod-level `security_context`.

```hcl
deployment "llm" {
  namespace = "ai"

  container "llm" {
    image = "ghcr.io/ggml-org/llama.cpp:server-vulkan"
    args  = ["--n-gpu-layers", "99"]

    resources {
      cpu     = "2..8"
      memory  = "4Gi..6Gi"
      devices = { "devic.es/dri" = 1 }   # from generic-device-plugin
    }

    security_context {
      run_as_user     = 1000
      run_as_non_root = true
    }
  }

  security_context {
    fs_group            = 1000
    supplemental_groups = [992]   # GID of `render` on the nodes
  }
}
```

## Downward API: `field_ref()`

Env vars can read pod/node metadata via `field_ref()`:

```hcl
env {
  NODE_NAME = field_ref("spec.nodeName")
  POD_NAME  = field_ref("metadata.name")
  POD_NS    = field_ref("metadata.namespace")
  POD_IP    = field_ref("status.podIP")
}
```

This generates `valueFrom.fieldRef` in the rendered manifest.
