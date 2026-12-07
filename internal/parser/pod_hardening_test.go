package parser

import (
	"strings"
	"testing"
)

func TestParseNodeAffinityAutomountAndHardening(t *testing.T) {
	src := `
deployment "app" {
  automount_service_account_token = false

  node_affinity {
    key      = "gsid.nl/storage"
    operator = "DoesNotExist"
  }

  node_affinity {
    key      = "gsid.nl/tier"
    operator = "In"
    values   = ["fast", "medium"]
    weight   = 50
  }

  security_context {
    seccomp_profile = "RuntimeDefault"
  }

  container "app" {
    image = "app:1"

    security_context {
      allow_privilege_escalation = false
      drop_capabilities          = ["ALL"]
      add_capabilities           = ["NET_BIND_SERVICE"]
      seccomp_profile            = "localhost/profiles/app.json"
    }
  }
}
`
	result, diags := ParseBytes([]byte(src), "app.kdef", nil)
	if diags.HasErrors() {
		t.Fatalf("parse errors: %v", diags)
	}
	dep := result.Deployments[0]
	if dep.AutomountSAToken == nil || *dep.AutomountSAToken {
		t.Errorf("AutomountSAToken: got %v, want false", dep.AutomountSAToken)
	}
	if len(dep.NodeAffinity) != 2 {
		t.Fatalf("NodeAffinity: got %d, want 2", len(dep.NodeAffinity))
	}
	req, pref := dep.NodeAffinity[0], dep.NodeAffinity[1]
	if req.Key != "gsid.nl/storage" || req.Operator != "DoesNotExist" || req.Weight != 0 || len(req.Values) != 0 {
		t.Errorf("required expression: got %+v", req)
	}
	if pref.Key != "gsid.nl/tier" || pref.Operator != "In" || pref.Weight != 50 || strings.Join(pref.Values, ",") != "fast,medium" {
		t.Errorf("preferred expression: got %+v", pref)
	}
	if dep.SecurityContext.SeccompProfile != "RuntimeDefault" {
		t.Errorf("pod seccomp: got %q", dep.SecurityContext.SeccompProfile)
	}
	csc := dep.Containers[0].SecurityContext
	if csc.AllowPrivilegeEscalation == nil || *csc.AllowPrivilegeEscalation {
		t.Errorf("AllowPrivilegeEscalation: got %v, want false", csc.AllowPrivilegeEscalation)
	}
	if strings.Join(csc.DropCapabilities, ",") != "ALL" || strings.Join(csc.AddCapabilities, ",") != "NET_BIND_SERVICE" {
		t.Errorf("capabilities: drop %v add %v", csc.DropCapabilities, csc.AddCapabilities)
	}
	if csc.SeccompProfile != "localhost/profiles/app.json" {
		t.Errorf("container seccomp: got %q", csc.SeccompProfile)
	}
}

func TestParseNodeAffinityOnEveryWorkload(t *testing.T) {
	affinity := `
  automount_service_account_token = false
  node_affinity {
    key      = "gsid.nl/storage"
    operator = "DoesNotExist"
  }
`
	src := `
statefulset "db" {
  service_name = "db"
  container "db" { image = "db:1" }
` + affinity + `}

daemonset "agent" {
  container "agent" { image = "agent:1" }
` + affinity + `}

cronjob "job" {
  schedule = "* * * * *"
  image    = "job:1"
` + affinity + `}
`
	result, diags := ParseBytes([]byte(src), "all.kdef", nil)
	if diags.HasErrors() {
		t.Fatalf("parse errors: %v", diags)
	}
	if len(result.StatefulSets[0].NodeAffinity) != 1 || result.StatefulSets[0].AutomountSAToken == nil {
		t.Errorf("statefulset: %+v", result.StatefulSets[0])
	}
	if len(result.DaemonSets[0].NodeAffinity) != 1 || result.DaemonSets[0].AutomountSAToken == nil {
		t.Errorf("daemonset: %+v", result.DaemonSets[0])
	}
	if len(result.CronJobs[0].NodeAffinity) != 1 || result.CronJobs[0].AutomountSAToken == nil {
		t.Errorf("cronjob: %+v", result.CronJobs[0])
	}
}

func TestParseNodeAffinityAndHardeningInvalid(t *testing.T) {
	for name, tc := range map[string]struct{ pod, container, want string }{
		"unknown operator": {pod: `node_affinity {
    key      = "a"
    operator = "Equal"
    values   = ["b"]
  }`, want: "operator"},
		"In without values": {pod: `node_affinity {
    key      = "a"
    operator = "In"
  }`, want: "at least one value"},
		"Exists with values": {pod: `node_affinity {
    key      = "a"
    operator = "Exists"
    values   = ["b"]
  }`, want: "takes no values"},
		"Gt with text": {pod: `node_affinity {
    key      = "a"
    operator = "Gt"
    values   = ["many"]
  }`, want: "whole number"},
		"weight too high": {pod: `node_affinity {
    key      = "a"
    operator = "Exists"
    weight   = 101
  }`, want: "1 to 100"},
		"no key": {pod: `node_affinity {
    operator = "Exists"
  }`, want: "key"},
		"automount as text": {pod: `automount_service_account_token = "no"`, want: "true or false"},
		"seccomp unknown": {container: `security_context {
      seccomp_profile = "runtime/default"
    }`, want: "seccomp_profile"},
		"seccomp empty localhost": {container: `security_context {
      seccomp_profile = "localhost/"
    }`, want: "seccomp_profile"},
		"capabilities not a list": {container: `security_context {
      drop_capabilities = "ALL"
    }`, want: "list of strings"},
	} {
		t.Run(name, func(t *testing.T) {
			src := `
deployment "app" {
  ` + tc.pod + `
  container "app" {
    image = "app:1"
    ` + tc.container + `
  }
}
`
			_, diags := ParseBytes([]byte(src), "app.kdef", nil)
			if !diags.HasErrors() {
				t.Fatalf("want an error")
			}
			if !strings.Contains(diags.Error(), tc.want) {
				t.Errorf("error %q does not mention %q", diags.Error(), tc.want)
			}
		})
	}
}
