package lsp

import protocol "github.com/tliron/glsp/protocol_3_16"

// AttrSchema describes an attribute within a block.
type AttrSchema struct {
	Name     string
	Doc      string
	Required bool
	Kind     protocol.CompletionItemKind
}

// BlockSchema describes a block type and its children.
type BlockSchema struct {
	Type       string
	Labels     int // number of labels (0 = no labels)
	Doc        string
	Attributes []AttrSchema
	SubBlocks  []BlockSchema
}

// FuncSchema describes a built-in function.
type FuncSchema struct {
	Name      string
	Signature string
	Doc       string
}

var builtinFunctions = []FuncSchema{
	{Name: "secret", Signature: `secret("secret-name", "key")`, Doc: "Reference a Kubernetes Secret key (generates valueFrom.secretKeyRef)"},
	{Name: "configmap", Signature: `configmap("configmap-name", "key")`, Doc: "Reference a ConfigMap key (generates valueFrom.configMapKeyRef)"},
	{Name: "field_ref", Signature: `field_ref("spec.nodeName")`, Doc: "Downward-API reference (generates valueFrom.fieldRef)"},
	{Name: "file", Signature: `file("path")`, Doc: "Read file contents (resolved relative to project directory)"},
	{Name: "image", Signature: `image("name")`, Doc: "Resolve an image alias from an images {} block"},
}

var topLevelBlocks = []BlockSchema{
	deploymentSchema,
	daemonsetSchema,
	statefulsetSchema,
	cronjobSchema,
	configmapSchema,
	secretBlockSchema,
	sealedSecretSchema,
	pvcSchema,
	clusterRoleSchema,
	clusterRoleBindingSchema,
	crdSchema,
	csiDriverSchema,
	standaloneIngressSchema,
	imagesSchema,
	ingressDefaultsSchema,
}

var deploymentSchema = BlockSchema{
	Type:   "deployment",
	Labels: 1,
	Doc:    "Kubernetes Deployment with containers, service, and ingress",
	Attributes: []AttrSchema{
		{Name: "namespace", Doc: "Kubernetes namespace"},
		{Name: "labels", Doc: "Custom pod labels (map)"},
		{Name: "selector", Doc: "Custom label selector (map)"},
		{Name: "image_pull_secrets", Doc: "List of image pull secret names"},
		{Name: "service_account", Doc: "ServiceAccount name"},
		{Name: "node_selector", Doc: "Node labels required for scheduling (map)"},
		{Name: "host_network", Doc: "Share the host network namespace (bool)"},
		{Name: "host_pid", Doc: "Share the host PID namespace (bool)"},
		{Name: "host_ipc", Doc: "Share the host IPC namespace (bool)"},
		{Name: "dns_policy", Doc: "DNS policy: ClusterFirst (default), ClusterFirstWithHostNet, Default, None"},
		{Name: "automount_service_account_token", Doc: "Mount the service account token in the pod (bool; K8s default true)"},
		{Name: "raw", Doc: "Raw YAML to deep-merge into the manifest"},
	},
	SubBlocks: []BlockSchema{
		containerSchema,
		initContainerSchema,
		sidecarSchema,
		scaleSchema,
		volumeSchema,
		securityContextSchema,
		serviceSchema,
		ingressSchema,
		autoscaleSchema,
		tolerationSchema,
		nodeAffinitySchema,
	},
}

var daemonsetSchema = BlockSchema{
	Type:   "daemonset",
	Labels: 1,
	Doc:    "Kubernetes DaemonSet (one pod per node)",
	Attributes: []AttrSchema{
		{Name: "namespace", Doc: "Kubernetes namespace"},
		{Name: "labels", Doc: "Custom pod labels (map)"},
		{Name: "selector", Doc: "Custom label selector (map)"},
		{Name: "image_pull_secrets", Doc: "List of image pull secret names"},
		{Name: "service_account", Doc: "ServiceAccount name"},
		{Name: "node_selector", Doc: "Node labels required for scheduling (map)"},
		{Name: "host_network", Doc: "Share the host network namespace (bool)"},
		{Name: "host_pid", Doc: "Share the host PID namespace (bool)"},
		{Name: "host_ipc", Doc: "Share the host IPC namespace (bool)"},
		{Name: "dns_policy", Doc: "DNS policy: ClusterFirst (default), ClusterFirstWithHostNet, Default, None"},
		{Name: "automount_service_account_token", Doc: "Mount the service account token in the pod (bool; K8s default true)"},
		{Name: "raw", Doc: "Raw YAML to deep-merge into the manifest"},
	},
	SubBlocks: []BlockSchema{
		containerSchema,
		initContainerSchema,
		volumeSchema,
		securityContextSchema,
		serviceSchema,
		tolerationSchema,
		nodeAffinitySchema,
	},
}

var statefulsetSchema = BlockSchema{
	Type:   "statefulset",
	Labels: 1,
	Doc:    "Kubernetes StatefulSet (stable pod identity and per-pod storage)",
	Attributes: []AttrSchema{
		{Name: "namespace", Doc: "Kubernetes namespace"},
		{Name: "labels", Doc: "Custom pod labels (map)"},
		{Name: "selector", Doc: "Custom label selector (map)"},
		{Name: "image_pull_secrets", Doc: "List of image pull secret names"},
		{Name: "service_account", Doc: "ServiceAccount name"},
		{Name: "service_name", Doc: "Governing headless Service name (required by K8s)"},
		{Name: "pod_management_policy", Doc: "Pod management policy: OrderedReady (default), Parallel"},
		{Name: "node_selector", Doc: "Node labels required for scheduling (map)"},
		{Name: "host_network", Doc: "Share the host network namespace (bool)"},
		{Name: "host_pid", Doc: "Share the host PID namespace (bool)"},
		{Name: "host_ipc", Doc: "Share the host IPC namespace (bool)"},
		{Name: "dns_policy", Doc: "DNS policy: ClusterFirst (default), ClusterFirstWithHostNet, Default, None"},
		{Name: "automount_service_account_token", Doc: "Mount the service account token in the pod (bool; K8s default true)"},
		{Name: "raw", Doc: "Raw YAML to deep-merge into the manifest"},
	},
	SubBlocks: []BlockSchema{
		containerSchema,
		initContainerSchema,
		scaleSchema,
		volumeSchema,
		volumeClaimSchema,
		securityContextSchema,
		serviceSchema,
		ingressSchema,
		tolerationSchema,
		nodeAffinitySchema,
	},
}

var tolerationSchema = BlockSchema{
	Type: "toleration",
	Doc:  "Pod toleration for node taints",
	Attributes: []AttrSchema{
		{Name: "key", Doc: "Taint key to tolerate"},
		{Name: "operator", Doc: `"Equal" (default) or "Exists"`},
		{Name: "value", Doc: "Taint value (for Equal operator)"},
		{Name: "effect", Doc: `"NoSchedule", "PreferNoSchedule", "NoExecute"`},
		{Name: "toleration_seconds", Doc: "How long to tolerate NoExecute (seconds)"},
	},
}

var nodeAffinitySchema = BlockSchema{
	Type: "node_affinity",
	Doc:  "Node label expression for scheduling: required unless it has a weight",
	Attributes: []AttrSchema{
		{Name: "key", Doc: "Node label key", Required: true},
		{Name: "operator", Doc: `"In", "NotIn", "Exists", "DoesNotExist", "Gt", "Lt"`, Required: true},
		{Name: "values", Doc: "Label values (list; In/NotIn: one or more, Gt/Lt: one whole number, Exists/DoesNotExist: none)"},
		{Name: "weight", Doc: "1-100: a preference instead of a requirement"},
	},
}

var clusterRoleSchema = BlockSchema{
	Type:   "clusterrole",
	Labels: 1,
	Doc:    "Kubernetes ClusterRole (cluster-scoped RBAC)",
	SubBlocks: []BlockSchema{
		policyRuleSchema,
	},
}

var policyRuleSchema = BlockSchema{
	Type: "rule",
	Doc:  "ClusterRole / Role policy rule",
	Attributes: []AttrSchema{
		{Name: "api_groups", Doc: "API groups (use [\"\"] for core)"},
		{Name: "resources", Doc: "Resource types (e.g. [\"pods\", \"nodes\"])"},
		{Name: "resource_names", Doc: "Optional named resource restrictions"},
		{Name: "verbs", Doc: "Verbs (e.g. [\"get\", \"list\", \"watch\"])", Required: true},
		{Name: "non_resource_urls", Doc: "Non-resource URLs (e.g. [\"/metrics\"])"},
	},
}

var clusterRoleBindingSchema = BlockSchema{
	Type:   "clusterrolebinding",
	Labels: 1,
	Doc:    "Kubernetes ClusterRoleBinding",
	SubBlocks: []BlockSchema{
		roleRefSchema,
		subjectSchema,
	},
}

var crdSchema = BlockSchema{
	Type:   "crd",
	Labels: 1,
	Doc:    "Kubernetes CustomResourceDefinition, named \"<plural>.<group>\"",
	Attributes: []AttrSchema{
		{Name: "kind", Doc: "Kind of the custom resource (e.g. \"Volume\")", Required: true},
		{Name: "scope", Doc: `"Namespaced" (default) or "Cluster"`},
		{Name: "singular", Doc: "Singular name (default: lowercase kind)"},
		{Name: "list_kind", Doc: "List kind (default: kind + \"List\")"},
		{Name: "short_names", Doc: "Short names for kubectl (list)"},
		{Name: "categories", Doc: "Categories for kubectl get <category> (list)"},
	},
	SubBlocks: []BlockSchema{
		crdVersionSchema,
	},
}

var csiDriverSchema = BlockSchema{
	Type:   "csidriver",
	Labels: 1,
	Doc:    "Kubernetes CSIDriver (how kubelet talks to a CSI driver)",
	Attributes: []AttrSchema{
		{Name: "attach_required", Doc: "Needs a ControllerPublish step (default false)"},
		{Name: "pod_info_on_mount", Doc: "Pass pod name, namespace and UID on mount (default false)"},
		{Name: "requires_republish", Doc: "Call NodePublishVolume periodically (default false)"},
		{Name: "fs_group_policy", Doc: `"None", "File" or "ReadWriteOnceWithFSType"`},
		{Name: "lifecycle_modes", Doc: `List of "Persistent" and/or "Ephemeral"`},
	},
}

var crdVersionSchema = BlockSchema{
	Type:   "version",
	Labels: 1,
	Doc:    "CRD version (e.g. \"v1alpha1\")",
	Attributes: []AttrSchema{
		{Name: "served", Doc: "Serve this version (default true)"},
		{Name: "storage", Doc: "Storage version (default true when it is the only version)"},
		{Name: "schema", Doc: "OpenAPI v3 schema: YAML/JSON text (file(\"x.yaml\")) or an HCL object; default accepts any fields"},
		{Name: "status_subresource", Doc: "Enable the /status subresource"},
	},
	SubBlocks: []BlockSchema{
		crdColumnSchema,
	},
}

var crdColumnSchema = BlockSchema{
	Type:   "column",
	Labels: 1,
	Doc:    "Additional printer column for kubectl get",
	Attributes: []AttrSchema{
		{Name: "type", Doc: `"integer", "number", "string", "boolean" or "date"`, Required: true},
		{Name: "json_path", Doc: "JSONPath into the resource (e.g. \".spec.node\")", Required: true},
		{Name: "description", Doc: "Column description"},
		{Name: "format", Doc: "OpenAPI format (e.g. \"date-time\")"},
		{Name: "priority", Doc: "0 shows by default, higher only with -o wide"},
	},
}

var roleRefSchema = BlockSchema{
	Type: "role_ref",
	Doc:  "Reference to a ClusterRole or Role",
	Attributes: []AttrSchema{
		{Name: "kind", Doc: `"ClusterRole" (default) or "Role"`},
		{Name: "name", Doc: "Role name", Required: true},
	},
}

var subjectSchema = BlockSchema{
	Type: "subject",
	Doc:  "Binding subject (ServiceAccount, User, or Group)",
	Attributes: []AttrSchema{
		{Name: "kind", Doc: `"ServiceAccount" (default), "User", or "Group"`},
		{Name: "name", Doc: "Subject name", Required: true},
		{Name: "namespace", Doc: "Namespace (required for ServiceAccount kind)"},
	},
}

var volumeClaimSchema = BlockSchema{
	Type:   "volume_claim",
	Labels: 1,
	Doc:    "StatefulSet volumeClaimTemplate (per-pod PVC)",
	Attributes: []AttrSchema{
		{Name: "mount_path", Doc: "Mount path inside the container", Required: true},
		{Name: "sub_path", Doc: "Subpath within the volume"},
		{Name: "read_only", Doc: "Mount as read-only (bool)"},
		{Name: "storage_class", Doc: "StorageClass name"},
		{Name: "access_modes", Doc: "Access modes (default [\"ReadWriteOnce\"])"},
		{Name: "storage", Doc: "Storage size (e.g. \"10Gi\")", Required: true},
	},
}

var containerSchema = BlockSchema{
	Type:   "container",
	Labels: 1,
	Doc:    "Application container",
	Attributes: []AttrSchema{
		{Name: "image", Doc: "Container image", Required: true},
		{Name: "image_pull_policy", Doc: "Pull policy: IfNotPresent, Always, Never"},
		{Name: "command", Doc: "Container command (list of strings, overrides ENTRYPOINT)"},
		{Name: "args", Doc: "Container args (list of strings, overrides CMD)"},
		{Name: "working_dir", Doc: "Working directory inside the container"},
	},
	SubBlocks: []BlockSchema{
		portSchema,
		envBlockSchema,
		envFromSchema,
		resourcesSchema,
		volumeSchema,
		securityContextSchema,
		probesSchema,
		lifecycleSchema,
	},
}

var probeHandlerAttrs = []AttrSchema{
	{Name: "exec", Doc: "Exec probe command (list of strings)"},
	{Name: "tcp_socket_port", Doc: "TCP socket probe target port"},
	{Name: "initial_delay", Doc: "Seconds before first probe (initialDelaySeconds)"},
	{Name: "period", Doc: "Seconds between probes (periodSeconds)"},
	{Name: "timeout", Doc: "Per-probe timeout in seconds (timeoutSeconds)"},
	{Name: "failure_threshold", Doc: "Consecutive failures before restart (failureThreshold)"},
	{Name: "success_threshold", Doc: "Consecutive successes required (successThreshold)"},
}

var httpGetSchema = BlockSchema{
	Type: "http_get",
	Doc:  "HTTP GET probe handler",
	Attributes: []AttrSchema{
		{Name: "path", Doc: "HTTP path", Required: true},
		{Name: "port", Doc: "HTTP port", Required: true},
	},
}

var livenessProbeSchema = BlockSchema{
	Type:       "liveness",
	Doc:        "Liveness probe",
	Attributes: probeHandlerAttrs,
	SubBlocks:  []BlockSchema{httpGetSchema},
}

var readinessProbeSchema = BlockSchema{
	Type:       "readiness",
	Doc:        "Readiness probe",
	Attributes: probeHandlerAttrs,
	SubBlocks:  []BlockSchema{httpGetSchema},
}

var startupProbeSchema = BlockSchema{
	Type:       "startup",
	Doc:        "Startup probe",
	Attributes: probeHandlerAttrs,
	SubBlocks:  []BlockSchema{httpGetSchema},
}

var probesSchema = BlockSchema{
	Type: "probes",
	Doc:  "Container probes: liveness, readiness, startup",
	SubBlocks: []BlockSchema{
		livenessProbeSchema,
		readinessProbeSchema,
		startupProbeSchema,
	},
}

var lifecycleHandlerAttrs = []AttrSchema{
	{Name: "exec", Doc: "Exec command (list of strings)"},
}

var preStopSchema = BlockSchema{
	Type:       "pre_stop",
	Doc:        "preStop lifecycle hook",
	Attributes: lifecycleHandlerAttrs,
	SubBlocks:  []BlockSchema{httpGetSchema},
}

var postStartSchema = BlockSchema{
	Type:       "post_start",
	Doc:        "postStart lifecycle hook",
	Attributes: lifecycleHandlerAttrs,
	SubBlocks:  []BlockSchema{httpGetSchema},
}

var lifecycleSchema = BlockSchema{
	Type: "lifecycle",
	Doc:  "Container lifecycle hooks",
	SubBlocks: []BlockSchema{
		preStopSchema,
		postStartSchema,
	},
}

var initContainerSchema = BlockSchema{
	Type:   "init",
	Labels: 1,
	Doc:    "Init container (runs before app containers)",
	Attributes: []AttrSchema{
		{Name: "image", Doc: "Container image", Required: true},
		{Name: "image_pull_policy", Doc: "Pull policy: IfNotPresent, Always, Never"},
		{Name: "command", Doc: "Container command (list of strings)"},
		{Name: "args", Doc: "Container args (list of strings)"},
		{Name: "volumes", Doc: "Volume mount names to inherit from deployment"},
	},
	SubBlocks: []BlockSchema{
		envBlockSchema,
		envFromSchema,
		securityContextSchema,
	},
}

var sidecarSchema = BlockSchema{
	Type:   "sidecar",
	Labels: 1,
	Doc:    "Sidecar container",
	Attributes: []AttrSchema{
		{Name: "image", Doc: "Container image", Required: true},
		{Name: "command", Doc: "Container command (list of strings)"},
	},
	SubBlocks: []BlockSchema{
		portSchema,
		envBlockSchema,
		envFromSchema,
		resourcesSchema,
		volumeSchema,
		securityContextSchema,
	},
}

var portSchema = BlockSchema{
	Type:   "port",
	Labels: 2,
	Doc:    "Container port (labels: number, name)",
	Attributes: []AttrSchema{
		{Name: "health", Doc: "HTTP liveness probe path"},
		{Name: "ready", Doc: "HTTP readiness probe path"},
		{Name: "tcp_health", Doc: "Use TCP liveness probe (bool)"},
		{Name: "tcp_ready", Doc: "Use TCP readiness probe (bool)"},
		{Name: "initial_delay", Doc: "Probe initial delay seconds"},
		{Name: "period", Doc: "Probe period seconds"},
		{Name: "timeout", Doc: "Probe timeout seconds"},
		{Name: "failures", Doc: "Failure threshold"},
		{Name: "successes", Doc: "Success threshold"},
	},
}

var envBlockSchema = BlockSchema{
	Type: "env",
	Doc:  "Environment variables (key = value pairs)",
}

var envFromSchema = BlockSchema{
	Type: "env_from",
	Doc:  "Import all keys from a ConfigMap or Secret",
	Attributes: []AttrSchema{
		{Name: "config_map", Doc: "ConfigMap name to import"},
		{Name: "secret", Doc: "Secret name to import"},
		{Name: "prefix", Doc: "Prefix for imported env var names"},
	},
}

var resourcesSchema = BlockSchema{
	Type: "resources",
	Doc:  "CPU, memory, and storage resource requests/limits",
	Attributes: []AttrSchema{
		{Name: "cpu", Doc: `CPU request..limit (e.g. "200m..1000m")`},
		{Name: "memory", Doc: `Memory request..limit (e.g. "256Mi..512Mi")`},
		{Name: "ephemeral_storage", Doc: `Ephemeral storage request..limit (e.g. "1Gi..2Gi")`},
		{Name: "devices", Doc: `Extended resources from a device plugin and how many (e.g. { "devic.es/dri" = 1 })`},
	},
}

var volumeSchema = BlockSchema{
	Type:   "volume",
	Labels: 1,
	Doc:    "Volume mount",
	Attributes: []AttrSchema{
		{Name: "mount_path", Doc: "Mount path inside the container", Required: true},
		{Name: "sub_path", Doc: "Subpath within the volume"},
		{Name: "read_only", Doc: "Mount as read-only (bool)"},
		{Name: "secret", Doc: "Secret name as volume source"},
		{Name: "config_map", Doc: "ConfigMap name as volume source"},
		{Name: "empty_dir", Doc: "Use ephemeral empty directory (bool)"},
		{Name: "size_limit", Doc: `Size limit for emptyDir (e.g. "1Gi"); ignored unless empty_dir is true`},
		{Name: "pvc", Doc: "PersistentVolumeClaim name"},
		{Name: "host_path", Doc: "Host path to mount"},
		{Name: "host_path_type", Doc: `Host path type: "DirectoryOrCreate", "FileOrCreate", "Directory", "File", "Socket", etc.`},
		{Name: "csi_driver", Doc: "CSI driver for an inline (ephemeral) CSI volume"},
		{Name: "csi_attributes", Doc: "volumeAttributes passed to the CSI driver (map)"},
		{Name: "csi_secret", Doc: "Secret passed to the CSI driver as nodePublishSecretRef"},
		{Name: "mount_propagation", Doc: `"None" (default), "HostToContainer" or "Bidirectional"`},
	},
}

var securityContextSchema = BlockSchema{
	Type: "security_context",
	Doc:  "Pod or container security context",
	Attributes: []AttrSchema{
		{Name: "run_as_user", Doc: "UID to run as"},
		{Name: "run_as_group", Doc: "GID to run as"},
		{Name: "run_as_non_root", Doc: "Require non-root (bool)"},
		{Name: "read_only_root", Doc: "Read-only root filesystem (bool)"},
		{Name: "fs_group", Doc: "Filesystem group ID (pod-level)"},
		{Name: "supplemental_groups", Doc: "Extra group IDs for all processes, e.g. [992] for a host's render group (pod-level)"},
		{Name: "seccomp_profile", Doc: `"RuntimeDefault", "Unconfined" or "localhost/<path>" (pod-level on a workload, container-level in a container)`},
		{Name: "privileged", Doc: "Run container in privileged mode (bool, container-level)"},
		{Name: "allow_privilege_escalation", Doc: "Allow gaining more privileges than the parent process (bool, container-level)"},
		{Name: "add_capabilities", Doc: `Linux capabilities to add, e.g. ["NET_BIND_SERVICE"] (container-level)`},
		{Name: "drop_capabilities", Doc: `Linux capabilities to drop, e.g. ["ALL"] (container-level)`},
	},
}

var scaleSchema = BlockSchema{
	Type: "scale",
	Doc:  "Replica count",
	Attributes: []AttrSchema{
		{Name: "replicas", Doc: "Number of replicas", Required: true},
	},
}

var serviceSchema = BlockSchema{
	Type: "service",
	Doc:  "Kubernetes Service (omit for worker-style deployments)",
	Attributes: []AttrSchema{
		{Name: "name", Doc: "Service resource name (defaults to deployment name)"},
		{Name: "type", Doc: "Service type: ClusterIP, NodePort, LoadBalancer"},
	},
	SubBlocks: []BlockSchema{
		servicePortSchema,
	},
}

var servicePortSchema = BlockSchema{
	Type:   "port",
	Labels: 2,
	Doc:    "Service port (labels: number, name)",
	Attributes: []AttrSchema{
		{Name: "target", Doc: "Target port number (defaults to port number)"},
	},
}

var ingressDefaultsSchema = BlockSchema{
	Type: "ingress_defaults",
	Doc:  "Shared defaults inherited by all ingress blocks. Set once at root level.",
	Attributes: []AttrSchema{
		{Name: "mode", Doc: "Ingress mode: \"ingress\" (default, classic Ingress resource) or \"gateway\" (Gateway API HTTPRoute)"},
		{Name: "class", Doc: "Ingress class name for classic mode (defaults to \"nginx\")"},
		{Name: "gateway", Doc: "Gateway resource name for gateway mode"},
		{Name: "gateway_namespace", Doc: "Namespace of the Gateway resource (gateway mode, optional)"},
		{Name: "tls", Doc: "Enable TLS for all ingress blocks (bool)"},
		{Name: "tls_secret", Doc: "Default TLS secret name"},
		{Name: "issuer", Doc: "Default cert-manager issuer name"},
		{Name: "annotations", Doc: "Default ingress annotations (map, supports nesting)"},
	},
}

var ingressSchema = BlockSchema{
	Type: "ingress",
	Doc:  "Kubernetes Ingress. Repeatable per workload — each `ingress {}` block becomes its own Ingress resource (and Certificate when `tls = true` without `tls_secret`). Resource name defaults to the workload name on the first block and is auto-suffixed (-2, -3, ...) on later blocks.",
	Attributes: []AttrSchema{
		{Name: "name", Doc: "Ingress resource name (overrides the auto-derived name; nested blocks only)"},
		{Name: "namespace", Doc: "Kubernetes namespace (top-level ingress blocks only)"},
		{Name: "service_name", Doc: "Backend service name"},
		{Name: "port", Doc: "Backend port number"},
		{Name: "host", Doc: "Single hostname"},
		{Name: "hosts", Doc: "Multiple hostnames (list)"},
		{Name: "tls", Doc: "Enable TLS (bool)"},
		{Name: "tls_secret", Doc: "TLS secret name"},
		{Name: "issuer", Doc: "Cert-manager issuer name"},
		{Name: "class", Doc: "Ingress class name (defaults to \"nginx\")"},
		{Name: "annotations", Doc: "Ingress annotations (map, supports nesting)"},
	},
	SubBlocks: []BlockSchema{ingressPathSchema},
}

var ingressPathSchema = BlockSchema{
	Type:   "path",
	Labels: 1,
	Doc:    "Route a path prefix (the label, e.g. \"/api\") to another backend. The ingress block's own service_name and port stay the backend for /.",
	Attributes: []AttrSchema{
		{Name: "service_name", Doc: "Backend service for this path (defaults to the ingress block's)"},
		{Name: "port", Doc: "Backend port for this path (defaults to the ingress block's)"},
	},
}

// standaloneIngressSchema is the top-level form: `ingress "name" {}`. It shares
// ingressSchema's attributes (only the completion snippet differs, since the
// label names the resource), and requires an explicit backend.
var standaloneIngressSchema = BlockSchema{
	Type:       "ingress",
	Labels:     1,
	Doc:        "Standalone Kubernetes Ingress, not attached to a workload. The label is the resource name. `service_name` and `port` are required. Composes with `for` to generate one Ingress per entry in a values list.",
	Attributes: ingressSchema.Attributes,
	SubBlocks:  ingressSchema.SubBlocks,
}

var autoscaleSchema = BlockSchema{
	Type: "autoscale",
	Doc:  "Horizontal Pod Autoscaler",
	Attributes: []AttrSchema{
		{Name: "min", Doc: "Minimum replicas", Required: true},
		{Name: "max", Doc: "Maximum replicas", Required: true},
		{Name: "cpu", Doc: "Target CPU utilization %"},
		{Name: "memory", Doc: "Target memory utilization %"},
	},
}

var cronjobSchema = BlockSchema{
	Type:   "cronjob",
	Labels: 1,
	Doc:    "Kubernetes CronJob",
	Attributes: []AttrSchema{
		{Name: "image", Doc: "Container image", Required: true},
		{Name: "schedule", Doc: "Cron schedule expression", Required: true},
		{Name: "namespace", Doc: "Kubernetes namespace"},
		{Name: "image_pull_policy", Doc: "Pull policy: IfNotPresent, Always, Never"},
		{Name: "image_pull_secrets", Doc: "List of image pull secret names"},
		{Name: "service_account", Doc: "ServiceAccount name"},
		{Name: "container_name", Doc: "Custom container name (defaults to cronjob name)"},
		{Name: "command", Doc: "Container command (list of strings)"},
		{Name: "args", Doc: "Container args (list of strings)"},
		{Name: "node_selector", Doc: "Node labels required for scheduling (map)"},
		{Name: "host_network", Doc: "Share the host network namespace (bool)"},
		{Name: "host_pid", Doc: "Share the host PID namespace (bool)"},
		{Name: "host_ipc", Doc: "Share the host IPC namespace (bool)"},
		{Name: "dns_policy", Doc: "DNS policy: ClusterFirst (default), ClusterFirstWithHostNet, Default, None"},
		{Name: "automount_service_account_token", Doc: "Mount the service account token in the pod (bool; K8s default true)"},
		{Name: "concurrency", Doc: "Concurrency policy: Allow, Forbid, Replace"},
		{Name: "deadline", Doc: "Starting deadline (e.g. \"4m\")"},
		{Name: "restart", Doc: "Restart policy: OnFailure, Never"},
		{Name: "suspend", Doc: "If true, Kubernetes skips scheduled runs (bool; default false)"},
		{Name: "history_limit", Doc: "Successful Jobs to keep (successfulJobsHistoryLimit; K8s default 3)"},
		{Name: "failed_history_limit", Doc: "Failed Jobs to keep (failedJobsHistoryLimit; K8s default 1)"},
	},
	SubBlocks: []BlockSchema{
		envBlockSchema,
		envFromSchema,
		resourcesSchema,
		volumeSchema,
		securityContextSchema,
		tolerationSchema,
		nodeAffinitySchema,
	},
}

var configmapSchema = BlockSchema{
	Type:   "configmap",
	Labels: 1,
	Doc:    "Kubernetes ConfigMap",
	Attributes: []AttrSchema{
		{Name: "namespace", Doc: "Kubernetes namespace"},
		{Name: "data", Doc: "Key-value data (supports file() function)"},
	},
}

var secretBlockSchema = BlockSchema{
	Type:   "secret",
	Labels: 1,
	Doc:    "Kubernetes Secret",
	Attributes: []AttrSchema{
		{Name: "namespace", Doc: "Kubernetes namespace"},
		{Name: "type", Doc: "Secret type (default: Opaque)"},
		{Name: "data", Doc: "Key-value secret data"},
	},
}

var sealedSecretSchema = BlockSchema{
	Type:   "sealedsecret",
	Labels: 1,
	Doc:    "Bitnami SealedSecret (encrypted, safe to commit)",
	Attributes: []AttrSchema{
		{Name: "namespace", Doc: "Kubernetes namespace"},
		{Name: "type", Doc: "Secret type (default: Opaque)"},
		{Name: "data", Doc: "Encrypted key-value data"},
	},
}

var pvcSchema = BlockSchema{
	Type:   "persistentvolumeclaim",
	Labels: 1,
	Doc:    "Kubernetes PersistentVolumeClaim",
	Attributes: []AttrSchema{
		{Name: "namespace", Doc: "Kubernetes namespace"},
		{Name: "storage_class", Doc: "StorageClass name"},
		{Name: "access_modes", Doc: "Access modes (e.g. [\"ReadWriteOnce\"])"},
		{Name: "storage", Doc: "Storage size (e.g. \"10Gi\")", Required: true},
	},
}

var imagesSchema = BlockSchema{
	Type: "images",
	Doc:  "Image registry (name = \"registry/image:tag\" pairs)",
}

// blockSchemaMap provides quick lookup by block type name.
var blockSchemaMap map[string]*BlockSchema

func init() {
	blockSchemaMap = make(map[string]*BlockSchema)
	registerBlock(&deploymentSchema)
	registerBlock(&daemonsetSchema)
	registerBlock(&statefulsetSchema)
	registerBlock(&volumeClaimSchema)
	registerBlock(&tolerationSchema)
	registerBlock(&clusterRoleSchema)
	registerBlock(&clusterRoleBindingSchema)
	registerBlock(&crdSchema)
	registerBlock(&csiDriverSchema)
	registerBlock(&crdVersionSchema)
	registerBlock(&crdColumnSchema)
	registerBlock(&policyRuleSchema)
	registerBlock(&roleRefSchema)
	registerBlock(&subjectSchema)
	registerBlock(&cronjobSchema)
	registerBlock(&configmapSchema)
	registerBlock(&secretBlockSchema)
	registerBlock(&sealedSecretSchema)
	registerBlock(&pvcSchema)
	registerBlock(&imagesSchema)
	registerBlock(&containerSchema)
	registerBlock(&initContainerSchema)
	registerBlock(&sidecarSchema)
	registerBlock(&scaleSchema)
	registerBlock(&serviceSchema)
	registerBlock(&ingressSchema)
	registerBlock(&autoscaleSchema)
	registerBlock(&portSchema)
	registerBlock(&envBlockSchema)
	registerBlock(&envFromSchema)
	registerBlock(&resourcesSchema)
	registerBlock(&volumeSchema)
	registerBlock(&securityContextSchema)
	registerBlock(&probesSchema)
	registerBlock(&livenessProbeSchema)
	registerBlock(&readinessProbeSchema)
	registerBlock(&startupProbeSchema)
	registerBlock(&httpGetSchema)
	registerBlock(&lifecycleSchema)
	registerBlock(&preStopSchema)
	registerBlock(&postStartSchema)
}

func registerBlock(b *BlockSchema) {
	blockSchemaMap[b.Type] = b
}
