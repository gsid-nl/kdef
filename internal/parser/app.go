package parser

import (
	"fmt"
	"math/big"
	"sort"
	"strconv"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/zclconf/go-cty/cty"

	"github.com/gsid-nl/kdef/internal/types"
)

// ParseFile parses a .kdef file containing app, worker, and/or cronjob blocks.
func ParseFile(filename string, ctx *hcl.EvalContext) (FileResult, hcl.Diagnostics) {
	parser := hclparse.NewParser()
	file, diags := parser.ParseHCLFile(filename)
	if diags.HasErrors() {
		return FileResult{}, diags
	}
	return parseFileBody(file.Body, ctx)
}

// ParseBytes parses blocks from raw bytes (for testing).
func ParseBytes(src []byte, filename string, ctx *hcl.EvalContext) (FileResult, hcl.Diagnostics) {
	parser := hclparse.NewParser()
	file, diags := parser.ParseHCL(src, filename)
	if diags.HasErrors() {
		return FileResult{}, diags
	}
	return parseFileBody(file.Body, ctx)
}

// FileResult holds all parsed blocks from a single file.
type FileResult struct {
	Deployments            []types.DeploymentConfig
	DaemonSets             []types.DaemonSetConfig
	StatefulSets           []types.StatefulSetConfig
	CronJobs               []types.CronJobConfig
	ConfigMaps             []types.ConfigMapConfig
	Ingresses              []types.IngressConfig
	Secrets                []types.SecretConfig
	SealedSecrets          []types.SealedSecretConfig
	PersistentVolumeClaims []types.PersistentVolumeClaimConfig
	ClusterRoles           []types.ClusterRoleConfig
	ClusterRoleBindings    []types.ClusterRoleBindingConfig
	CRDs                   []types.CRDConfig
	CSIDrivers             []types.CSIDriverConfig
}

func parseFileBody(body hcl.Body, ctx *hcl.EvalContext) (FileResult, hcl.Diagnostics) {
	var result FileResult

	// Pre-processing: extract and evaluate "for" blocks first
	remaining, forResults, diags := expandForBlocks(body, ctx)
	if diags.HasErrors() {
		return result, diags
	}
	for _, fr := range forResults {
		result.CronJobs = append(result.CronJobs, fr.CronJobs...)
		result.ConfigMaps = append(result.ConfigMaps, fr.ConfigMaps...)
		result.Ingresses = append(result.Ingresses, fr.Ingresses...)
		result.Deployments = append(result.Deployments, fr.Deployments...)
		result.DaemonSets = append(result.DaemonSets, fr.DaemonSets...)
		result.StatefulSets = append(result.StatefulSets, fr.StatefulSets...)
		result.Secrets = append(result.Secrets, fr.Secrets...)
		result.SealedSecrets = append(result.SealedSecrets, fr.SealedSecrets...)
		result.PersistentVolumeClaims = append(result.PersistentVolumeClaims, fr.PersistentVolumeClaims...)
		result.ClusterRoles = append(result.ClusterRoles, fr.ClusterRoles...)
		result.ClusterRoleBindings = append(result.ClusterRoleBindings, fr.ClusterRoleBindings...)
		result.CRDs = append(result.CRDs, fr.CRDs...)
		result.CSIDrivers = append(result.CSIDrivers, fr.CSIDrivers...)
	}

	// Pre-processing: extract and evaluate "if" blocks
	remaining, includedBodies, moreDiags := extractIfBlocks(remaining, ctx)
	diags = append(diags, moreDiags...)
	if moreDiags.HasErrors() {
		return result, diags
	}

	// Parse all bodies: the remaining top-level body + any included if-block bodies
	bodies := append([]hcl.Body{remaining}, includedBodies...)

	for _, b := range bodies {
		moreDiags := parseBlocksFromBody(b, ctx, &result)
		diags = append(diags, moreDiags...)
	}

	return result, diags
}

var topLevelSchema = &hcl.BodySchema{
	Blocks: []hcl.BlockHeaderSchema{
		{Type: "deployment", LabelNames: []string{"name"}},
		{Type: "daemonset", LabelNames: []string{"name"}},
		{Type: "statefulset", LabelNames: []string{"name"}},
		{Type: "cronjob", LabelNames: []string{"name"}},
		{Type: "configmap", LabelNames: []string{"name"}},
		{Type: "ingress", LabelNames: []string{"name"}},
		{Type: "secret", LabelNames: []string{"name"}},
		{Type: "sealedsecret", LabelNames: []string{"name"}},
		{Type: "persistentvolumeclaim", LabelNames: []string{"name"}},
		{Type: "clusterrole", LabelNames: []string{"name"}},
		{Type: "clusterrolebinding", LabelNames: []string{"name"}},
		{Type: "crd", LabelNames: []string{"name"}},
		{Type: "csidriver", LabelNames: []string{"name"}},
		{Type: "images"},
	},
}

func parseBlocksFromBody(body hcl.Body, ctx *hcl.EvalContext, result *FileResult) hcl.Diagnostics {
	content, diags := body.Content(topLevelSchema)
	if diags.HasErrors() {
		return diags
	}

	for _, block := range content.Blocks {
		switch block.Type {
		case "deployment":
			dep, moreDiags := parseDeploymentBlock(block, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				result.Deployments = append(result.Deployments, dep)
			}
		case "daemonset":
			ds, moreDiags := parseDaemonSetBlock(block, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				result.DaemonSets = append(result.DaemonSets, ds)
			}
		case "statefulset":
			sts, moreDiags := parseStatefulSetBlock(block, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				result.StatefulSets = append(result.StatefulSets, sts)
			}
		case "cronjob":
			cj, moreDiags := parseCronJobBlock(block, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				result.CronJobs = append(result.CronJobs, cj)
			}
		case "configmap":
			cm, moreDiags := parseConfigMapBlock(block, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				result.ConfigMaps = append(result.ConfigMaps, cm)
			}
		case "ingress":
			ing, moreDiags := parseStandaloneIngressBlock(block, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				result.Ingresses = append(result.Ingresses, ing)
			}
		case "secret":
			s, moreDiags := parseSecretBlock(block, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				result.Secrets = append(result.Secrets, s)
			}
		case "sealedsecret":
			ss, moreDiags := parseSealedSecretBlock(block, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				result.SealedSecrets = append(result.SealedSecrets, ss)
			}
		case "persistentvolumeclaim":
			pvc, moreDiags := parsePersistentVolumeClaimBlock(block, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				result.PersistentVolumeClaims = append(result.PersistentVolumeClaims, pvc)
			}
		case "clusterrole":
			cr, moreDiags := parseClusterRoleBlock(block, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				result.ClusterRoles = append(result.ClusterRoles, cr)
			}
		case "clusterrolebinding":
			crb, moreDiags := parseClusterRoleBindingBlock(block, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				result.ClusterRoleBindings = append(result.ClusterRoleBindings, crb)
			}
		case "crd":
			crd, moreDiags := parseCRDBlock(block, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				result.CRDs = append(result.CRDs, crd)
			}
		case "csidriver":
			d, moreDiags := parseCSIDriverBlock(block, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				result.CSIDrivers = append(result.CSIDrivers, d)
			}
		}
	}

	return diags
}

// --- Shared parsing functions used by deployment, cronjob, etc. ---

func parsePortBlock(block *hcl.Block, ctx *hcl.EvalContext) (types.PortConfig, hcl.Diagnostics) {
	port := types.PortConfig{
		Name: block.Labels[1],
	}

	// Parse port number from label
	num, err := strconv.Atoi(block.Labels[0])
	if err != nil {
		return port, hcl.Diagnostics{{
			Severity: hcl.DiagError,
			Summary:  "Invalid port number",
			Detail:   fmt.Sprintf("Port number %q is not a valid integer", block.Labels[0]),
			Subject:  block.DefRange.Ptr(),
		}}
	}
	port.Number = int32(num)

	schema := &hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "health"},
			{Name: "ready"},
			{Name: "tcp_health"},
			{Name: "tcp_ready"},
			{Name: "initial_delay"},
			{Name: "period"},
			{Name: "timeout"},
			{Name: "failures"},
			{Name: "successes"},
		},
	}

	content, diags := block.Body.Content(schema)
	if diags.HasErrors() {
		return port, diags
	}

	if attr, ok := content.Attributes["tcp_health"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			port.TCPHealth = val.True()
		}
	}

	if attr, ok := content.Attributes["tcp_ready"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			port.TCPReady = val.True()
		}
	}

	if attr, ok := content.Attributes["health"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			port.Health = val.AsString()
		}
	}

	if attr, ok := content.Attributes["ready"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			port.Ready = val.AsString()
		}
	}

	// Probe tuning
	for _, field := range []struct {
		name string
		dest **int32
	}{
		{"initial_delay", &port.InitialDelay},
		{"period", &port.Period},
		{"timeout", &port.Timeout},
		{"failures", &port.Failures},
		{"successes", &port.Successes},
	} {
		if attr, ok := content.Attributes[field.name]; ok {
			val, moreDiags := attr.Expr.Value(ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				n, _ := val.AsBigFloat().Int64()
				v := int32(n)
				*field.dest = &v
			}
		}
	}

	return port, diags
}

// parseIngressBlock parses an ingress block nested inside a workload.
func parseIngressBlock(block *hcl.Block, ctx *hcl.EvalContext) (types.IngressConfig, hcl.Diagnostics) {
	return parseIngressBody(block, ctx, false)
}

// parseStandaloneIngressBlock parses a top-level `ingress "name" {}` block.
// The block label is the Ingress resource name, and the block carries its own
// namespace since there is no enclosing workload to inherit one from.
func parseStandaloneIngressBlock(block *hcl.Block, ctx *hcl.EvalContext) (types.IngressConfig, hcl.Diagnostics) {
	return parseIngressBody(block, ctx, true)
}

func parseIngressBody(block *hcl.Block, ctx *hcl.EvalContext, standalone bool) (types.IngressConfig, hcl.Diagnostics) {
	ingress := types.IngressConfig{}

	schema := &hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "host"},
			{Name: "hosts"},
			{Name: "name"},
			{Name: "service_name"},
			{Name: "port"},
			{Name: "tls"},
			{Name: "tls_secret"},
			{Name: "issuer"},
			{Name: "class"},
			{Name: "annotations"},
		},
		Blocks: []hcl.BlockHeaderSchema{
			{Type: "path", LabelNames: []string{"path"}},
		},
	}
	if standalone {
		schema.Attributes = append(schema.Attributes, hcl.AttributeSchema{Name: "namespace"})
	}

	content, diags := block.Body.Content(schema)
	if diags.HasErrors() {
		return ingress, diags
	}

	if standalone {
		// The label seeds the name; an explicit `name` wins, matching how
		// deployment and friends behave. HCL forbids interpolation in block
		// labels, so `name` is the only way to derive a name inside a `for`.
		ingress.Name = block.Labels[0]
		if attr, ok := content.Attributes["name"]; ok {
			val, moreDiags := attr.Expr.Value(ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				ingress.Name = val.AsString()
			}
		}

		if attr, ok := content.Attributes["namespace"]; ok {
			val, moreDiags := attr.Expr.Value(ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				ingress.Namespace = val.AsString()
			}
		}

		// A standalone ingress has no workload to borrow a backend from, so
		// both halves of the backend reference must be spelled out. Without
		// this the generator would silently emit a :80 backend.
		if _, ok := content.Attributes["service_name"]; !ok {
			diags = append(diags, &hcl.Diagnostic{
				Severity: hcl.DiagError,
				Summary:  "Missing required attribute",
				Detail:   fmt.Sprintf("Top-level ingress %q must set `service_name`: there is no enclosing workload to default the backend service to.", ingress.Name),
				Subject:  block.DefRange.Ptr(),
			})
		}
		if _, ok := content.Attributes["port"]; !ok {
			diags = append(diags, &hcl.Diagnostic{
				Severity: hcl.DiagError,
				Summary:  "Missing required attribute",
				Detail:   fmt.Sprintf("Top-level ingress %q must set `port`: there is no enclosing workload to default the backend port to.", ingress.Name),
				Subject:  block.DefRange.Ptr(),
			})
		}
	} else if attr, ok := content.Attributes["name"]; ok {
		// Ingress resource name (optional, defaults to app name)
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			ingress.Name = val.AsString()
		}
	}

	// Service name (optional, defaults to app name)
	if attr, ok := content.Attributes["service_name"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			ingress.ServiceName = val.AsString()
		}
	}

	// Backend port (optional, defaults to first app port)
	if attr, ok := content.Attributes["port"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			n, _ := val.AsBigFloat().Int64()
			ingress.Port = int32(n)
		}
	}

	// Single host
	if attr, ok := content.Attributes["host"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			ingress.Host = val.AsString()
		}
	}

	// Multiple hosts
	if attr, ok := content.Attributes["hosts"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() && val.CanIterateElements() {
			for it := val.ElementIterator(); it.Next(); {
				_, v := it.Element()
				ingress.Hosts = append(ingress.Hosts, v.AsString())
			}
		}
	}

	if attr, ok := content.Attributes["tls"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			ingress.TLS = val.True()
		}
	}

	if attr, ok := content.Attributes["tls_secret"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			ingress.TLSSecret = val.AsString()
		}
	}

	if attr, ok := content.Attributes["issuer"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			ingress.Issuer = val.AsString()
		}
	}

	if attr, ok := content.Attributes["class"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			ingress.Class = val.AsString()
		}
	}

	// Annotations as a map, supports nested grouping:
	//   annotations = { "nginx.ingress.kubernetes.io" = { "enable-cors" = "true" } }
	// flattens to: "nginx.ingress.kubernetes.io/enable-cors" = "true"
	if attr, ok := content.Attributes["annotations"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() && val.CanIterateElements() {
			ingress.Annotations = flattenAnnotations("", val)
		}
	}

	seen := make(map[string]bool)
	for _, b := range content.Blocks {
		if b.Type != "path" {
			continue
		}
		p, moreDiags := parseIngressPathBlock(b, ctx)
		diags = append(diags, moreDiags...)
		if moreDiags.HasErrors() {
			continue
		}
		// Prefix matching ignores a trailing slash, so /api and /api/ are one path.
		key := strings.TrimRight(p.Path, "/")
		if seen[key] {
			diags = append(diags, &hcl.Diagnostic{
				Severity: hcl.DiagError,
				Summary:  "Duplicate ingress path",
				Detail:   fmt.Sprintf("path %q is already routed in this ingress block.", p.Path),
				Subject:  b.LabelRanges[0].Ptr(),
			})
			continue
		}
		seen[key] = true
		ingress.Paths = append(ingress.Paths, p)
	}

	return ingress, diags
}

// parseIngressPathBlock parses `path "/api" { service_name = "api"  port = 8080 }`.
func parseIngressPathBlock(block *hcl.Block, ctx *hcl.EvalContext) (types.IngressPathConfig, hcl.Diagnostics) {
	p := types.IngressPathConfig{Path: block.Labels[0]}

	schema := &hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "service_name"},
			{Name: "port"},
		},
	}
	content, diags := block.Body.Content(schema)
	if diags.HasErrors() {
		return p, diags
	}

	invalid := func(detail string) {
		diags = append(diags, &hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  "Invalid ingress path",
			Detail:   detail,
			Subject:  block.LabelRanges[0].Ptr(),
		})
	}
	switch {
	case !strings.HasPrefix(p.Path, "/"):
		invalid(fmt.Sprintf("path %q must start with /.", p.Path))
	case strings.TrimRight(p.Path, "/") == "":
		invalid("path \"/\" goes to the ingress block's own service_name and port; a path block is for anything below it.")
	case strings.ContainsAny(p.Path, " \t?#"):
		invalid(fmt.Sprintf("path %q may not contain spaces, ? or #.", p.Path))
	}

	if attr, ok := content.Attributes["service_name"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			if val.Type() != cty.String || val.IsNull() || val.AsString() == "" {
				diags = append(diags, &hcl.Diagnostic{
					Severity: hcl.DiagError,
					Summary:  "Invalid ingress path",
					Detail:   "service_name must be a non-empty string.",
					Subject:  attr.Expr.Range().Ptr(),
				})
			} else {
				p.ServiceName = val.AsString()
			}
		}
	}

	if attr, ok := content.Attributes["port"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			n, acc := int64(0), big.Below
			if val.Type() == cty.Number && !val.IsNull() {
				n, acc = val.AsBigFloat().Int64()
			}
			if acc != big.Exact || n < 1 || n > 65535 {
				diags = append(diags, &hcl.Diagnostic{
					Severity: hcl.DiagError,
					Summary:  "Invalid ingress path",
					Detail:   "port must be a whole number from 1 to 65535.",
					Subject:  attr.Expr.Range().Ptr(),
				})
			} else {
				p.Port = int32(n)
			}
		}
	}

	return p, diags
}

// flattenAnnotations recursively flattens nested annotation maps.
// { "nginx.ingress.kubernetes.io" = { "enable-cors" = "true" } }
// becomes: { "nginx.ingress.kubernetes.io/enable-cors" = "true" }
func flattenAnnotations(prefix string, val cty.Value) map[string]string {
	result := make(map[string]string)

	for it := val.ElementIterator(); it.Next(); {
		k, v := it.Element()
		key := k.AsString()
		if prefix != "" {
			key = prefix + "/" + key
		}

		if v.Type().IsObjectType() || v.Type().IsMapType() {
			for fk, fv := range flattenAnnotations(key, v) {
				result[fk] = fv
			}
		} else {
			result[key] = v.AsString()
		}
	}

	return result
}

func parseResourcesBlock(block *hcl.Block, ctx *hcl.EvalContext) (types.ResourcesConfig, hcl.Diagnostics) {
	res := types.ResourcesConfig{}

	schema := &hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "cpu"},
			{Name: "memory"},
			{Name: "ephemeral_storage"},
			{Name: "devices"},
		},
	}

	content, diags := block.Body.Content(schema)
	if diags.HasErrors() {
		return res, diags
	}

	if attr, ok := content.Attributes["cpu"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			req, lim := parseResourceRange(val.AsString())
			res.CPURequest = req
			res.CPULimit = lim
		}
	}

	if attr, ok := content.Attributes["memory"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			req, lim := parseResourceRange(val.AsString())
			res.MemoryRequest = req
			res.MemoryLimit = lim
		}
	}

	if attr, ok := content.Attributes["ephemeral_storage"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			req, lim := parseResourceRange(val.AsString())
			res.EphemeralStorageRequest = req
			res.EphemeralStorageLimit = lim
		}
	}

	if attr, ok := content.Attributes["devices"]; ok {
		devices, moreDiags := parseDevices(attr, ctx)
		diags = append(diags, moreDiags...)
		res.Devices = devices
	}

	return res, diags
}

// parseDevices reads `devices = { "devic.es/dri" = 1 }`: extended resource
// names (always with a domain, so never cpu or memory) and a whole number > 0.
func parseDevices(attr *hcl.Attribute, ctx *hcl.EvalContext) (map[string]int64, hcl.Diagnostics) {
	val, diags := attr.Expr.Value(ctx)
	if diags.HasErrors() {
		return nil, diags
	}
	invalid := func(detail string) hcl.Diagnostics {
		return append(diags, &hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  "invalid devices",
			Detail:   detail,
			Subject:  attr.Expr.Range().Ptr(),
		})
	}
	if !val.Type().IsObjectType() && !val.Type().IsMapType() {
		return nil, invalid(`devices must be a map of extended resource names to counts, e.g. { "devic.es/dri" = 1 }`)
	}
	devices := make(map[string]int64)
	for it := val.ElementIterator(); it.Next(); {
		k, v := it.Element()
		name := k.AsString()
		if !strings.Contains(name, "/") {
			return nil, invalid(fmt.Sprintf("device %q must be an extended resource with a domain, such as \"devic.es/dri\"", name))
		}
		if v.Type() != cty.Number {
			return nil, invalid(fmt.Sprintf("device %q must have a whole number > 0", name))
		}
		n, acc := v.AsBigFloat().Int64()
		if acc != big.Exact || n < 1 {
			return nil, invalid(fmt.Sprintf("device %q must have a whole number > 0", name))
		}
		devices[name] = n
	}
	return devices, diags
}

// validSeccompProfile accepts the seccomp profile types Kubernetes knows:
// RuntimeDefault, Unconfined, or localhost/<path> for a profile on the node.
func validSeccompProfile(p string) bool {
	switch p {
	case "RuntimeDefault", "Unconfined":
		return true
	}
	return strings.HasPrefix(p, "localhost/") && len(p) > len("localhost/")
}

// parseResourceRange splits "200m..1000m" into request and limit.
// If no ".." is present, uses the value for both.
func parseResourceRange(s string) (request, limit string) {
	parts := strings.SplitN(s, "..", 2)
	if len(parts) == 2 {
		return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
	}
	return s, s
}

func parseEnvBlock(block *hcl.Block, ctx *hcl.EvalContext) ([]types.EnvEntry, hcl.Diagnostics) {
	attrs, diags := block.Body.JustAttributes()
	if diags.HasErrors() {
		return nil, diags
	}

	// Collect keys and sort for deterministic output
	var keys []string
	for name := range attrs {
		keys = append(keys, name)
	}
	sort.Strings(keys)

	var entries []types.EnvEntry
	for _, name := range keys {
		attr := attrs[name]
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if moreDiags.HasErrors() {
			continue
		}

		entry := types.EnvEntry{Name: name}

		// Check if this is a secret reference (cty object with __secret_name)
		if val.Type().IsObjectType() && val.Type().HasAttribute("__secret_name") {
			entry.SecretName = val.GetAttr("__secret_name").AsString()
			entry.SecretKey = val.GetAttr("__secret_key").AsString()
		} else if val.Type().IsObjectType() && val.Type().HasAttribute("__configmap_name") {
			entry.ConfigMapName = val.GetAttr("__configmap_name").AsString()
			entry.ConfigMapKey = val.GetAttr("__configmap_key").AsString()
		} else if val.Type().IsObjectType() && val.Type().HasAttribute("__field_path") {
			entry.FieldPath = val.GetAttr("__field_path").AsString()
		} else if val.Type() == cty.String {
			entry.Value = val.AsString()
		} else {
			entry.Value = fmt.Sprintf("%v", val.GoString())
		}

		entries = append(entries, entry)
	}

	return entries, diags
}

func parseVolumeBlock(block *hcl.Block, ctx *hcl.EvalContext) (types.VolumeConfig, hcl.Diagnostics) {
	vol := types.VolumeConfig{
		Name: block.Labels[0],
	}

	schema := &hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "mount_path", Required: true},
			{Name: "sub_path"},
			{Name: "read_only"},
			{Name: "secret"},
			{Name: "config_map"},
			{Name: "empty_dir"},
			{Name: "size_limit"},
			{Name: "pvc"},
			{Name: "host_path"},
			{Name: "host_path_type"},
			{Name: "csi_driver"},
			{Name: "csi_attributes"},
			{Name: "csi_secret"},
			{Name: "mount_propagation"},
		},
	}

	content, diags := block.Body.Content(schema)
	if diags.HasErrors() {
		return vol, diags
	}

	mountVal, moreDiags := content.Attributes["mount_path"].Expr.Value(ctx)
	diags = append(diags, moreDiags...)
	if !moreDiags.HasErrors() {
		vol.MountPath = mountVal.AsString()
	}

	if attr, ok := content.Attributes["sub_path"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			vol.SubPath = val.AsString()
		}
	}

	if attr, ok := content.Attributes["read_only"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			vol.ReadOnly = val.True()
		}
	}

	if attr, ok := content.Attributes["secret"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			vol.Secret = val.AsString()
		}
	}

	if attr, ok := content.Attributes["config_map"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			vol.ConfigMap = val.AsString()
		}
	}

	if attr, ok := content.Attributes["empty_dir"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			vol.EmptyDir = val.True()
		}
	}

	if attr, ok := content.Attributes["size_limit"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			vol.EmptyDirSize = val.AsString()
		}
	}

	if attr, ok := content.Attributes["pvc"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			vol.PVC = val.AsString()
		}
	}

	if attr, ok := content.Attributes["host_path"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			vol.HostPath = val.AsString()
		}
	}

	if attr, ok := content.Attributes["host_path_type"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			vol.HostPathType = val.AsString()
		}
	}

	for name, dest := range map[string]*string{"csi_driver": &vol.CSIDriver, "csi_secret": &vol.CSISecret} {
		if attr, ok := content.Attributes[name]; ok {
			val, moreDiags := attr.Expr.Value(ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				*dest = val.AsString()
			}
		}
	}

	if attr, ok := content.Attributes["csi_attributes"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() && val.CanIterateElements() {
			vol.CSIAttributes = make(map[string]string)
			for it := val.ElementIterator(); it.Next(); {
				k, v := it.Element()
				vol.CSIAttributes[k.AsString()] = v.AsString()
			}
		}
	}
	if (vol.CSIAttributes != nil || vol.CSISecret != "") && vol.CSIDriver == "" {
		diags = append(diags, &hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  "csi_driver required",
			Detail:   fmt.Sprintf("volume %q sets csi_attributes or csi_secret without csi_driver", vol.Name),
			Subject:  block.DefRange.Ptr(),
		})
	}

	if attr, ok := content.Attributes["mount_propagation"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			vol.MountPropagation = val.AsString()
			switch vol.MountPropagation {
			case "None", "HostToContainer", "Bidirectional":
			default:
				diags = append(diags, &hcl.Diagnostic{
					Severity: hcl.DiagError,
					Summary:  "Invalid mount_propagation",
					Detail:   fmt.Sprintf("mount_propagation %q must be \"None\", \"HostToContainer\" or \"Bidirectional\"", vol.MountPropagation),
					Subject:  attr.Range.Ptr(),
				})
			}
		}
	}

	return vol, diags
}

func parseEnvFromBlock(block *hcl.Block, ctx *hcl.EvalContext) (types.EnvFromEntry, hcl.Diagnostics) {
	ef := types.EnvFromEntry{}

	schema := &hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "config_map"},
			{Name: "secret"},
			{Name: "prefix"},
		},
	}

	content, diags := block.Body.Content(schema)
	if diags.HasErrors() {
		return ef, diags
	}

	if attr, ok := content.Attributes["config_map"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			ef.ConfigMap = val.AsString()
		}
	}

	if attr, ok := content.Attributes["secret"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			ef.Secret = val.AsString()
		}
	}

	if attr, ok := content.Attributes["prefix"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			ef.Prefix = val.AsString()
		}
	}

	return ef, diags
}

func parseSecurityContextBlock(block *hcl.Block, ctx *hcl.EvalContext) (types.SecurityContextConfig, hcl.Diagnostics) {
	sc := types.SecurityContextConfig{}

	schema := &hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "run_as_user"},
			{Name: "run_as_group"},
			{Name: "run_as_non_root"},
			{Name: "read_only_root"},
			{Name: "fs_group"},
			{Name: "supplemental_groups"},
			{Name: "seccomp_profile"},
			{Name: "privileged"},
			{Name: "allow_privilege_escalation"},
			{Name: "add_capabilities"},
			{Name: "drop_capabilities"},
		},
	}

	content, diags := block.Body.Content(schema)
	if diags.HasErrors() {
		return sc, diags
	}

	if attr, ok := content.Attributes["privileged"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			b := val.True()
			sc.Privileged = &b
		}
	}

	if attr, ok := content.Attributes["allow_privilege_escalation"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			b := val.True()
			sc.AllowPrivilegeEscalation = &b
		}
	}

	if attr, ok := content.Attributes["seccomp_profile"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			profile := ""
			if val.Type() == cty.String && !val.IsNull() {
				profile = val.AsString()
			}
			if !validSeccompProfile(profile) {
				diags = append(diags, &hcl.Diagnostic{
					Severity: hcl.DiagError,
					Summary:  "invalid seccomp_profile",
					Detail:   `seccomp_profile must be "RuntimeDefault", "Unconfined" or "localhost/<path>" (a profile in the kubelet's seccomp directory)`,
					Subject:  attr.Expr.Range().Ptr(),
				})
			} else {
				sc.SeccompProfile = profile
			}
		}
	}

	for name, dest := range map[string]*[]string{
		"add_capabilities":  &sc.AddCapabilities,
		"drop_capabilities": &sc.DropCapabilities,
	} {
		if attr, ok := content.Attributes[name]; ok {
			caps, moreDiags := parseStringListAttr(attr, ctx, name)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				*dest = caps
			}
		}
	}

	if attr, ok := content.Attributes["run_as_user"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			n, _ := val.AsBigFloat().Int64()
			sc.RunAsUser = &n
		}
	}

	if attr, ok := content.Attributes["run_as_group"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			n, _ := val.AsBigFloat().Int64()
			sc.RunAsGroup = &n
		}
	}

	if attr, ok := content.Attributes["run_as_non_root"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			b := val.True()
			sc.RunAsNonRoot = &b
		}
	}

	if attr, ok := content.Attributes["read_only_root"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			b := val.True()
			sc.ReadOnlyRoot = &b
		}
	}

	if attr, ok := content.Attributes["fs_group"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			n, _ := val.AsBigFloat().Int64()
			sc.FSGroup = &n
		}
	}

	if attr, ok := content.Attributes["supplemental_groups"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			if !val.CanIterateElements() || val.Type().IsMapType() || val.Type().IsObjectType() {
				diags = append(diags, &hcl.Diagnostic{
					Severity: hcl.DiagError,
					Summary:  "invalid supplemental_groups",
					Detail:   "supplemental_groups must be a list of group IDs, e.g. [992]",
					Subject:  attr.Expr.Range().Ptr(),
				})
			} else {
				for it := val.ElementIterator(); it.Next(); {
					_, v := it.Element()
					n, acc := int64(-1), big.Exact
					if v.Type() == cty.Number {
						n, acc = v.AsBigFloat().Int64()
					}
					if acc != big.Exact || n < 0 {
						diags = append(diags, &hcl.Diagnostic{
							Severity: hcl.DiagError,
							Summary:  "invalid supplemental_groups",
							Detail:   "every group ID in supplemental_groups must be a whole number >= 0",
							Subject:  attr.Expr.Range().Ptr(),
						})
						break
					}
					sc.SupplementalGroups = append(sc.SupplementalGroups, n)
				}
			}
		}
	}

	return sc, diags
}

func parseAutoscaleBlock(block *hcl.Block, ctx *hcl.EvalContext) (types.AutoscaleConfig, hcl.Diagnostics) {
	as := types.AutoscaleConfig{}

	schema := &hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "min", Required: true},
			{Name: "max", Required: true},
			{Name: "cpu"},
			{Name: "memory"},
		},
	}

	content, diags := block.Body.Content(schema)
	if diags.HasErrors() {
		return as, diags
	}

	minVal, moreDiags := content.Attributes["min"].Expr.Value(ctx)
	diags = append(diags, moreDiags...)
	if !moreDiags.HasErrors() {
		n, _ := minVal.AsBigFloat().Int64()
		as.Min = int32(n)
	}

	maxVal, moreDiags := content.Attributes["max"].Expr.Value(ctx)
	diags = append(diags, moreDiags...)
	if !moreDiags.HasErrors() {
		n, _ := maxVal.AsBigFloat().Int64()
		as.Max = int32(n)
	}

	if attr, ok := content.Attributes["cpu"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			n, _ := val.AsBigFloat().Int64()
			v := int32(n)
			as.CPUPercent = &v
		}
	}

	if attr, ok := content.Attributes["memory"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			n, _ := val.AsBigFloat().Int64()
			v := int32(n)
			as.MemPercent = &v
		}
	}

	return as, diags
}

func parseInitContainerBlock(block *hcl.Block, ctx *hcl.EvalContext) (types.InitContainerConfig, hcl.Diagnostics) {
	ic := types.InitContainerConfig{
		Name: block.Labels[0],
	}

	schema := &hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "image", Required: true},
			{Name: "image_pull_policy"},
			{Name: "command"},
			{Name: "args"},
			{Name: "volumes"},
		},
		Blocks: []hcl.BlockHeaderSchema{
			{Type: "env"},
			{Type: "env_from"},
			{Type: "security_context"},
		},
	}

	content, diags := block.Body.Content(schema)
	if diags.HasErrors() {
		return ic, diags
	}

	imageVal, moreDiags := content.Attributes["image"].Expr.Value(ctx)
	diags = append(diags, moreDiags...)
	if !moreDiags.HasErrors() {
		ic.Image = imageVal.AsString()
	}

	if attr, ok := content.Attributes["image_pull_policy"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			ic.ImagePullPolicy = val.AsString()
			if d := validateImagePullPolicy(ic.ImagePullPolicy, attr); d != nil {
				diags = append(diags, d)
			}
		}
	}

	if attr, ok := content.Attributes["command"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			for it := val.ElementIterator(); it.Next(); {
				_, v := it.Element()
				ic.Command = append(ic.Command, v.AsString())
			}
		}
	}

	if attr, ok := content.Attributes["args"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			for it := val.ElementIterator(); it.Next(); {
				_, v := it.Element()
				ic.Args = append(ic.Args, v.AsString())
			}
		}
	}

	if attr, ok := content.Attributes["volumes"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			for it := val.ElementIterator(); it.Next(); {
				_, v := it.Element()
				ic.VolumeMounts = append(ic.VolumeMounts, v.AsString())
			}
		}
	}

	for _, b := range content.Blocks {
		switch b.Type {
		case "env":
			entries, moreDiags := parseEnvBlock(b, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				ic.Env = entries
			}
		case "env_from":
			ef, moreDiags := parseEnvFromBlock(b, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				ic.EnvFrom = append(ic.EnvFrom, ef)
			}
		case "security_context":
			sc, moreDiags := parseSecurityContextBlock(b, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				ic.SecurityContext = &sc
			}
		}
	}

	return ic, diags
}

func parseSidecarBlock(block *hcl.Block, ctx *hcl.EvalContext) (types.SidecarConfig, hcl.Diagnostics) {
	sc := types.SidecarConfig{
		Name: block.Labels[0],
	}

	schema := &hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "image", Required: true},
			{Name: "command"},
		},
		Blocks: []hcl.BlockHeaderSchema{
			{Type: "port", LabelNames: []string{"number", "name"}},
			{Type: "env"},
			{Type: "env_from"},
			{Type: "resources"},
			{Type: "volume", LabelNames: []string{"name"}},
			{Type: "security_context"},
		},
	}

	content, diags := block.Body.Content(schema)
	if diags.HasErrors() {
		return sc, diags
	}

	imageVal, moreDiags := content.Attributes["image"].Expr.Value(ctx)
	diags = append(diags, moreDiags...)
	if !moreDiags.HasErrors() {
		sc.Image = imageVal.AsString()
	}

	if attr, ok := content.Attributes["command"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			for it := val.ElementIterator(); it.Next(); {
				_, v := it.Element()
				sc.Command = append(sc.Command, v.AsString())
			}
		}
	}

	for _, b := range content.Blocks {
		switch b.Type {
		case "port":
			port, moreDiags := parsePortBlock(b, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				sc.Ports = append(sc.Ports, port)
			}
		case "env":
			entries, moreDiags := parseEnvBlock(b, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				sc.Env = entries
			}
		case "env_from":
			ef, moreDiags := parseEnvFromBlock(b, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				sc.EnvFrom = append(sc.EnvFrom, ef)
			}
		case "resources":
			res, moreDiags := parseResourcesBlock(b, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				sc.Resources = &res
			}
		case "volume":
			vol, moreDiags := parseVolumeBlock(b, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				sc.Volumes = append(sc.Volumes, vol)
			}
		case "security_context":
			secCtx, moreDiags := parseSecurityContextBlock(b, ctx)
			diags = append(diags, moreDiags...)
			if !moreDiags.HasErrors() {
				sc.SecurityContext = &secCtx
			}
		}
	}

	return sc, diags
}
