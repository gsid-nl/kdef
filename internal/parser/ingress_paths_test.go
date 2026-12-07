package parser

import (
	"strings"
	"testing"
)

func TestParseIngressPaths(t *testing.T) {
	src := `
deployment "web" {
  container "web" {
    image = "web:1"
    port "8080" "http" {}
  }

  ingress {
    host = "app.example.com"

    path "/api" {
      service_name = "api-svc"
      port         = 8081
    }

    path "/live" {
      service_name = "live-svc"
    }
  }
}

ingress "standalone" {
  service_name = "web-svc"
  port         = 80
  host         = "example.com"

  path "/api/" {
    port = 9000
  }
}
`
	result, diags := ParseBytes([]byte(src), "web.kdef", nil)
	if diags.HasErrors() {
		t.Fatalf("parse errors: %v", diags)
	}
	paths := result.Deployments[0].Ingresses[0].Paths
	if len(paths) != 2 {
		t.Fatalf("nested paths: got %d, want 2", len(paths))
	}
	if paths[0].Path != "/api" || paths[0].ServiceName != "api-svc" || paths[0].Port != 8081 {
		t.Errorf("first path: got %+v", paths[0])
	}
	if paths[1].Path != "/live" || paths[1].ServiceName != "live-svc" || paths[1].Port != 0 {
		t.Errorf("second path: got %+v", paths[1])
	}
	sp := result.Ingresses[0].Paths
	if len(sp) != 1 || sp[0].Path != "/api/" || sp[0].ServiceName != "" || sp[0].Port != 9000 {
		t.Errorf("standalone paths: got %+v", sp)
	}
}

func TestParseIngressPathsInvalid(t *testing.T) {
	for name, tc := range map[string]struct{ paths, want string }{
		"no leading slash": {`path "api" {}`, "must start with /"},
		"root":             {`path "/" {}`, "own service_name and port"},
		"query":            {`path "/api?x=1" {}`, "may not contain"},
		"duplicate":        {`path "/api" {}` + "\n" + `path "/api" {}`, "already routed"},
		"trailing slash":   {`path "/api" {}` + "\n" + `path "/api/" {}`, "already routed"},
		"port zero":        {`path "/api" { port = 0 }`, "1 to 65535"},
		"port text":        {`path "/api" { port = "http" }`, "1 to 65535"},
		"empty service":    {`path "/api" { service_name = "" }`, "non-empty"},
		"unknown attr":     {`path "/api" { host = "x" }`, "host"},
	} {
		t.Run(name, func(t *testing.T) {
			src := `
ingress "x" {
  service_name = "web-svc"
  port         = 80
  host         = "example.com"
  ` + tc.paths + `
}
`
			_, diags := ParseBytes([]byte(src), "x.kdef", nil)
			if !diags.HasErrors() {
				t.Fatalf("want an error")
			}
			if !strings.Contains(diags.Error(), tc.want) {
				t.Errorf("error %q does not mention %q", diags.Error(), tc.want)
			}
		})
	}
}
