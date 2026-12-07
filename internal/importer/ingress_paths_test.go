package importer

import (
	"strings"
	"testing"

	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func ingressPath(path, svc string, port int32) networkingv1.HTTPIngressPath {
	return networkingv1.HTTPIngressPath{
		Path: path,
		Backend: networkingv1.IngressBackend{Service: &networkingv1.IngressServiceBackend{
			Name: svc,
			Port: networkingv1.ServiceBackendPort{Number: port},
		}},
	}
}

func TestWriteIngressPaths(t *testing.T) {
	ing := &networkingv1.Ingress{
		ObjectMeta: metav1.ObjectMeta{Name: "web"},
		Spec: networkingv1.IngressSpec{Rules: []networkingv1.IngressRule{{
			Host: "app.example.com",
			IngressRuleValue: networkingv1.IngressRuleValue{HTTP: &networkingv1.HTTPIngressRuleValue{
				Paths: []networkingv1.HTTPIngressPath{
					ingressPath("/api", "api-svc", 8081),
					ingressPath("/", "web-svc", 8080),
				},
			}},
		}}},
	}
	var b strings.Builder
	writeIngress(&b, ing, AppGroup{Name: "web"})
	out := b.String()
	for _, want := range []string{
		`    service_name = "web-svc"`,
		"    port = 8080",
		"    path \"/api\" {\n      service_name = \"api-svc\"\n      port         = 8081\n    }\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, `path "/" {`) {
		t.Errorf("/ belongs to the ingress block itself:\n%s", out)
	}
}
