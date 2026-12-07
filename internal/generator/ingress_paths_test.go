package generator

import (
	"strings"
	"testing"

	"github.com/gsid-nl/kdef/internal/types"
)

func pathsIngress() types.IngressConfig {
	return types.IngressConfig{
		Name:        "app",
		Namespace:   "misiv",
		ServiceName: "web-svc",
		Port:        8080,
		Hosts:       []string{"app.example.com", "beta.example.com"},
		Paths: []types.IngressPathConfig{
			{Path: "/api", ServiceName: "api-svc"},
			{Path: "/api/live", ServiceName: "live-svc", Port: 9000},
		},
	}
}

func TestGenerateIngress_Paths(t *testing.T) {
	out, err := RenderYAML(GenerateStandaloneIngress(pathsIngress(), nil))
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	yaml := string(out)
	// Longest first, "/" last, the same for every host.
	want := `      paths:
      - backend:
          service:
            name: live-svc
            port:
              number: 9000
        path: /api/live
        pathType: Prefix
      - backend:
          service:
            name: api-svc
            port:
              number: 8080
        path: /api
        pathType: Prefix
      - backend:
          service:
            name: web-svc
            port:
              number: 8080
        path: /
        pathType: Prefix
`
	if strings.Count(yaml, want) != 2 {
		t.Errorf("want the three paths once per host:\n%s", yaml)
	}
}

func TestGenerateHTTPRoute_Paths(t *testing.T) {
	out, err := RenderYAML(GenerateStandaloneIngress(pathsIngress(), &types.IngressDefaults{Mode: "gateway", Gateway: "gw"}))
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	yaml := string(out)
	if !strings.Contains(yaml, "kind: HTTPRoute") {
		t.Fatalf("want an HTTPRoute:\n%s", yaml)
	}
	if strings.Count(yaml, "- backendRefs:") != 3 {
		t.Errorf("want one rule per path plus /:\n%s", yaml)
	}
	live := strings.Index(yaml, "value: /api/live")
	api := strings.Index(yaml, "value: /api\n")
	root := strings.Index(yaml, "value: /\n")
	if live < 0 || api < 0 || root < 0 || !(live < api && api < root) {
		t.Errorf("want /api/live, /api, / in that order:\n%s", yaml)
	}
	for _, want := range []string{"name: live-svc\n      port: 9000", "name: api-svc\n      port: 8080", "name: web-svc\n      port: 8080"} {
		if !strings.Contains(yaml, want) {
			t.Errorf("yaml missing %q:\n%s", want, yaml)
		}
	}
}

func TestGenerateDeploymentV2_IngressPathDefaultsToFirstPort(t *testing.T) {
	manifests := GenerateDeploymentV2(types.DeploymentConfig{
		Name: "web",
		Containers: []types.ContainerConfig{{
			Name:  "web",
			Image: "web:1",
			Ports: []types.PortConfig{{Number: 3000, Name: "http"}},
		}},
		Ingresses: []types.IngressConfig{{
			Host:  "web.example.com",
			Paths: []types.IngressPathConfig{{Path: "/api", ServiceName: "api-svc"}},
		}},
	}, nil)
	out, err := RenderYAML(manifests)
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	yaml := string(out)
	for _, want := range []string{
		"name: api-svc\n            port:\n              number: 3000\n        path: /api",
		"name: web\n            port:\n              number: 3000\n        path: /\n",
	} {
		if !strings.Contains(yaml, want) {
			t.Errorf("yaml missing %q:\n%s", want, yaml)
		}
	}
}
