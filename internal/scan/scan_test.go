package scan

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KubeDeckio/KubeBuddy/internal/checks"
	"gopkg.in/yaml.v3"
)

func TestSyntheticChecksLoadTheirOwnResources(t *testing.T) {
	catalog, err := checks.LoadCatalog("../../checks/kubernetes")
	if err != nil {
		t.Fatal(err)
	}
	definitions := make(map[string]checks.Check, len(catalog.Checks))
	for _, check := range catalog.Checks {
		definitions[check.ID] = check
	}

	type testCase struct {
		id          string
		unavailable string
		empty       bool
	}
	var cases []testCase
	for _, id := range []string{"RBAC007", "RBAC008", "RBAC009", "RBAC010", "WRK017", "WRK018", "WRK019", "SEC028", "SEC030", "SEC034", "SEC035", "NET021", "WRK020", "WRK021"} {
		cases = append(cases, testCase{id: id}, testCase{id: id, empty: true})
	}
	cases = append(cases,
		testCase{id: "RBAC008", unavailable: "/apis/rbac.authorization.k8s.io/v1/rolebindings"},
		testCase{id: "RBAC007", unavailable: "/apis/rbac.authorization.k8s.io/v1/clusterrolebindings"},
		testCase{id: "RBAC009", unavailable: "/apis/rbac.authorization.k8s.io/v1/roles"},
		testCase{id: "RBAC010", unavailable: "/api/v1/pods"},
		testCase{id: "WRK017", unavailable: "/apis/apps/v1/deployments"},
		testCase{id: "WRK018", unavailable: "/apis/apps/v1/deployments"},
		testCase{id: "WRK019", unavailable: "/apis/apps/v1/deployments"},
		testCase{id: "SEC028", unavailable: "/api/v1/pods"},
		testCase{id: "SEC028", unavailable: "/api/v1/serviceaccounts"},
		testCase{id: "SEC030", unavailable: "/apis/admissionregistration.k8s.io/v1/mutatingwebhookconfigurations"},
		testCase{id: "SEC030", unavailable: "/apis/admissionregistration.k8s.io/v1/validatingwebhookconfigurations"},
		testCase{id: "SEC034", unavailable: "/api/v1/pods"},
		testCase{id: "SEC035", unavailable: "/apis/apps/v1/daemonsets"},
		testCase{id: "NET021", unavailable: "/apis/networking.k8s.io/v1/networkpolicies"},
		testCase{id: "WRK020", unavailable: "/apis/apps/v1/statefulsets"},
		testCase{id: "WRK021", unavailable: "/apis/apps/v1/deployments"},
	)
	for _, tt := range cases {
		name := tt.id
		if tt.unavailable != "" {
			name += "_unavailable"
		} else if tt.empty {
			name += "_empty"
		}
		t.Run(name, func(t *testing.T) {
			check, ok := definitions[tt.id]
			if !ok {
				t.Fatalf("missing catalog check %s", tt.id)
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.URL.Path == tt.unavailable {
					http.Error(w, "fixture API error", http.StatusInternalServerError)
					return
				}
				if tt.empty && (strings.HasPrefix(r.URL.Path, "/api/v1/") || strings.HasPrefix(r.URL.Path, "/apis/rbac.authorization.k8s.io/v1/") || strings.HasPrefix(r.URL.Path, "/apis/apps/v1/") || strings.HasPrefix(r.URL.Path, "/apis/networking.k8s.io/v1/") || strings.HasPrefix(r.URL.Path, "/apis/admissionregistration.k8s.io/v1/")) {
					fmt.Fprint(w, `{"apiVersion":"v1","kind":"List","items":[]}`)
					return
				}
				switch r.URL.Path {
				case "/api":
					fmt.Fprint(w, `{"kind":"APIVersions","apiVersion":"v1","versions":["v1"]}`)
				case "/apis":
					fmt.Fprint(w, `{"kind":"APIGroupList","apiVersion":"v1","groups":[{"name":"rbac.authorization.k8s.io","versions":[{"groupVersion":"rbac.authorization.k8s.io/v1","version":"v1"}],"preferredVersion":{"groupVersion":"rbac.authorization.k8s.io/v1","version":"v1"}},{"name":"apps","versions":[{"groupVersion":"apps/v1","version":"v1"}],"preferredVersion":{"groupVersion":"apps/v1","version":"v1"}},{"name":"networking.k8s.io","versions":[{"groupVersion":"networking.k8s.io/v1","version":"v1"}],"preferredVersion":{"groupVersion":"networking.k8s.io/v1","version":"v1"}},{"name":"admissionregistration.k8s.io","versions":[{"groupVersion":"admissionregistration.k8s.io/v1","version":"v1"}],"preferredVersion":{"groupVersion":"admissionregistration.k8s.io/v1","version":"v1"}}]}`)
				case "/api/v1":
					fmt.Fprint(w, `{"kind":"APIResourceList","groupVersion":"v1","resources":[{"name":"pods","kind":"Pod","namespaced":true,"verbs":["list"]},{"name":"serviceaccounts","kind":"ServiceAccount","namespaced":true,"verbs":["list"]}]}`)
				case "/apis/admissionregistration.k8s.io/v1":
					fmt.Fprint(w, `{"kind":"APIResourceList","groupVersion":"admissionregistration.k8s.io/v1","resources":[{"name":"mutatingwebhookconfigurations","kind":"MutatingWebhookConfiguration","namespaced":false,"verbs":["list"]},{"name":"validatingwebhookconfigurations","kind":"ValidatingWebhookConfiguration","namespaced":false,"verbs":["list"]}]}`)
				case "/apis/rbac.authorization.k8s.io/v1":
					fmt.Fprint(w, `{"kind":"APIResourceList","groupVersion":"rbac.authorization.k8s.io/v1","resources":[{"name":"rolebindings","kind":"RoleBinding","namespaced":true,"verbs":["list"]},{"name":"clusterrolebindings","kind":"ClusterRoleBinding","namespaced":false,"verbs":["list"]},{"name":"roles","kind":"Role","namespaced":true,"verbs":["list"]},{"name":"clusterroles","kind":"ClusterRole","namespaced":false,"verbs":["list"]}]}`)
				case "/apis/apps/v1":
					fmt.Fprint(w, `{"kind":"APIResourceList","groupVersion":"apps/v1","resources":[{"name":"deployments","kind":"Deployment","namespaced":true,"verbs":["list"]},{"name":"statefulsets","kind":"StatefulSet","namespaced":true,"verbs":["list"]},{"name":"daemonsets","kind":"DaemonSet","namespaced":true,"verbs":["list"]}]}`)
				case "/apis/networking.k8s.io/v1":
					fmt.Fprint(w, `{"kind":"APIResourceList","groupVersion":"networking.k8s.io/v1","resources":[{"name":"networkpolicies","kind":"NetworkPolicy","namespaced":true,"verbs":["list"]}]}`)
				case "/apis/rbac.authorization.k8s.io/v1/rolebindings":
					fmt.Fprint(w, `{"apiVersion":"rbac.authorization.k8s.io/v1","kind":"RoleBindingList","items":[{"kind":"RoleBinding","metadata":{"name":"risky","namespace":"app"},"roleRef":{"kind":"Role","name":"admin"},"subjects":[{"kind":"Group","name":"system:authenticated"},{"kind":"ServiceAccount","name":"default","namespace":"other"},{"kind":"ServiceAccount","name":"worker","namespace":"app"}]}]}`)
				case "/apis/rbac.authorization.k8s.io/v1/roles":
					fmt.Fprint(w, `{"apiVersion":"rbac.authorization.k8s.io/v1","kind":"RoleList","items":[{"kind":"Role","metadata":{"name":"admin","namespace":"app"},"rules":[{"apiGroups":["*"],"resources":["*"],"verbs":["*"]}]}]}`)
				case "/apis/rbac.authorization.k8s.io/v1/clusterrolebindings", "/apis/rbac.authorization.k8s.io/v1/clusterroles":
					fmt.Fprint(w, `{"apiVersion":"rbac.authorization.k8s.io/v1","kind":"List","items":[]}`)
				case "/api/v1/pods":
					fmt.Fprint(w, `{"apiVersion":"v1","kind":"PodList","items":[{"kind":"Pod","metadata":{"name":"worker","namespace":"app"},"spec":{"serviceAccountName":"worker","imagePullSecrets":[{"name":"registry"}]}}]}`)
				case "/api/v1/serviceaccounts":
					fmt.Fprint(w, `{"apiVersion":"v1","kind":"ServiceAccountList","items":[]}`)
				case "/apis/admissionregistration.k8s.io/v1/mutatingwebhookconfigurations":
					fmt.Fprint(w, `{"apiVersion":"admissionregistration.k8s.io/v1","kind":"MutatingWebhookConfigurationList","items":[{"metadata":{"name":"policy"},"webhooks":[{"name":"policy.example.com","failurePolicy":"Ignore","sideEffects":"None"}]}]}`)
				case "/apis/admissionregistration.k8s.io/v1/validatingwebhookconfigurations":
					fmt.Fprint(w, `{"apiVersion":"admissionregistration.k8s.io/v1","kind":"ValidatingWebhookConfigurationList","items":[]}`)
				case "/apis/apps/v1/deployments":
					fmt.Fprint(w, `{"apiVersion":"apps/v1","kind":"DeploymentList","items":[{"kind":"Deployment","metadata":{"name":"app","namespace":"app"},"spec":{"replicas":1,"strategy":{"type":"Recreate"},"revisionHistoryLimit":0,"template":{"spec":{"dnsPolicy":"Default","containers":[{"name":"app","image":"ubuntu:18.04"}]}}}}]}`)
				case "/apis/apps/v1/statefulsets", "/apis/apps/v1/daemonsets":
					fmt.Fprint(w, `{"apiVersion":"apps/v1","kind":"List","items":[]}`)
				case "/apis/networking.k8s.io/v1/networkpolicies":
					fmt.Fprint(w, `{"apiVersion":"networking.k8s.io/v1","kind":"NetworkPolicyList","items":[]}`)
				default:
					http.NotFound(w, r)
				}
			}))
			t.Cleanup(server.Close)

			dir := t.TempDir()
			kubeconfig := fmt.Sprintf("apiVersion: v1\nkind: Config\nclusters:\n- name: test\n  cluster:\n    server: %s\ncontexts:\n- name: test\n  context:\n    cluster: test\n    user: test\ncurrent-context: test\nusers:\n- name: test\n  user: {}\n", server.URL)
			configPath := filepath.Join(dir, "kubeconfig")
			if err := os.WriteFile(configPath, []byte(kubeconfig), 0o600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("KUBECONFIG", configPath)
			catalogDir := filepath.Join(dir, "checks")
			if err := os.Mkdir(catalogDir, 0o700); err != nil {
				t.Fatal(err)
			}
			data, err := yaml.Marshal(checks.RuleSet{Checks: []checks.Check{check}})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(catalogDir, "checks.yaml"), data, 0o600); err != nil {
				t.Fatal(err)
			}

			result, err := Run(Options{ChecksDir: catalogDir})
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Checks) != 1 || result.Checks[0].ID != tt.id {
				t.Fatalf("unexpected result: %+v", result.Checks)
			}
			if tt.unavailable != "" {
				if !strings.HasPrefix(result.Checks[0].SummaryMessage, "Unable to check") {
					t.Fatalf("%s should report unavailable data: %+v", tt.id, result.Checks[0])
				}
				return
			}
			if tt.empty {
				if result.Checks[0].Total != 0 || result.Checks[0].SummaryMessage != "" {
					t.Fatalf("%s should have no findings for an empty cluster: %+v", tt.id, result.Checks[0])
				}
				return
			}
			if result.Checks[0].Total == 0 || strings.HasPrefix(result.Checks[0].SummaryMessage, "Unable to check") {
				t.Fatalf("%s missed the fixture or was skipped: %+v", tt.id, result.Checks[0])
			}
		})
	}
}

func TestNormalizedKind(t *testing.T) {
	t.Helper()

	if got := normalizedKind("PersistentVolumeClaim"); got != "persistentvolumeclaims" {
		t.Fatalf("unexpected normalized kind: %s", got)
	}
}

func TestClusterScopedKinds(t *testing.T) {
	t.Helper()

	if !isClusterScoped("nodes") {
		t.Fatalf("nodes should be cluster scoped")
	}
	if isClusterScoped("pods") {
		t.Fatalf("pods should be namespaced")
	}
}

func TestFilterExcludedItems(t *testing.T) {
	t.Helper()

	setRuntimeContext(runtimeContext{
		Excluded: excludedNamespaceSet(true, []string{"kube-system", "kube-public", "kube-node-lease"}, []string{"custom-ns"}),
	})
	defer clearRuntimeContext()

	items := []map[string]any{
		{"metadata": map[string]any{"namespace": "kube-system", "name": "a"}},
		{"metadata": map[string]any{"namespace": "custom-ns", "name": "b"}},
		{"metadata": map[string]any{"namespace": "default", "name": "c"}},
		{"metadata": map[string]any{"name": "cluster-role"}},
	}

	filtered := filterExcludedItems(items)
	if len(filtered) != 2 {
		t.Fatalf("expected 2 items after filtering, got %d", len(filtered))
	}
	if namespaceOf(filtered[0]) != "default" {
		t.Fatalf("expected default namespace item to remain")
	}
	if namespaceOf(filtered[1]) != "(cluster)" {
		t.Fatalf("expected cluster-scoped item to remain")
	}
}

func TestExcludedNamespaceSetAdditionalNamespacesEnableFiltering(t *testing.T) {
	t.Helper()

	excluded := excludedNamespaceSet(false, []string{"kube-system"}, []string{"custom-ns"})
	if _, ok := excluded["custom-ns"]; !ok {
		t.Fatalf("expected additional namespace to enable filtering: %#v", excluded)
	}
	if _, ok := excluded["kube-system"]; !ok {
		t.Fatalf("expected configured namespaces to be included with additional namespace: %#v", excluded)
	}
}

func TestFilterExcludedChecks(t *testing.T) {
	t.Helper()

	input := []checks.Check{
		{ID: "SEC014"},
		{ID: "NS001"},
		{ID: "AKSSEC001"},
	}
	filtered := filterExcludedChecks(input, []string{"sec014", "akssec001"})
	if len(filtered) != 1 {
		t.Fatalf("expected 1 check after filtering, got %d", len(filtered))
	}
	if filtered[0].ID != "NS001" {
		t.Fatalf("unexpected remaining check: %s", filtered[0].ID)
	}
}

func TestEffectiveExcludedChecksMergesConfigAndRuntime(t *testing.T) {
	t.Helper()

	excluded := effectiveExcludedChecks([]string{"sec014", "WRK011"}, []string{"SEC014", "akssec001"})
	expected := []string{"AKSSEC001", "SEC014", "WRK011"}
	if len(excluded) != len(expected) {
		t.Fatalf("expected %d checks, got %#v", len(expected), excluded)
	}
	for i := range expected {
		if excluded[i] != expected[i] {
			t.Fatalf("unexpected excluded checks: %#v", excluded)
		}
	}
}

func TestFilterProviderSpecificChecks(t *testing.T) {
	t.Helper()

	input := []checks.Check{
		{ID: "SC001"},
		{ID: "SC002"},
		{ID: "SC004"},
	}

	generic := filterProviderSpecificChecks(input, Options{})
	if len(generic) != 2 {
		t.Fatalf("expected 2 generic checks after filtering, got %d", len(generic))
	}
	for _, check := range generic {
		if check.ID == "SC002" {
			t.Fatalf("SC002 should be hidden for non-AKS runs")
		}
	}

	aks := filterProviderSpecificChecks(input, Options{AKSMode: true})
	if len(aks) != 3 {
		t.Fatalf("expected AKS runs to retain SC002, got %d checks", len(aks))
	}
}

func TestFilterProviderSpecificChecksHidesPrometheusChecksWhenDisabled(t *testing.T) {
	t.Helper()

	input := []checks.Check{
		{ID: "NS001"},
		{ID: "PROM001"},
		{ID: "PROM006"},
	}

	filtered := filterProviderSpecificChecks(input, Options{})
	if len(filtered) != 1 {
		t.Fatalf("expected only non-prometheus checks to remain, got %d", len(filtered))
	}
	if filtered[0].ID != "NS001" {
		t.Fatalf("unexpected remaining check: %s", filtered[0].ID)
	}

	enabled := filterProviderSpecificChecks(input, Options{IncludePrometheus: true, PrometheusURL: "https://prom.example"})
	if len(enabled) != 3 {
		t.Fatalf("expected prometheus-enabled runs to retain all checks, got %d", len(enabled))
	}
}
