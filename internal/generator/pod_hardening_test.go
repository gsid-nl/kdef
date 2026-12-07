package generator

import (
	"strings"
	"testing"

	"github.com/gsid-nl/kdef/internal/types"
)

func hardenedContainer() types.ContainerConfig {
	no := false
	return types.ContainerConfig{
		Name:  "app",
		Image: "app:1",
		SecurityContext: &types.SecurityContextConfig{
			AllowPrivilegeEscalation: &no,
			DropCapabilities:         []string{"ALL"},
			AddCapabilities:          []string{"NET_BIND_SERVICE"},
			SeccompProfile:           "localhost/profiles/app.json",
		},
	}
}

func storageAffinity() []types.NodeAffinityConfig {
	return []types.NodeAffinityConfig{
		{Key: "gsid.nl/storage", Operator: "DoesNotExist"},
		{Key: "gsid.nl/zone", Operator: "NotIn", Values: []string{"a"}},
		{Key: "gsid.nl/tier", Operator: "In", Values: []string{"fast"}, Weight: 50},
	}
}

func assertHardened(t *testing.T, yaml string) {
	t.Helper()
	for _, want := range []string{
		"automountServiceAccountToken: false",
		`      affinity:
        nodeAffinity:
          preferredDuringSchedulingIgnoredDuringExecution:
          - preference:
              matchExpressions:
              - key: gsid.nl/tier
                operator: In
                values:
                - fast
            weight: 50
          requiredDuringSchedulingIgnoredDuringExecution:
            nodeSelectorTerms:
            - matchExpressions:
              - key: gsid.nl/storage
                operator: DoesNotExist
              - key: gsid.nl/zone
                operator: NotIn
                values:
                - a
`,
		`        securityContext:
          allowPrivilegeEscalation: false
          capabilities:
            add:
            - NET_BIND_SERVICE
            drop:
            - ALL
          seccompProfile:
            localhostProfile: profiles/app.json
            type: Localhost
`,
		`      securityContext:
        seccompProfile:
          type: RuntimeDefault
`,
	} {
		if !strings.Contains(yaml, want) {
			t.Errorf("yaml missing:\n%s\nin:\n%s", want, yaml)
		}
	}
}

func TestGenerateDeploymentV2_AffinityAutomountHardening(t *testing.T) {
	no := false
	manifests := GenerateDeploymentV2(types.DeploymentConfig{
		Name:             "app",
		Containers:       []types.ContainerConfig{hardenedContainer()},
		SecurityContext:  &types.SecurityContextConfig{SeccompProfile: "RuntimeDefault"},
		NodeAffinity:     storageAffinity(),
		AutomountSAToken: &no,
	}, nil)
	out, err := RenderYAML(manifests)
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	assertHardened(t, string(out))
}

func TestGenerateStatefulSet_AffinityAutomountHardening(t *testing.T) {
	no := false
	manifests := GenerateStatefulSet(types.StatefulSetConfig{
		Name:             "db",
		Replicas:         1,
		Containers:       []types.ContainerConfig{hardenedContainer()},
		SecurityContext:  &types.SecurityContextConfig{SeccompProfile: "RuntimeDefault"},
		NodeAffinity:     storageAffinity(),
		AutomountSAToken: &no,
	}, nil)
	out, err := RenderYAML(manifests)
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	assertHardened(t, string(out))
}

func TestGenerateCronJob_AffinityAutomount(t *testing.T) {
	no := false
	manifests := GenerateCronJobManifest(types.CronJobConfig{
		Name:             "job",
		Image:            "job:1",
		Schedule:         "* * * * *",
		SecurityContext:  &types.SecurityContextConfig{SeccompProfile: "RuntimeDefault", DropCapabilities: []string{"ALL"}},
		NodeAffinity:     storageAffinity()[:1],
		AutomountSAToken: &no,
	})
	out, err := RenderYAML(manifests)
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	yaml := string(out)
	for _, want := range []string{"automountServiceAccountToken: false", "operator: DoesNotExist", "type: RuntimeDefault", "- ALL"} {
		if !strings.Contains(yaml, want) {
			t.Errorf("yaml missing %q:\n%s", want, yaml)
		}
	}
}

func TestGenerate_NoAffinityOrAutomountByDefault(t *testing.T) {
	manifests := GenerateDeploymentV2(types.DeploymentConfig{
		Name:       "app",
		Containers: []types.ContainerConfig{{Name: "app", Image: "app:1"}},
	}, nil)
	out, err := RenderYAML(manifests)
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	yaml := string(out)
	for _, unwanted := range []string{"affinity", "automountServiceAccountToken", "securityContext", "seccomp"} {
		if strings.Contains(yaml, unwanted) {
			t.Errorf("yaml has %q without it being set:\n%s", unwanted, yaml)
		}
	}
}
