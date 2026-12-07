package parser

import (
	"fmt"
	"math/big"
	"strconv"

	"github.com/hashicorp/hcl/v2"
	"github.com/zclconf/go-cty/cty"

	"github.com/gsid-nl/kdef/internal/types"
)

// parseTolerationBlock parses a single `toleration {}` block.
func parseTolerationBlock(block *hcl.Block, ctx *hcl.EvalContext) (types.TolerationConfig, hcl.Diagnostics) {
	t := types.TolerationConfig{}

	schema := &hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "key"},
			{Name: "operator"},
			{Name: "value"},
			{Name: "effect"},
			{Name: "toleration_seconds"},
		},
	}

	content, diags := block.Body.Content(schema)
	if diags.HasErrors() {
		return t, diags
	}

	if attr, ok := content.Attributes["key"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			t.Key = val.AsString()
		}
	}
	if attr, ok := content.Attributes["operator"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			t.Operator = val.AsString()
		}
	}
	if attr, ok := content.Attributes["value"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			t.Value = val.AsString()
		}
	}
	if attr, ok := content.Attributes["effect"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			t.Effect = val.AsString()
		}
	}
	if attr, ok := content.Attributes["toleration_seconds"]; ok {
		val, moreDiags := attr.Expr.Value(ctx)
		diags = append(diags, moreDiags...)
		if !moreDiags.HasErrors() {
			n, _ := val.AsBigFloat().Int64()
			t.TolerationSeconds = &n
		}
	}

	return t, diags
}

// parseNodeSelectorAttr parses a `node_selector = { ... }` attribute value into a map.
func parseNodeSelectorAttr(attr *hcl.Attribute, ctx *hcl.EvalContext) (map[string]string, hcl.Diagnostics) {
	val, diags := attr.Expr.Value(ctx)
	if diags.HasErrors() || !val.CanIterateElements() {
		return nil, diags
	}
	result := make(map[string]string)
	for it := val.ElementIterator(); it.Next(); {
		k, v := it.Element()
		result[k.AsString()] = v.AsString()
	}
	return result, diags
}

// hostPodAttrs returns the attribute schemas for the host namespace / DNS
// flags and the service account token, shared by every workload block that
// owns a pod spec.
func hostPodAttrs() []hcl.AttributeSchema {
	return []hcl.AttributeSchema{
		{Name: "host_network"},
		{Name: "host_pid"},
		{Name: "host_ipc"},
		{Name: "dns_policy"},
		{Name: "automount_service_account_token"},
	}
}

// parseHostPodAttrs reads the host-namespace / DNS flags and
// automount_service_account_token off a block's already-parsed content and
// writes them to the provided destinations.
func parseHostPodAttrs(
	content *hcl.BodyContent,
	ctx *hcl.EvalContext,
	hostNetwork, hostPID, hostIPC *bool,
	dnsPolicy *string,
	automountSAToken **bool,
) hcl.Diagnostics {
	var diags hcl.Diagnostics

	if attr, ok := content.Attributes["automount_service_account_token"]; ok {
		val, d := attr.Expr.Value(ctx)
		diags = append(diags, d...)
		if !d.HasErrors() {
			if val.Type() != cty.Bool || val.IsNull() {
				diags = append(diags, &hcl.Diagnostic{
					Severity: hcl.DiagError,
					Summary:  "invalid automount_service_account_token",
					Detail:   "automount_service_account_token must be true or false",
					Subject:  attr.Expr.Range().Ptr(),
				})
			} else {
				b := val.True()
				*automountSAToken = &b
			}
		}
	}

	boolField := func(name string, dest *bool) {
		attr, ok := content.Attributes[name]
		if !ok {
			return
		}
		val, d := attr.Expr.Value(ctx)
		diags = append(diags, d...)
		if !d.HasErrors() {
			*dest = val.True()
		}
	}
	boolField("host_network", hostNetwork)
	boolField("host_pid", hostPID)
	boolField("host_ipc", hostIPC)

	if attr, ok := content.Attributes["dns_policy"]; ok {
		val, d := attr.Expr.Value(ctx)
		diags = append(diags, d...)
		if !d.HasErrors() {
			*dnsPolicy = val.AsString()
		}
	}
	return diags
}

// nodeAffinityOperators are the operators a node selector requirement takes.
var nodeAffinityOperators = map[string]bool{
	"In": true, "NotIn": true, "Exists": true, "DoesNotExist": true, "Gt": true, "Lt": true,
}

// parseNodeAffinityBlock parses a single `node_affinity {}` block: one node
// label expression, required unless it has a weight.
func parseNodeAffinityBlock(block *hcl.Block, ctx *hcl.EvalContext) (types.NodeAffinityConfig, hcl.Diagnostics) {
	na := types.NodeAffinityConfig{}

	schema := &hcl.BodySchema{
		Attributes: []hcl.AttributeSchema{
			{Name: "key", Required: true},
			{Name: "operator", Required: true},
			{Name: "values"},
			{Name: "weight"},
		},
	}

	content, diags := block.Body.Content(schema)
	if diags.HasErrors() {
		return na, diags
	}

	invalid := func(attr *hcl.Attribute, detail string) {
		subject := block.DefRange.Ptr()
		if attr != nil {
			subject = attr.Expr.Range().Ptr()
		}
		diags = append(diags, &hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  "invalid node_affinity",
			Detail:   detail,
			Subject:  subject,
		})
	}

	stringAttr := func(name string) (string, bool) {
		attr := content.Attributes[name]
		val, d := attr.Expr.Value(ctx)
		diags = append(diags, d...)
		if d.HasErrors() {
			return "", false
		}
		if val.Type() != cty.String || val.IsNull() || val.AsString() == "" {
			invalid(attr, name+" must be a non-empty string")
			return "", false
		}
		return val.AsString(), true
	}

	key, okKey := stringAttr("key")
	op, okOp := stringAttr("operator")
	if !okKey || !okOp {
		return na, diags
	}
	na.Key = key
	if !nodeAffinityOperators[op] {
		invalid(content.Attributes["operator"], fmt.Sprintf("operator %q must be one of In, NotIn, Exists, DoesNotExist, Gt, Lt", op))
		return na, diags
	}
	na.Operator = op

	valuesAttr, hasValues := content.Attributes["values"]
	if hasValues {
		vals, d := parseStringListAttr(valuesAttr, ctx, "values")
		diags = append(diags, d...)
		if d.HasErrors() {
			return na, diags
		}
		na.Values = vals
	}
	switch op {
	case "In", "NotIn":
		if len(na.Values) == 0 {
			invalid(valuesAttr, fmt.Sprintf("operator %s needs at least one value in values", op))
		}
	case "Exists", "DoesNotExist":
		if hasValues {
			invalid(valuesAttr, fmt.Sprintf("operator %s takes no values", op))
		}
	case "Gt", "Lt":
		if len(na.Values) != 1 {
			invalid(valuesAttr, fmt.Sprintf("operator %s needs exactly one value, a whole number", op))
		} else if _, err := strconv.ParseInt(na.Values[0], 10, 64); err != nil {
			invalid(valuesAttr, fmt.Sprintf("operator %s needs a whole number, not %q", op, na.Values[0]))
		}
	}

	if attr, ok := content.Attributes["weight"]; ok {
		val, d := attr.Expr.Value(ctx)
		diags = append(diags, d...)
		if !d.HasErrors() {
			n, acc := int64(0), big.Below
			if val.Type() == cty.Number && !val.IsNull() {
				n, acc = val.AsBigFloat().Int64()
			}
			if acc != big.Exact || n < 1 || n > 100 {
				invalid(attr, "weight must be a whole number from 1 to 100; leave it out for a required expression")
			} else {
				na.Weight = int32(n)
			}
		}
	}

	return na, diags
}

// parseStringListAttr reads a list of strings, such as `["ALL"]`.
func parseStringListAttr(attr *hcl.Attribute, ctx *hcl.EvalContext, name string) ([]string, hcl.Diagnostics) {
	val, diags := attr.Expr.Value(ctx)
	if diags.HasErrors() {
		return nil, diags
	}
	notList := append(diags, &hcl.Diagnostic{
		Severity: hcl.DiagError,
		Summary:  "invalid " + name,
		Detail:   name + " must be a list of strings, e.g. [\"a\", \"b\"]",
		Subject:  attr.Expr.Range().Ptr(),
	})
	if val.IsNull() || !val.CanIterateElements() || val.Type().IsMapType() || val.Type().IsObjectType() {
		return nil, notList
	}
	var out []string
	for it := val.ElementIterator(); it.Next(); {
		_, v := it.Element()
		if v.Type() != cty.String || v.IsNull() || v.AsString() == "" {
			return nil, notList
		}
		out = append(out, v.AsString())
	}
	return out, diags
}
