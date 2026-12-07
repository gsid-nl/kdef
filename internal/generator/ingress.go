package generator

import (
	"sort"

	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/gsid-nl/kdef/internal/types"
)

// GenerateIngress creates an Ingress for an app. Returns nil if no ingress block is defined.
func GenerateIngress(app types.AppConfig) *networkingv1.Ingress {
	if app.Ingress == nil {
		return nil
	}

	hosts := app.Ingress.AllHosts()
	if len(hosts) == 0 {
		return nil
	}

	pathType := networkingv1.PathTypePrefix
	ingressClassName := app.Ingress.Class
	if ingressClassName == "" {
		ingressClassName = "nginx"
	}

	var paths []networkingv1.HTTPIngressPath
	for _, r := range ingressRoutes(app) {
		paths = append(paths, networkingv1.HTTPIngressPath{
			Path:     r.Path,
			PathType: &pathType,
			Backend: networkingv1.IngressBackend{
				Service: &networkingv1.IngressServiceBackend{
					Name: r.ServiceName,
					Port: networkingv1.ServiceBackendPort{
						Number: r.Port,
					},
				},
			},
		})
	}

	// One rule per host
	var rules []networkingv1.IngressRule
	for _, host := range hosts {
		rules = append(rules, networkingv1.IngressRule{
			Host: host,
			IngressRuleValue: networkingv1.IngressRuleValue{
				HTTP: &networkingv1.HTTPIngressRuleValue{
					Paths: paths,
				},
			},
		})
	}

	ingress := &networkingv1.Ingress{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "networking.k8s.io/v1",
			Kind:       "Ingress",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      ingressName(app),
			Namespace: app.Namespace,
			Labels: kdefLabels(map[string]string{
				"app.kubernetes.io/name": app.Name,
			}),
			Annotations: app.Ingress.Annotations,
		},
		Spec: networkingv1.IngressSpec{
			IngressClassName: &ingressClassName,
			Rules:            rules,
		},
	}

	if app.Ingress.TLS {
		secretName := app.Ingress.TLSSecret
		if secretName == "" {
			secretName = app.Ingress.CertificateSecretName()
		}
		ingress.Spec.TLS = []networkingv1.IngressTLS{
			{
				Hosts:      hosts,
				SecretName: secretName,
			},
		}
	}

	return ingress
}

// ingressRoutes lists the path prefixes of an ingress block with their
// backends: the path blocks, then "/" for the block's own backend. Longest
// path first, so a controller that matches in order still picks the most
// specific one.
func ingressRoutes(app types.AppConfig) []types.IngressPathConfig {
	// Backend for "/": service_name, else the app; port, else the app's
	// first port, else 80.
	def := types.IngressPathConfig{Path: "/", ServiceName: app.Name, Port: 80}
	if app.Ingress.ServiceName != "" {
		def.ServiceName = app.Ingress.ServiceName
	}
	if app.Ingress.Port > 0 {
		def.Port = app.Ingress.Port
	} else if len(app.Ports) > 0 {
		def.Port = app.Ports[0].Number
	}

	routes := make([]types.IngressPathConfig, 0, len(app.Ingress.Paths)+1)
	for _, p := range app.Ingress.Paths {
		if p.ServiceName == "" {
			p.ServiceName = def.ServiceName
		}
		if p.Port == 0 {
			p.Port = def.Port
		}
		routes = append(routes, p)
	}
	sort.SliceStable(routes, func(i, j int) bool { return len(routes[i].Path) > len(routes[j].Path) })
	return append(routes, def)
}

func ingressName(app types.AppConfig) string {
	if app.Ingress.Name != "" {
		return app.Ingress.Name
	}
	return app.Name
}
