package importer

import (
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestWriteNodeAffinity(t *testing.T) {
	var b strings.Builder
	writeNodeAffinity(&b, &corev1.Affinity{NodeAffinity: &corev1.NodeAffinity{
		RequiredDuringSchedulingIgnoredDuringExecution: &corev1.NodeSelector{
			NodeSelectorTerms: []corev1.NodeSelectorTerm{{MatchExpressions: []corev1.NodeSelectorRequirement{
				{Key: "gsid.nl/storage", Operator: corev1.NodeSelectorOpDoesNotExist},
			}}},
		},
		PreferredDuringSchedulingIgnoredDuringExecution: []corev1.PreferredSchedulingTerm{{
			Weight: 50,
			Preference: corev1.NodeSelectorTerm{MatchExpressions: []corev1.NodeSelectorRequirement{
				{Key: "gsid.nl/tier", Operator: corev1.NodeSelectorOpIn, Values: []string{"fast"}},
			}},
		}},
	}})
	want := `
  node_affinity {
    key      = "gsid.nl/storage"
    operator = "DoesNotExist"
  }

  node_affinity {
    key      = "gsid.nl/tier"
    operator = "In"
    values   = ["fast"]
    weight   = 50
  }
`
	if b.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", b.String(), want)
	}
}

func TestWriteNodeAffinityNotExpressible(t *testing.T) {
	var b strings.Builder
	term := corev1.NodeSelectorTerm{MatchExpressions: []corev1.NodeSelectorRequirement{{Key: "a", Operator: corev1.NodeSelectorOpExists}}}
	writeNodeAffinity(&b, &corev1.Affinity{NodeAffinity: &corev1.NodeAffinity{
		RequiredDuringSchedulingIgnoredDuringExecution: &corev1.NodeSelector{NodeSelectorTerms: []corev1.NodeSelectorTerm{term, term}},
	}})
	if !strings.Contains(b.String(), "# required node affinity with several terms") || strings.Contains(b.String(), "node_affinity {") {
		t.Errorf("want only a comment, got:\n%s", b.String())
	}
}

func TestWriteSecurityContextHardening(t *testing.T) {
	no := false
	path := "profiles/app.json"
	var b strings.Builder
	writeSecurityContext(&b, &corev1.SecurityContext{
		AllowPrivilegeEscalation: &no,
		Capabilities:             &corev1.Capabilities{Drop: []corev1.Capability{"ALL"}},
		SeccompProfile:           &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeLocalhost, LocalhostProfile: &path},
	}, nil, "    ")
	for _, want := range []string{
		"allow_privilege_escalation = false",
		`drop_capabilities = ["ALL"]`,
		`seccomp_profile = "localhost/profiles/app.json"`,
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("missing %q in:\n%s", want, b.String())
		}
	}

	var pod strings.Builder
	writePodSecurityContext(&pod, &corev1.PodSecurityContext{SeccompProfile: &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeRuntimeDefault}})
	if !strings.Contains(pod.String(), `seccomp_profile = "RuntimeDefault"`) {
		t.Errorf("pod security context: got:\n%s", pod.String())
	}

	var auto strings.Builder
	writeAutomountSAToken(&auto, corev1.PodSpec{AutomountServiceAccountToken: &no})
	if auto.String() != "  automount_service_account_token = false\n" {
		t.Errorf("automount: got %q", auto.String())
	}
}
