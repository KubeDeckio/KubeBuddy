package scan

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/KubeDeckio/KubeBuddy/internal/checks"
	prom "github.com/KubeDeckio/KubeBuddy/internal/collector/prometheus"
)

type nativeHandler func(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error)

var nativeHandlers = map[string]nativeHandler{
	"CFG001":          runCFG001,
	"CFG002":          runCFG002,
	"CFG003":          runCFG003,
	"CFG004":          runCFG004,
	"CFG005":          runCFG005,
	"CFG006":          runCFG006,
	"CFG007":          runCFG007,
	"CFG008":          runCFG008,
	"JOB001":          runJOB001,
	"JOB002":          runJOB002,
	"JOB003":          runJOB003,
	"NS001":           runNS001,
	"NS002":           runNS002,
	"NS003":           runNS003,
	"NS004":           runNS004,
	"POD001":          runPOD001,
	"POD002":          runPOD002,
	"POD006":          runPOD006,
	"POD007":          runPOD007,
	"POD008":          runPOD008,
	"POD010":          runPOD010,
	"POD014":          runPOD014,
	"RBAC001":         runRBAC001,
	"RBAC002":         runRBAC002,
	"RBAC003":         runRBAC003,
	"RBAC004":         runRBAC004,
	"RBAC005":         runRBAC005,
	"RBAC006":         runRBAC006,
	"RBAC007":         runRBAC007,
	"RBAC008":         runRBAC008,
	"RBAC009":         runRBAC009,
	"RBAC010":         runRBAC010,
	"RBAC011":         runRBAC011,
	"RBAC012":         runRBAC012,
	"SEC001":          runSEC001,
	"SEC002":          runSEC002,
	"SEC003":          runSEC003,
	"SEC004":          runSEC004,
	"SEC005":          runSEC005,
	"SEC006":          runSEC006,
	"SEC007":          runSEC007,
	"SEC008":          runSEC008,
	"SEC009":          runSEC009,
	"SEC010":          runSEC010,
	"SEC011":          runSEC011,
	"SEC012":          runSEC012,
	"SEC013":          runSEC013,
	"SEC014":          runSEC014,
	"SEC021":          runSEC021,
	"SEC022":          runSEC022,
	"SEC023":          runSEC023,
	"SEC025":          runSEC025,
	"SEC026":          runSEC026,
	"SEC027":          runSEC027,
	"SEC028":          runSEC028,
	"SEC029":          runSEC029,
	"SEC030":          runSEC030,
	"SEC031":          runSEC031,
	"SEC032":          runSEC032,
	"SEC033":          runSEC033,
	"SEC034":          runSEC034,
	"SEC035":          runSEC035,
	"SEC036":          runSEC036,
	"SEC037":          runSEC037,
	"SEC038":          runSEC038,
	"SEC040":          runSEC040,
	"SEC016":          runSEC016,
	"SEC017":          runSEC017,
	"SEC019":          runSEC019,
	"SEC020":          runSEC020,
	"NODE001":         runNODE001,
	"NODE002":         runNODE002,
	"NODE003":         runNODE003,
	"NODE004":         runNODE004,
	"NET001":          runNET001,
	"NET002":          runNET002,
	"NET003":          runNET003,
	"NET004":          runNET004,
	"NET005":          runNET005,
	"NET006":          runNET006,
	"NET007":          runNET007,
	"NET008":          runNET008,
	"NET009":          runNET009,
	"NET010":          runNET010,
	"NET011":          runNET011,
	"NET012":          runNET012,
	"NET013":          runNET013,
	"NET014":          runNET014,
	"NET015":          runNET015,
	"NET016":          runNET016,
	"NET017":          runNET017,
	"NET018":          runNET018,
	"NET019":          runNET019,
	"NET020":          runNET020,
	"NET021":          runNET021,
	"NET022":          runNET022,
	"NET023":          runNET023,
	"NET024":          runNET024,
	"PV001":           runPV001,
	"PVC001":          runPVC001,
	"PVC003":          runPVC003,
	"PVC005":          runPVC005,
	"SC002_AKS":       runSC002AKS,
	"SC002_EXPANSION": runSC002Expansion,
	"SC003":           runSC003,
	"PROM006":         runPROM006,
	"PROM007":         runPROM007,
	"PROM008":         runPROM008,
	"WRK001":          runWRK001,
	"WRK002":          runWRK002,
	"WRK003":          runWRK003,
	"WRK004":          runWRK004,
	"WRK005":          runWRK005,
	"WRK006":          runWRK006,
	"WRK007":          runWRK007,
	"WRK008":          runWRK008,
	"WRK009":          runWRK009,
	"WRK010":          runWRK010,
	"WRK011":          runWRK011,
	"WRK012":          runWRK012,
	"WRK013":          runWRK013,
	"WRK014":          runWRK014,
	"WRK015":          runWRK015,
	"WRK016":          runWRK016,
	"WRK017":          runWRK017,
	"WRK018":          runWRK018,
	"WRK019":          runWRK019,
	"WRK020":          runWRK020,
	"WRK021":          runWRK021,
	"WRK022":          runWRK022,
	"WRK023":          runWRK023,
	"WRK024":          runWRK024,
	"WRK025":          runWRK025,
	"WRK026":          runWRK026,
	"WRK027":          runWRK027,
	"WRK028":          runWRK028,
	"WRK029":          runWRK029,
	"POD009":          runPOD009,
	"POD011":          runPOD011,
	"POD012":          runPOD012,
	"POD013":          runPOD013,
}

func executeNativeHandler(check checks.Check, items []map[string]any, cache map[string][]map[string]any) ([]Finding, bool, error) {
	name := strings.TrimSpace(check.NativeHandler)
	if name == "" {
		name = strings.TrimSpace(check.ID)
	}

	if name == "EVENT001" {
		return runEVENT001(check, items), true, nil
	}
	if name == "EVENT002" {
		return runEVENT002(check, items), true, nil
	}

	handler, ok := nativeHandlers[name]
	if !ok {
		if strings.TrimSpace(check.NativeHandler) != "" {
			return nil, true, fmt.Errorf("unknown native handler %q", name)
		}
		return nil, false, nil
	}

	var findings []Finding
	for _, item := range items {
		entries, err := handler(check, item, cache)
		if err != nil {
			return nil, true, err
		}
		findings = append(findings, entries...)
	}
	return findings, true, nil
}

func runEVENT001(check checks.Check, items []map[string]any) []Finding {
	type groupedEvent struct {
		reason  string
		message string
		source  string
		count   int
	}
	grouped := map[string]*groupedEvent{}

	for _, item := range items {
		eventType := strings.TrimSpace(stringifyLookup(item, "type"))
		if eventType != "Warning" {
			continue
		}
		reason := strings.TrimSpace(stringifyLookup(item, "reason"))
		message := strings.TrimSpace(stringifyLookup(item, "message"))
		source := strings.TrimSpace(stringifyLookup(item, "source.component"))
		key := reason + "\x00" + message
		if grouped[key] == nil {
			grouped[key] = &groupedEvent{reason: reason, message: message, source: source}
		}
		grouped[key].count++
	}

	keys := make([]string, 0, len(grouped))
	for key := range grouped {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		left := grouped[keys[i]]
		right := grouped[keys[j]]
		if left.count != right.count {
			return left.count > right.count
		}
		if left.reason != right.reason {
			return left.reason < right.reason
		}
		return left.message < right.message
	})

	findings := make([]Finding, 0, len(keys))
	for _, key := range keys {
		item := grouped[key]
		findings = append(findings, Finding{
			Namespace: "(cluster)",
			Resource:  "event-group/" + item.reason,
			Value:     fmt.Sprintf("%d", item.count),
			Message:   item.message,
		})
	}
	return findings
}

func runEVENT002(check checks.Check, items []map[string]any) []Finding {
	findings := make([]Finding, 0)
	for _, item := range items {
		if strings.TrimSpace(stringifyLookup(item, "type")) != "Warning" {
			continue
		}
		namespace := strings.TrimSpace(stringifyLookup(item, "metadata.namespace"))
		if namespace == "" {
			namespace = "default"
		}
		resource := strings.TrimSpace(stringifyLookup(item, "metadata.name"))
		if resource != "" {
			resource = "events/" + resource
		}
		findings = append(findings, Finding{
			Namespace: namespace,
			Resource:  resource,
			Value:     "Warning",
			Message:   check.FailMessage,
		})
	}
	return findings
}

func runCFG004(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	kinds := []string{
		"deployments", "statefulsets", "daemonsets", "replicasets", "ingresses", "cronjobs",
		"horizontalpodautoscalers", "poddisruptionbudgets", "storageclasses", "endpointslices",
		"events", "roles", "rolebindings", "clusterroles", "clusterrolebindings",
		"mutatingwebhookconfigurations", "validatingwebhookconfigurations",
		"validatingadmissionpolicies", "validatingadmissionpolicybindings",
		"customresourcedefinitions", "apiservices", "certificatesigningrequests",
	}

	var findings []Finding
	for _, kind := range kinds {
		items, err := getCachedItems(cache, kind)
		if err != nil {
			continue
		}
		for _, resource := range items {
			apiVersion := strings.TrimSpace(stringifyLookup(resource, "apiVersion"))
			reason := deprecatedAPIReason(apiVersion)
			if reason == "" {
				continue
			}
			resourceKind := strings.TrimSpace(stringifyLookup(resource, "kind"))
			if resourceKind == "" {
				resourceKind = strings.TrimSuffix(kind, "s")
			}
			findings = append(findings, Finding{
				Namespace: namespaceOf(resource),
				Resource:  strings.ToLower(resourceKind) + "/" + stringifyLookup(resource, "metadata.name"),
				Value:     apiVersion,
				Message:   reason,
			})
		}
	}
	return findings, nil
}

func runCFG005(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	apiservices, err := getCachedItems(cache, "apiservices")
	if err == nil {
		for _, apiService := range apiservices {
			if stringifyLookup(apiService, "metadata.name") != "v1beta1.metrics.k8s.io" {
				continue
			}
			for _, condition := range asSlice(mustResolve(apiService, "status.conditions")) {
				if stringifyLookup(condition, "type") == "Available" && stringifyLookup(condition, "status") == "True" {
					return nil, nil
				}
			}
			return []Finding{{Namespace: "(cluster)", Resource: "apiservice/v1beta1.metrics.k8s.io", Value: "Unavailable", Message: "metrics.k8s.io APIService is not Available"}}, nil
		}
	}

	if currentRuntime.KubeClient != nil {
		if metrics, err := currentRuntime.KubeClient.NodeMetrics(currentRuntime.KubeContext); err == nil && len(metrics) > 0 {
			return nil, nil
		}
	}
	return []Finding{{Namespace: "(cluster)", Resource: "cluster/metrics-server", Value: "Missing", Message: "metrics-server was not detected"}}, nil
}

func deprecatedAPIReason(apiVersion string) string {
	switch strings.TrimSpace(apiVersion) {
	case "extensions/v1beta1":
		return "extensions/v1beta1 is removed in Kubernetes 1.22; migrate to the stable API for this resource"
	case "apps/v1beta1", "apps/v1beta2":
		return apiVersion + " is removed in Kubernetes 1.16; migrate workloads to apps/v1"
	case "networking.k8s.io/v1beta1":
		return "networking.k8s.io/v1beta1 is removed in Kubernetes 1.22; migrate networking resources to networking.k8s.io/v1"
	case "batch/v1beta1":
		return "batch/v1beta1 CronJob is removed in Kubernetes 1.25; migrate to batch/v1"
	case "policy/v1beta1":
		return "policy/v1beta1 is removed for PodDisruptionBudget in Kubernetes 1.25 and PodSecurityPolicy in Kubernetes 1.25"
	case "autoscaling/v2beta1", "autoscaling/v2beta2":
		return apiVersion + " is removed in Kubernetes 1.26; migrate HPAs to autoscaling/v2"
	case "rbac.authorization.k8s.io/v1beta1":
		return "rbac.authorization.k8s.io/v1beta1 is removed in Kubernetes 1.22; migrate RBAC resources to v1"
	case "apiextensions.k8s.io/v1beta1":
		return "apiextensions.k8s.io/v1beta1 is removed in Kubernetes 1.22; migrate CRDs to v1"
	case "admissionregistration.k8s.io/v1beta1":
		return "admissionregistration.k8s.io/v1beta1 is removed in Kubernetes 1.22; migrate webhooks to v1"
	case "apiregistration.k8s.io/v1beta1":
		return "apiregistration.k8s.io/v1beta1 is removed in Kubernetes 1.22; migrate APIService resources to v1"
	case "storage.k8s.io/v1beta1":
		return "storage.k8s.io/v1beta1 is removed for several storage APIs; migrate to storage.k8s.io/v1"
	case "certificates.k8s.io/v1beta1":
		return "certificates.k8s.io/v1beta1 is removed in Kubernetes 1.22; migrate CSRs to certificates.k8s.io/v1"
	case "events.k8s.io/v1beta1":
		return "events.k8s.io/v1beta1 is deprecated; migrate event integrations to events.k8s.io/v1"
	case "discovery.k8s.io/v1beta1":
		return "discovery.k8s.io/v1beta1 EndpointSlice is removed in Kubernetes 1.25; migrate to discovery.k8s.io/v1"
	case "flowcontrol.apiserver.k8s.io/v1beta1", "flowcontrol.apiserver.k8s.io/v1beta2":
		return apiVersion + " flow control resources are deprecated or removed in newer Kubernetes releases"
	default:
		return ""
	}
}

func buildCompatEVENT001Items(items []map[string]any) []map[string]any {
	type groupedEvent struct {
		reason  string
		message string
		source  string
		count   int
	}
	grouped := map[string]*groupedEvent{}
	for _, item := range items {
		if strings.TrimSpace(stringifyLookup(item, "type")) != "Warning" {
			continue
		}
		reason := strings.TrimSpace(stringifyLookup(item, "reason"))
		message := strings.TrimSpace(stringifyLookup(item, "message"))
		source := strings.TrimSpace(stringifyLookup(item, "source.component"))
		key := reason + "\x00" + message
		if grouped[key] == nil {
			grouped[key] = &groupedEvent{reason: reason, message: message, source: source}
		}
		grouped[key].count++
	}
	keys := make([]string, 0, len(grouped))
	for key := range grouped {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		left := grouped[keys[i]]
		right := grouped[keys[j]]
		if left.count != right.count {
			return left.count > right.count
		}
		if left.reason != right.reason {
			return left.reason < right.reason
		}
		return left.message < right.message
	})
	out := make([]map[string]any, 0, len(keys))
	for _, key := range keys {
		entry := grouped[key]
		out = append(out, map[string]any{
			"Reason":  entry.reason,
			"Message": entry.message,
			"Source":  entry.source,
			"Count":   entry.count,
		})
	}
	return out
}

func buildCompatEVENT002Items(items []map[string]any) []map[string]any {
	out := make([]map[string]any, 0)
	for _, item := range items {
		if strings.TrimSpace(stringifyLookup(item, "type")) != "Warning" {
			continue
		}
		out = append(out, map[string]any{
			"Timestamp": stringifyLookup(item, "metadata.creationTimestamp"),
			"Namespace": stringifyLookup(item, "metadata.namespace"),
			"Object":    strings.TrimSpace(stringifyLookup(item, "involvedObject.kind")) + "/" + strings.TrimSpace(stringifyLookup(item, "involvedObject.name")),
			"Source":    stringifyLookup(item, "source.component"),
			"Reason":    stringifyLookup(item, "reason"),
			"Message":   stringifyLookup(item, "message"),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return fmt.Sprint(out[i]["Timestamp"]) > fmt.Sprint(out[j]["Timestamp"])
	})
	return out
}

func runSEC002(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	hostPID, _ := readBool(item, "spec.hostPID")
	hostNetwork, _ := readBool(item, "spec.hostNetwork")
	if !hostPID && !hostNetwork {
		return nil, nil
	}

	var used []string
	if hostPID {
		used = append(used, "hostPID")
	}
	if hostNetwork {
		used = append(used, "hostNetwork")
	}

	return []Finding{{
		Namespace: namespaceOf(item),
		Resource:  resourceRef("pod", item),
		Value:     fmt.Sprintf("hostPID=%t, hostNetwork=%t", hostPID, hostNetwork),
		Message:   "Pod uses " + strings.Join(used, " and "),
	}}, nil
}

func runSEC003(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	podNamespace := namespaceOf(item)
	podResource := resourceRef("pod", item)
	podUser, podUserSet := readRunAsUser(item, "spec.securityContext.runAsUser")
	containers := allContainers(item)

	var findings []Finding
	for _, container := range containers {
		name := strings.TrimSpace(stringifyLookup(container, "name"))
		containerUser, containerUserSet := readRunAsUser(container, "securityContext.runAsUser")
		user, userSet := podUser, podUserSet
		if containerUserSet {
			user, userSet = containerUser, true
		}
		nonRoot, nonRootSet := readBool(container, "securityContext.runAsNonRoot")
		if !nonRootSet {
			nonRoot, _ = readBool(item, "spec.securityContext.runAsNonRoot")
		}
		if userSet && user != 0 || !userSet && nonRoot {
			continue
		}

		value := "Not Set (Verify image user)"
		switch {
		case containerUserSet:
			value = fmt.Sprint(containerUser)
		case podUserSet:
			value = fmt.Sprint(podUser)
		}

		findings = append(findings, Finding{
			Namespace: podNamespace,
			Resource:  podResource,
			Value:     value,
			Message:   fmt.Sprintf("Container %s has no non-root user guarantee or explicitly uses UID 0; verify the security context and image user", name),
		})
	}
	return findings, nil
}

func runSEC004(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	podNamespace := namespaceOf(item)
	podResource := resourceRef("pod", item)
	containers := appendContainerSets(item)

	var findings []Finding
	for _, container := range containers {
		privileged, ok := readBool(container, "securityContext.privileged")
		if !ok || !privileged {
			continue
		}

		findings = append(findings, Finding{
			Namespace: podNamespace,
			Resource:  podResource,
			Value:     "privileged=true",
			Message:   fmt.Sprintf("Container '%s' is running in privileged mode", stringifyLookup(container, "name")),
		})
	}
	return findings, nil
}

func runSEC010(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	podNamespace := namespaceOf(item)
	podResource := resourceRef("pod", item)
	volumes := asSlice(mustResolve(item, "spec.volumes"))

	var findings []Finding
	for _, volume := range volumes {
		volMap, ok := volume.(map[string]any)
		if !ok {
			continue
		}
		path := stringifyLookup(volMap, "hostPath.path")
		if strings.TrimSpace(path) == "" {
			continue
		}

		findings = append(findings, Finding{
			Namespace: podNamespace,
			Resource:  podResource,
			Value:     path,
			Message:   fmt.Sprintf("hostPath volume %s used", stringifyLookup(volMap, "name")),
		})
	}
	return findings, nil
}

func runSEC009(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	podNamespace := namespaceOf(item)
	podName := strings.TrimSpace(stringifyLookup(item, "metadata.name"))
	containers := containersIncludingInit(item)

	var findings []Finding
	for _, container := range containers {
		dropped := asSlice(mustResolve(container, "securityContext.capabilities.drop"))
		hasAll := false
		values := make([]string, 0, len(dropped))
		for _, value := range dropped {
			text := fmt.Sprint(value)
			values = append(values, text)
			if strings.EqualFold(text, "ALL") {
				hasAll = true
			}
		}
		if hasAll {
			continue
		}
		dropValue := ""
		if len(values) > 0 {
			dropValue = strings.Join(values, ",")
		}
		findings = append(findings, Finding{
			Namespace: podNamespace,
			Resource:  "pod/" + podName,
			Value:     dropValue,
			Message:   fmt.Sprintf("Container %s does not drop ALL capabilities", stringifyLookup(container, "name")),
		})
	}
	return findings, nil
}

func runSEC013(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	podNamespace := namespaceOf(item)
	podName := strings.TrimSpace(stringifyLookup(item, "metadata.name"))
	volumes := asSlice(mustResolve(item, "spec.volumes"))

	var findings []Finding
	for _, volume := range volumes {
		volMap, ok := volume.(map[string]any)
		if !ok || mustResolve(volMap, "emptyDir") == nil {
			continue
		}
		findings = append(findings, Finding{
			Namespace: podNamespace,
			Resource:  "pod/" + podName,
			Value:     stringifyLookup(volMap, "name"),
			Message:   fmt.Sprintf("emptyDir volume %s used", stringifyLookup(volMap, "name")),
		})
	}
	return findings, nil
}

func runSEC006(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	podNamespace := namespaceOf(item)
	podName := strings.TrimSpace(stringifyLookup(item, "metadata.name"))
	containers := containersIncludingInit(item)

	var findings []Finding
	for _, container := range containers {
		name := strings.TrimSpace(stringifyLookup(container, "name"))
		ctx := mustResolve(container, "securityContext")
		if ctx == nil {
			findings = append(findings, Finding{
				Namespace: podNamespace,
				Resource:  "pod/" + podName,
				Value:     "Missing securityContext",
				Message:   fmt.Sprintf("Container %s has no securityContext defined", name),
			})
			continue
		}

		runAsNonRoot, hasRunAsNonRoot := readBool(container, "securityContext.runAsNonRoot")
		readOnlyRootFS, hasReadOnlyRootFS := readBool(container, "securityContext.readOnlyRootFilesystem")
		allowPrivilegeEscalation, hasAllowPrivilegeEscalation := readBool(container, "securityContext.allowPrivilegeEscalation")
		if hasRunAsNonRoot && runAsNonRoot && hasReadOnlyRootFS && readOnlyRootFS && hasAllowPrivilegeEscalation && !allowPrivilegeEscalation {
			continue
		}

		flags := []string{
			fmt.Sprintf("runAsNonRoot: %s", formatBoolPointer(hasRunAsNonRoot, runAsNonRoot)),
			fmt.Sprintf("readOnlyRootFilesystem: %s", formatBoolPointer(hasReadOnlyRootFS, readOnlyRootFS)),
			fmt.Sprintf("allowPrivilegeEscalation: %s", formatBoolPointer(hasAllowPrivilegeEscalation, allowPrivilegeEscalation)),
		}
		findings = append(findings, Finding{
			Namespace: podNamespace,
			Resource:  "pod/" + podName,
			Value:     strings.Join(flags, ", "),
			Message:   fmt.Sprintf("Container %s is missing one or more secure defaults", name),
		})
	}
	return findings, nil
}

func runSEC012(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	podNamespace := namespaceOf(item)
	podName := strings.TrimSpace(stringifyLookup(item, "metadata.name"))
	containers := containersIncludingInit(item)

	var findings []Finding
	for _, container := range containers {
		added := asSlice(mustResolve(container, "securityContext.capabilities.add"))
		if len(added) == 0 {
			continue
		}

		values := make([]string, 0, len(added))
		for _, value := range added {
			values = append(values, fmt.Sprint(value))
		}
		findings = append(findings, Finding{
			Namespace: podNamespace,
			Resource:  "pod/" + podName,
			Value:     strings.Join(values, ", "),
			Message:   fmt.Sprintf("Container %s adds Linux capabilities", stringifyLookup(container, "name")),
		})
	}
	return findings, nil
}

func runSEC019(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	podNamespace := namespaceOf(item)
	podName := strings.TrimSpace(stringifyLookup(item, "metadata.name"))

	var findings []Finding
	if annotations, ok := mustResolve(item, "metadata.annotations").(map[string]any); ok {
		for key, raw := range annotations {
			if !strings.HasPrefix(key, "container.apparmor.security.beta.kubernetes.io/") {
				continue
			}
			value := strings.TrimSpace(fmt.Sprint(raw))
			if value == "" || value == "runtime/default" || strings.HasPrefix(value, "localhost/") {
				continue
			}
			findings = append(findings, Finding{
				Namespace: podNamespace,
				Resource:  "pod/" + podName,
				Value:     value,
				Message:   fmt.Sprintf("Unsupported AppArmor annotation value on %s", key),
			})
		}
	}

	containers := allContainers(item)
	for _, container := range containers {
		profileType := strings.TrimSpace(stringifyLookup(container, "securityContext.appArmorProfile.type"))
		if profileType == "" || profileType == "RuntimeDefault" || profileType == "Localhost" {
			continue
		}
		findings = append(findings, Finding{
			Namespace: podNamespace,
			Resource:  "pod/" + podName,
			Value:     profileType,
			Message:   fmt.Sprintf("Container %s uses unsupported AppArmor profile type", stringifyLookup(container, "name")),
		})
	}
	return findings, nil
}

func runSEC020(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	podNamespace := namespaceOf(item)
	podName := strings.TrimSpace(stringifyLookup(item, "metadata.name"))
	podSeccomp := strings.TrimSpace(stringifyLookup(item, "spec.securityContext.seccompProfile.type"))
	containers := allContainers(item)

	var findings []Finding
	for _, container := range containers {
		containerSeccomp := strings.TrimSpace(stringifyLookup(container, "securityContext.seccompProfile.type"))
		if containerSeccomp != "" || podSeccomp != "" {
			continue
		}
		findings = append(findings, Finding{
			Namespace: podNamespace,
			Resource:  "pod/" + podName,
			Value:     "",
			Message:   fmt.Sprintf("Container %s has no explicit seccomp profile", stringifyLookup(container, "name")),
		})
	}
	return findings, nil
}

func runSEC001(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	name := stringifyLookup(item, "metadata.name")
	switch {
	case strings.HasPrefix(name, "sh.helm.release.v1."):
		return nil, nil
	case strings.HasPrefix(name, "bootstrap-token-"):
		return nil, nil
	case strings.HasPrefix(name, "default-token-"):
		return nil, nil
	case name == "kube-root-ca.crt":
		return nil, nil
	}
	used, err := usedSecrets(cache)
	if err != nil {
		return nil, err
	}
	if used[namespaceOf(item)+"/"+name] || used["*/"+name] {
		return nil, nil
	}
	return []Finding{{Namespace: namespaceOf(item), Resource: "secret/" + name, Value: name, Message: "Secret appears unused across workloads, ingresses, service accounts, or CRs"}}, nil
}

func runSEC005(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	hostIPC, _ := readBool(item, "spec.hostIPC")
	if !hostIPC {
		return nil, nil
	}
	return []Finding{{Namespace: namespaceOf(item), Resource: "pod/" + stringifyLookup(item, "metadata.name"), Value: "true", Message: "hostIPC is enabled"}}, nil
}

func runSEC007(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	labels, _ := mustResolve(item, "metadata.labels").(map[string]any)
	enforce := fmt.Sprint(labels["pod-security.kubernetes.io/enforce"])
	warn := fmt.Sprint(labels["pod-security.kubernetes.io/warn"])
	audit := fmt.Sprint(labels["pod-security.kubernetes.io/audit"])
	if enforce != "" && enforce != "<nil>" {
		return nil, nil
	}
	issue := "No pod security labels"
	if (warn != "" && warn != "<nil>") || (audit != "" && audit != "<nil>") {
		issue = "warn/audit set without enforce"
	}
	return []Finding{{Namespace: stringifyLookup(item, "metadata.name"), Resource: "namespace/" + stringifyLookup(item, "metadata.name"), Value: "", Message: issue}}, nil
}

func runSEC008(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var findings []Finding
	for _, container := range allContainers(item) {
		for _, env := range asSlice(mustResolve(container, "env")) {
			secretName := stringifyLookup(env, "valueFrom.secretKeyRef.name")
			if secretName == "" {
				continue
			}
			findings = append(findings, Finding{
				Namespace: namespaceOf(item),
				Resource:  "pod/" + stringifyLookup(item, "metadata.name"),
				Value:     "env: " + stringifyLookup(env, "name"),
				Message:   fmt.Sprintf("Secret %s exposed via env var in container %s", secretName, stringifyLookup(container, "name")),
			})
		}
		for _, envFrom := range asSlice(mustResolve(container, "envFrom")) {
			secretName := stringifyLookup(envFrom, "secretRef.name")
			if secretName == "" {
				continue
			}
			findings = append(findings, Finding{
				Namespace: namespaceOf(item),
				Resource:  "pod/" + stringifyLookup(item, "metadata.name"),
				Value:     "envFrom: " + secretName,
				Message:   fmt.Sprintf("Secret %s exposed via envFrom in container %s", secretName, stringifyLookup(container, "name")),
			})
		}
	}
	return findings, nil
}

func runSEC011(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var findings []Finding
	podUser, podUserSet := readRunAsUser(item, "spec.securityContext.runAsUser")
	for _, container := range allContainers(item) {
		user, userSet := readRunAsUser(container, "securityContext.runAsUser")
		if !userSet {
			user, userSet = podUser, podUserSet
		}
		if !userSet || user != 0 {
			continue
		}
		findings = append(findings, Finding{
			Namespace: namespaceOf(item),
			Resource:  "pod/" + stringifyLookup(item, "metadata.name"),
			Value:     "0",
			Message:   fmt.Sprintf("Container %s runs as UID 0", stringifyLookup(container, "name")),
		})
	}
	return findings, nil
}

func runSEC014(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	trusted := append([]string(nil), currentRuntime.TrustedRegistries...)
	if len(trusted) == 0 {
		trusted = []string{"mcr.microsoft.com/"}
	}
	var findings []Finding
	for _, container := range containersOnly(item) {
		image := stringifyLookup(container, "image")
		ok := false
		for _, prefix := range trusted {
			if strings.HasPrefix(image, prefix) {
				ok = true
				break
			}
		}
		if ok {
			continue
		}
		findings = append(findings, Finding{
			Namespace: namespaceOf(item),
			Resource:  "pod/" + stringifyLookup(item, "metadata.name"),
			Value:     image,
			Message:   fmt.Sprintf("Image from untrusted registry in container %s", stringifyLookup(container, "name")),
		})
	}
	return findings, nil
}

func runSEC021(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	podNamespace := namespaceOf(item)
	podName := stringifyLookup(item, "metadata.name")
	containers := appendContainerSets(item)

	var findings []Finding
	for _, container := range containers {
		containerName := strings.TrimSpace(stringifyLookup(container, "name"))
		for _, port := range asSlice(mustResolve(container, "ports")) {
			hostPort := asInt64(mustResolve(port, "hostPort"))
			if hostPort <= 0 {
				continue
			}
			findings = append(findings, Finding{
				Namespace: podNamespace,
				Resource:  "pod/" + podName,
				Value:     fmt.Sprintf("%d", hostPort),
				Message:   fmt.Sprintf("Container %s uses hostPort %d", containerName, hostPort),
			})
		}
	}
	return findings, nil
}

func runSEC022(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	secrets, err := getCachedItems(cache, "secrets")
	if err != nil {
		return nil, err
	}

	podNamespace := namespaceOf(item)
	podName := stringifyLookup(item, "metadata.name")
	containers := allContainers(item)

	var findings []Finding
	for _, container := range containers {
		containerName := strings.TrimSpace(stringifyLookup(container, "name"))
		for _, env := range asSlice(mustResolve(container, "env")) {
			name := stringifyLookup(env, "valueFrom.secretKeyRef.name")
			optional, _ := readBool(env, "valueFrom.secretKeyRef.optional")
			if name == "" || optional || secretExists(secrets, podNamespace, name) {
				continue
			}
			findings = append(findings, Finding{
				Namespace: podNamespace,
				Resource:  "pod/" + podName,
				Value:     name,
				Message:   fmt.Sprintf("Container %s references missing secret %s", containerName, name),
			})
		}
		for _, envFrom := range asSlice(mustResolve(container, "envFrom")) {
			name := stringifyLookup(envFrom, "secretRef.name")
			optional, _ := readBool(envFrom, "secretRef.optional")
			if name == "" || optional || secretExists(secrets, podNamespace, name) {
				continue
			}
			findings = append(findings, Finding{
				Namespace: podNamespace,
				Resource:  "pod/" + podName,
				Value:     name,
				Message:   fmt.Sprintf("Container %s references missing secret %s", containerName, name),
			})
		}
	}

	for _, volume := range asSlice(mustResolve(item, "spec.volumes")) {
		name := stringifyLookup(volume, "secret.secretName")
		optional, _ := readBool(volume, "secret.optional")
		if name == "" || optional || secretExists(secrets, podNamespace, name) {
			continue
		}
		findings = append(findings, Finding{
			Namespace: podNamespace,
			Resource:  "pod/" + podName,
			Value:     name,
			Message:   fmt.Sprintf("Volume %s references missing secret %s", stringifyLookup(volume, "name"), name),
		})
	}

	return findings, nil
}

func runSEC016(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	podName := stringifyLookup(item, "metadata.name")
	var findings []Finding
	if stringifyLookup(item, "spec.securityContext.seccompProfile.type") == "Unconfined" {
		findings = append(findings, Finding{
			Namespace: namespaceOf(item),
			Resource:  "pod/" + podName,
			Value:     "Unconfined",
			Message:   "Pod seccomp profile is Unconfined",
		})
	}
	for _, container := range allContainers(item) {
		if stringifyLookup(container, "securityContext.seccompProfile.type") != "Unconfined" {
			continue
		}
		findings = append(findings, Finding{
			Namespace: namespaceOf(item),
			Resource:  "pod/" + podName,
			Value:     "Unconfined",
			Message:   fmt.Sprintf("Container %s seccomp profile is Unconfined", stringifyLookup(container, "name")),
		})
	}
	return findings, nil
}

func runSEC025(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	vapName := stringifyLookup(item, "metadata.name")
	if vapName == "" {
		return nil, nil
	}

	bindings, err := getCachedItems(cache, "validatingadmissionpolicybindings")
	if err != nil {
		return nil, err
	}

	for _, binding := range bindings {
		if stringifyLookup(binding, "spec.policyName") == vapName {
			return nil, nil
		}
	}

	return []Finding{
		{
			Resource: "ValidatingAdmissionPolicy/" + vapName,
			Message:  fmt.Sprintf("ValidatingAdmissionPolicy %q has no ValidatingAdmissionPolicyBinding and is never enforced.", vapName),
		},
	}, nil
}

func runSEC026(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	vapName := stringifyLookup(item, "metadata.name")
	validations := asSlice(mustResolve(item, "spec.validations"))
	for _, validation := range validations {
		if strings.TrimSpace(stringifyLookup(validation, "expression")) != "" {
			return nil, nil
		}
	}

	return []Finding{
		{
			Resource: "ValidatingAdmissionPolicy/" + vapName,
			Message:  fmt.Sprintf("ValidatingAdmissionPolicy %q has no CEL validation rules defined.", vapName),
		},
	}, nil
}

func runSEC027(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	podName := stringifyLookup(item, "metadata.name")
	var findings []Finding
	for _, volume := range asSlice(mustResolve(item, "spec.volumes")) {
		repo := stringifyLookup(volume, "gitRepo.repository")
		if repo == "" {
			continue
		}
		findings = append(findings, Finding{
			Namespace: namespaceOf(item),
			Resource:  "pod/" + podName,
			Value:     repo,
			Message:   fmt.Sprintf("Volume %s uses deprecated gitRepo volume source", stringifyLookup(volume, "name")),
		})
	}
	return findings, nil
}

func runSEC028(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "metadata.name") != "" {
		return nil, nil
	}
	var findings []Finding
	pods, err := getCachedItems(cache, "pods")
	if err != nil {
		return nil, fmt.Errorf("load pods: %w", err)
	}
	for _, pod := range pods {
		var names []string
		for _, secret := range asSlice(mustResolve(pod, "spec.imagePullSecrets")) {
			if name := stringifyLookup(secret, "name"); name != "" {
				names = append(names, name)
			}
		}
		if len(names) == 0 {
			continue
		}
		findings = append(findings, Finding{
			Namespace: namespaceOf(pod),
			Resource:  "pod/" + stringifyLookup(pod, "metadata.name"),
			Value:     strings.Join(names, ", "),
			Message:   "Pod uses imagePullSecrets; prefer short-lived registry credentials where supported.",
		})
	}
	serviceAccounts, err := getCachedItems(cache, "serviceaccounts")
	if err != nil {
		return nil, fmt.Errorf("load serviceaccounts: %w", err)
	}
	for _, sa := range serviceAccounts {
		var names []string
		for _, secret := range asSlice(mustResolve(sa, "imagePullSecrets")) {
			if name := stringifyLookup(secret, "name"); name != "" {
				names = append(names, name)
			}
		}
		if len(names) == 0 {
			continue
		}
		findings = append(findings, Finding{
			Namespace: namespaceOf(sa),
			Resource:  "serviceaccount/" + stringifyLookup(sa, "metadata.name"),
			Value:     strings.Join(names, ", "),
			Message:   "ServiceAccount uses imagePullSecrets; review rotation and consider short-lived registry credentials where supported.",
		})
	}
	return findings, nil
}

func runSEC029(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	podNamespace := namespaceOf(item)
	podResource := resourceRef("pod", item)
	var findings []Finding
	for _, volume := range asSlice(mustResolve(item, "spec.volumes")) {
		path := strings.TrimSpace(stringifyLookup(volume, "hostPath.path"))
		if path == "" || !isSensitiveHostPath(path) {
			continue
		}
		findings = append(findings, Finding{
			Namespace: podNamespace,
			Resource:  podResource,
			Value:     path,
			Message:   fmt.Sprintf("hostPath volume %s mounts sensitive host path %s", stringifyLookup(volume, "name"), path),
		})
	}
	return findings, nil
}

func runSEC030(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "metadata.name") != "" {
		return admissionWebhookFindings(item), nil
	}

	var findings []Finding
	for _, kind := range []string{"mutatingwebhookconfigurations", "validatingwebhookconfigurations"} {
		items, err := getCachedItems(cache, kind)
		if err != nil {
			return nil, fmt.Errorf("load %s: %w", kind, err)
		}
		for _, config := range items {
			findings = append(findings, admissionWebhookFindings(config)...)
		}
	}
	return findings, nil
}

func runSEC023(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	allowed := map[string]struct{}{
		"kernel.shm_rmid_forced":              {},
		"net.ipv4.ip_local_port_range":        {},
		"net.ipv4.tcp_syncookies":             {},
		"net.ipv4.ping_group_range":           {},
		"net.ipv4.ip_unprivileged_port_start": {},
		"net.ipv4.ip_local_reserved_ports":    {},
	}

	podNamespace := namespaceOf(item)
	podName := stringifyLookup(item, "metadata.name")
	var findings []Finding
	for _, sysctl := range asSlice(mustResolve(item, "spec.securityContext.sysctls")) {
		name := stringifyLookup(sysctl, "name")
		if name == "" {
			continue
		}
		if _, ok := allowed[name]; ok {
			continue
		}
		value := stringifyLookup(sysctl, "value")
		findings = append(findings, Finding{
			Namespace: podNamespace,
			Resource:  "pod/" + podName,
			Value:     firstNonEmpty(name+"="+value, name),
			Message:   fmt.Sprintf("Disallowed sysctl %s configured", name),
		})
	}
	return findings, nil
}

func runSEC017(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	podName := stringifyLookup(item, "metadata.name")
	var findings []Finding
	for _, container := range allContainers(item) {
		procMount := stringifyLookup(container, "securityContext.procMount")
		if procMount == "" || procMount == "Default" {
			continue
		}
		findings = append(findings, Finding{
			Namespace: namespaceOf(item),
			Resource:  "pod/" + podName,
			Value:     procMount,
			Message:   fmt.Sprintf("Container %s procMount must be Default or omitted", stringifyLookup(container, "name")),
		})
	}
	return findings, nil
}

func runNODE001(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	name := stringifyLookup(item, "metadata.name")
	readyTrue := false
	var issues []string
	for _, c := range asSlice(mustResolve(item, "status.conditions")) {
		typ := stringifyLookup(c, "type")
		status := stringifyLookup(c, "status")
		if typ == "Ready" && status == "True" {
			readyTrue = true
		}
		if typ != "Ready" && status != "False" {
			issues = append(issues, typ+": "+stringifyLookup(c, "message"))
		}
	}
	if readyTrue {
		return nil, nil
	}
	message := "Unknown Issue"
	if len(issues) > 0 {
		message = strings.Join(issues, " | ")
	}
	return []Finding{{Namespace: "(cluster)", Resource: "node/" + name, Value: "❌ Not Ready", Message: message}}, nil
}

func runNODE002(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "metadata.name") != "" {
		return nil, nil
	}
	nodes, err := getCachedItems(cache, "nodes")
	if err != nil {
		return nil, err
	}
	topByNode, err := parseTopNodes()
	if err != nil {
		return nil, fmt.Errorf("node metrics unavailable: %w", err)
	}
	var findings []Finding
	for _, node := range nodes {
		if !nodeReady(node) {
			continue
		}
		name := stringifyLookup(node, "metadata.name")
		top, ok := topByNode[name]
		if !ok {
			continue
		}
		var issues []string
		if top.CPUPct > 75 {
			issues = append(issues, fmt.Sprintf("CPU %.2f%%", top.CPUPct))
		} else if top.CPUPct > 50 {
			issues = append(issues, fmt.Sprintf("CPU %.2f%%", top.CPUPct))
		}
		if top.MemPct > 75 {
			issues = append(issues, fmt.Sprintf("Memory %.2f%%", top.MemPct))
		} else if top.MemPct > 50 {
			issues = append(issues, fmt.Sprintf("Memory %.2f%%", top.MemPct))
		}
		if top.DiskPct > 80 {
			issues = append(issues, fmt.Sprintf("Disk %.2f%%", top.DiskPct))
		} else if top.DiskPct > 60 {
			issues = append(issues, fmt.Sprintf("Disk %.2f%%", top.DiskPct))
		}
		if len(issues) == 0 {
			continue
		}
		findings = append(findings, Finding{Namespace: "(cluster)", Resource: "node/" + name, Value: strings.Join(issues, ", "), Message: "Node resource pressure detected"})
	}
	return findings, nil
}

func runNODE003(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	pods, err := getCachedItems(cache, "pods")
	if err != nil {
		return nil, err
	}
	if len(currentRuntime.Excluded) > 0 {
		if currentRuntime.KubeClient != nil {
			allPods, err := currentRuntime.KubeClient.List(currentRuntime.KubeContext, "pods", true)
			if err == nil {
				pods = allPods
			}
		}
	}
	name := stringifyLookup(item, "metadata.name")
	capacity := asInt64(mustResolve(item, "status.capacity.pods"))
	if capacity == 0 {
		return nil, nil
	}
	count := int64(0)
	for _, pod := range pods {
		if stringifyLookup(pod, "spec.nodeName") == name {
			count++
		}
	}
	pct := float64(count) / float64(capacity) * 100
	if pct < 80 {
		return nil, nil
	}
	status := "Warning"
	if pct >= 90 {
		status = "Critical"
	}
	return []Finding{{Namespace: "(cluster)", Resource: "node/" + name, Value: fmt.Sprintf("%.2f%%", pct), Message: status}}, nil
}

func runNET001(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "spec.type") == "ExternalName" {
		return nil, nil
	}
	ns := namespaceOf(item)
	name := stringifyLookup(item, "metadata.name")
	epSlices, _ := getCachedItems(cache, "endpointslices")
	endpoints, _ := getCachedItems(cache, "endpoints")
	for _, slice := range epSlices {
		if namespaceOf(slice) == ns && stringifyLookup(slice, "metadata.labels.kubernetes.io/service-name") == name && endpointSliceHasReadyEndpoint(slice) {
			return nil, nil
		}
	}
	for _, ep := range endpoints {
		if namespaceOf(ep) == ns && stringifyLookup(ep, "metadata.name") == name && len(asSlice(mustResolve(ep, "subsets"))) > 0 {
			return nil, nil
		}
	}
	return []Finding{{Namespace: ns, Resource: "service/" + name, Value: "", Message: "No endpoints or endpoint slices"}}, nil
}

func endpointSliceHasReadyEndpoint(slice map[string]any) bool {
	for _, endpoint := range asSlice(mustResolve(slice, "endpoints")) {
		if ready, ok := readBool(endpoint, "conditions.ready"); ok && !ready {
			continue
		}
		return true
	}
	return false
}

func runNET002(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	typ := stringifyLookup(item, "spec.type")
	if typ != "LoadBalancer" && typ != "NodePort" {
		return nil, nil
	}
	var external []string
	for _, entry := range asSlice(mustResolve(item, "status.loadBalancer.ingress")) {
		ip := stringifyLookup(entry, "ip")
		host := stringifyLookup(entry, "hostname")
		if ip != "" && !isInternalIP(ip) {
			external = append(external, ip)
		} else if host != "" {
			external = append(external, host)
		}
	}
	if typ != "NodePort" && len(external) == 0 {
		return nil, nil
	}
	msg := "Exposed via NodePort"
	if len(external) > 0 {
		msg = "Exposed via external IP: " + strings.Join(external, ", ")
	}
	return []Finding{{Namespace: namespaceOf(item), Resource: "service/" + stringifyLookup(item, "metadata.name"), Value: typ, Message: msg}}, nil
}

func runNET003(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	services, err := getCachedItems(cache, "services")
	if err != nil {
		return nil, err
	}
	secrets, err := getCachedItems(cache, "secrets")
	if err != nil {
		return nil, err
	}
	ns := namespaceOf(item)
	name := stringifyLookup(item, "metadata.name")
	var findings []Finding
	if stringifyLookup(item, "spec.ingressClassName") == "" && stringifyLookup(item, "metadata.annotations.kubernetes.io/ingress.class") == "" {
		findings = append(findings, Finding{Namespace: ns, Resource: "ingress/" + name, Value: "-", Message: "Missing ingress class"})
	}
	for _, tls := range asSlice(mustResolve(item, "spec.tls")) {
		secretName := stringifyLookup(tls, "secretName")
		if secretName != "" && !secretExists(secrets, ns, secretName) {
			findings = append(findings, Finding{Namespace: ns, Resource: "ingress/" + name, Value: secretName, Message: "TLS secret not found"})
		}
	}
	rules := asSlice(mustResolve(item, "spec.rules"))
	if len(rules) == 0 {
		if mustResolve(item, "spec.defaultBackend") == nil {
			findings = append(findings, Finding{Namespace: ns, Resource: "ingress/" + name, Value: "-", Message: "No rules or default backend"})
			return findings, nil
		}
		svcName := stringifyLookup(item, "spec.defaultBackend.service.name")
		port := stringifyLookup(item, "spec.defaultBackend.service.port.number")
		svc := serviceByName(services, ns, svcName)
		if svc == nil {
			findings = append(findings, Finding{Namespace: ns, Resource: "ingress/" + name, Value: svcName, Message: "Default backend service not found"})
		} else if stringifyLookup(svc, "spec.type") != "ExternalName" && !serviceHasPort(svc, port) {
			findings = append(findings, Finding{Namespace: ns, Resource: "ingress/" + name, Value: svcName + ":" + port, Message: "Backend port missing"})
		}
		return findings, nil
	}
	hostPathMap := map[string]string{}
	for _, rule := range rules {
		hostName := stringifyLookup(rule, "host")
		if hostName == "" {
			hostName = "N/A"
		}
		for _, path := range asSlice(mustResolve(rule, "http.paths")) {
			pathValue := stringifyLookup(path, "path")
			key := ns + "|" + hostName + "|" + pathValue
			if conflict, ok := hostPathMap[key]; ok {
				findings = append(findings, Finding{Namespace: ns, Resource: "ingress/" + name, Value: hostName + pathValue, Message: "Duplicate host/path (conflicts with ingress " + conflict + ")"})
			} else {
				hostPathMap[key] = name
			}
			pathType := stringifyLookup(path, "pathType")
			if pathType != "" && pathType != "Exact" && pathType != "Prefix" && pathType != "ImplementationSpecific" {
				findings = append(findings, Finding{Namespace: ns, Resource: "ingress/" + name, Value: pathType, Message: "Invalid pathType"})
			}
			svcName := stringifyLookup(path, "backend.service.name")
			port := stringifyLookup(path, "backend.service.port.number")
			svc := serviceByName(services, ns, svcName)
			if svc == nil {
				findings = append(findings, Finding{Namespace: ns, Resource: "ingress/" + name, Value: svcName, Message: "Service not found"})
			} else if stringifyLookup(svc, "spec.type") != "ExternalName" && !serviceHasPort(svc, port) {
				findings = append(findings, Finding{Namespace: ns, Resource: "ingress/" + name, Value: svcName + ":" + port, Message: "Service missing port"})
			}
		}
	}
	return findings, nil
}

func runNET004(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "metadata.name") != "" {
		return nil, nil
	}
	namespaces, err := getCachedItems(cache, "namespaces")
	if err != nil {
		return nil, err
	}
	policies, err := getCachedItems(cache, "networkpolicies")
	if err != nil {
		return nil, err
	}
	policyNamespaces := make(map[string]bool, len(policies))
	for _, policy := range policies {
		policyNamespaces[namespaceOf(policy)] = true
	}
	var findings []Finding
	for _, ns := range namespaces {
		name := stringifyLookup(ns, "metadata.name")
		switch name {
		case "kube-system", "kube-public", "kube-node-lease":
			continue
		}
		if !policyNamespaces[name] {
			findings = append(findings, Finding{Namespace: name, Resource: "namespace/" + name, Value: "", Message: "Namespace has no NetworkPolicy"})
		}
	}
	return findings, nil
}

func runNET005(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	ingresses, err := getCachedItems(cache, "ingresses")
	if err != nil {
		return nil, err
	}
	ns := namespaceOf(item)
	name := stringifyLookup(item, "metadata.name")
	hostPathMap := map[string]string{}
	for _, ingress := range ingresses {
		if namespaceOf(ingress) != ns {
			continue
		}
		ingressName := stringifyLookup(ingress, "metadata.name")
		for _, rule := range asSlice(mustResolve(ingress, "spec.rules")) {
			hostName := stringifyLookup(rule, "host")
			if hostName == "" {
				hostName = "*"
			}
			for _, path := range asSlice(mustResolve(rule, "http.paths")) {
				fullPath := stringifyLookup(path, "path")
				if fullPath == "" {
					fullPath = "/"
				}
				key := hostName + "|" + fullPath
				if existing, ok := hostPathMap[key]; ok && ingressName == name {
					return []Finding{{Namespace: ns, Resource: "ingress/" + name, Value: hostName + fullPath, Message: "Duplicate host/path combination found with ingress/" + existing}}, nil
				}
				hostPathMap[key] = ingressName
			}
		}
	}
	return nil, nil
}

func runNET006(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var findings []Finding
	for _, rule := range asSlice(mustResolve(item, "spec.rules")) {
		host := stringifyLookup(rule, "host")
		if strings.Contains(host, "*") {
			findings = append(findings, Finding{Namespace: namespaceOf(item), Resource: "ingress/" + stringifyLookup(item, "metadata.name"), Value: host, Message: "Ingress uses wildcard host"})
		}
	}
	return findings, nil
}

func runNET007(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "spec.type") == "ExternalName" {
		return nil, nil
	}
	selector := mustResolve(item, "spec.selector")
	if selector == nil {
		return nil, nil
	}
	pods, err := getCachedItems(cache, "pods")
	if err != nil {
		return nil, err
	}
	ns := namespaceOf(item)
	var matchingPods []map[string]any
	for _, pod := range pods {
		if namespaceOf(pod) == ns && stringifyLookup(pod, "status.phase") == "Running" && selectorMatchesLabels(selector, mustResolve(pod, "metadata.labels")) {
			matchingPods = append(matchingPods, pod)
		}
	}
	if len(matchingPods) == 0 {
		return nil, nil
	}
	var findings []Finding
	for _, portMapping := range asSlice(mustResolve(item, "spec.ports")) {
		targetPort := stringifyLookup(portMapping, "targetPort")
		if targetPort == "" {
			targetPort = stringifyLookup(portMapping, "port")
		}
		if serviceTargetPortMatchesPods(targetPort, matchingPods) {
			continue
		}
		findings = append(findings, Finding{Namespace: ns, Resource: "service/" + stringifyLookup(item, "metadata.name"), Value: targetPort, Message: "Service targetPort '" + targetPort + "' not found in backing pods"})
	}
	return findings, nil
}

func runNET008(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "spec.type") != "ExternalName" {
		return nil, nil
	}
	target := stringifyLookup(item, "spec.externalName")
	if !looksLikeIPv4(target) || !isInternalIP(target) {
		return nil, nil
	}
	return []Finding{{Namespace: namespaceOf(item), Resource: "service/" + stringifyLookup(item, "metadata.name"), Value: target, Message: "ExternalName service points to internal IP address"}}, nil
}

func runNET009(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	isPermissive := false
	var parts []string
	policyTypes := asSlice(mustResolve(item, "spec.policyTypes"))
	if containsString(policyTypes, "Ingress") && len(asSlice(mustResolve(item, "spec.ingress"))) == 0 {
		isPermissive = true
		parts = append(parts, "Allows all Ingress traffic (empty ingress rules).")
	}
	if containsString(policyTypes, "Egress") && len(asSlice(mustResolve(item, "spec.egress"))) == 0 {
		isPermissive = true
		parts = append(parts, "Allows all Egress traffic (empty egress rules).")
	}
	for _, rule := range asSlice(mustResolve(item, "spec.ingress")) {
		for _, from := range asSlice(mustResolve(rule, "from")) {
			if stringifyLookup(from, "ipBlock.cidr") == "0.0.0.0/0" {
				isPermissive = true
				parts = append(parts, "Ingress rule contains '0.0.0.0/0' ipBlock.")
			}
		}
	}
	for _, rule := range asSlice(mustResolve(item, "spec.egress")) {
		for _, to := range asSlice(mustResolve(rule, "to")) {
			if stringifyLookup(to, "ipBlock.cidr") == "0.0.0.0/0" {
				isPermissive = true
				parts = append(parts, "Egress rule contains '0.0.0.0/0' ipBlock.")
			}
		}
	}
	if !isPermissive {
		return nil, nil
	}
	return []Finding{{Namespace: namespaceOf(item), Resource: "networkpolicy/" + stringifyLookup(item, "metadata.name"), Value: joinAny(policyTypes, ", "), Message: strings.Join(parts, " ")}}, nil
}

func runNET010(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var details []string
	for _, rule := range asSlice(mustResolve(item, "spec.ingress")) {
		for _, from := range asSlice(mustResolve(rule, "from")) {
			if stringifyLookup(from, "ipBlock.cidr") == "0.0.0.0/0" {
				details = append(details, "Ingress rule allows '0.0.0.0/0' (all IPs)")
			}
		}
	}
	for _, rule := range asSlice(mustResolve(item, "spec.egress")) {
		for _, to := range asSlice(mustResolve(rule, "to")) {
			if stringifyLookup(to, "ipBlock.cidr") == "0.0.0.0/0" {
				details = append(details, "Egress rule allows '0.0.0.0/0' (all IPs)")
			}
		}
	}
	if len(details) == 0 {
		return nil, nil
	}
	return []Finding{{Namespace: namespaceOf(item), Resource: "networkpolicy/" + stringifyLookup(item, "metadata.name"), Value: "0.0.0.0/0", Message: strings.Join(details, "; ")}}, nil
}

func runNET011(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if len(asSlice(mustResolve(item, "spec.policyTypes"))) > 0 {
		return nil, nil
	}
	return []Finding{{Namespace: namespaceOf(item), Resource: "networkpolicy/" + stringifyLookup(item, "metadata.name"), Value: "N/A", Message: "PolicyTypes field is missing or empty"}}, nil
}

func runNET012(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	hostNetwork, _ := readBool(item, "spec.hostNetwork")
	if !hostNetwork {
		return nil, nil
	}
	return []Finding{{Namespace: namespaceOf(item), Resource: "pod/" + stringifyLookup(item, "metadata.name"), Value: "true", Message: "hostNetwork is enabled"}}, nil
}

func runNET013(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "metadata.name") != "" {
		return nil, nil
	}
	ingresses, err := getCachedItems(cache, "ingresses")
	if err != nil {
		return nil, err
	}
	if len(ingresses) == 0 {
		return nil, nil
	}
	gatewayClasses, _ := getCachedItems(cache, "gatewayclasses.gateway.networking.k8s.io")
	gateways, _ := getCachedItems(cache, "gateways.gateway.networking.k8s.io")
	httpRoutes, _ := getCachedItems(cache, "httproutes.gateway.networking.k8s.io")
	if len(gatewayClasses) > 0 || len(gateways) > 0 || len(httpRoutes) > 0 {
		return nil, nil
	}
	return []Finding{{
		Namespace: "(cluster)",
		Resource:  "gateway-api/adoption",
		Value:     fmt.Sprintf("ingresses=%d", len(ingresses)),
		Message:   "Ingress is in use but Gateway API resources are not yet adopted.",
	}}, nil
}

func runNET014(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	ns := namespaceOf(item)
	name := stringifyLookup(item, "metadata.name")
	parents := asSlice(mustResolve(item, "spec.parentRefs"))
	if len(parents) == 0 {
		return []Finding{{Namespace: ns, Resource: "httproute/" + name, Value: "-", Message: "No parentRefs defined"}}, nil
	}
	accepted := false
	for _, parent := range asSlice(mustResolve(item, "status.parents")) {
		for _, condition := range asSlice(mustResolve(parent, "conditions")) {
			if stringifyLookup(condition, "type") == "Accepted" && strings.EqualFold(stringifyLookup(condition, "status"), "true") {
				accepted = true
				break
			}
		}
		if accepted {
			break
		}
	}
	if accepted {
		return nil, nil
	}
	parentList := make([]string, 0, len(parents))
	for _, p := range parents {
		pns := stringifyLookup(p, "namespace")
		if pns == "" {
			pns = ns
		}
		parentList = append(parentList, pns+"/"+stringifyLookup(p, "name"))
	}
	return []Finding{{Namespace: ns, Resource: "httproute/" + name, Value: strings.Join(parentList, ", "), Message: "Route is not Accepted by any parent Gateway"}}, nil
}

func runNET015(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	httpRoutes, err := getCachedItems(cache, "httproutes.gateway.networking.k8s.io")
	if err != nil {
		return nil, err
	}
	gwNs := namespaceOf(item)
	gwName := stringifyLookup(item, "metadata.name")
	attachedCount := 0
	for _, route := range httpRoutes {
		rns := namespaceOf(route)
		for _, p := range asSlice(mustResolve(route, "spec.parentRefs")) {
			kind := stringifyLookup(p, "kind")
			if kind == "" {
				kind = "Gateway"
			}
			if kind != "Gateway" {
				continue
			}
			targetNs := stringifyLookup(p, "namespace")
			if targetNs == "" {
				targetNs = rns
			}
			if targetNs == gwNs && stringifyLookup(p, "name") == gwName {
				attachedCount++
				break
			}
		}
	}
	if attachedCount > 0 {
		return nil, nil
	}
	return []Finding{{Namespace: gwNs, Resource: "gateway/" + gwName, Value: "0", Message: "Gateway has no attached HTTPRoutes"}}, nil
}

func runNET016(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	name := stringifyLookup(item, "metadata.name")
	ns := namespaceOf(item)
	var findings []Finding
	for _, conditionName := range []string{"Accepted", "Programmed"} {
		condition := findCondition(asSlice(mustResolve(item, "status.conditions")), conditionName)
		if condition == nil {
			continue
		}
		if strings.EqualFold(stringifyLookup(condition, "status"), "true") {
			continue
		}
		msg := stringifyLookup(condition, "reason")
		if detail := stringifyLookup(condition, "message"); detail != "" {
			if msg != "" {
				msg += ": "
			}
			msg += detail
		}
		if msg == "" {
			msg = strings.ToLower(conditionName) + " condition is not healthy"
		}
		findings = append(findings, Finding{Namespace: ns, Resource: "gateway/" + name, Value: conditionName, Message: msg})
	}
	return findings, nil
}

func runNET017(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	referenceGrants, _ := getCachedItems(cache, "referencegrants.gateway.networking.k8s.io")
	secrets, err := getCachedItems(cache, "secrets")
	if err != nil {
		return nil, err
	}
	gwNs := namespaceOf(item)
	gwName := stringifyLookup(item, "metadata.name")
	var findings []Finding
	for _, listener := range asSlice(mustResolve(item, "spec.listeners")) {
		listenerName := stringifyLookup(listener, "name")
		if listenerName == "" {
			listenerName = "<unnamed>"
		}
		for _, certRef := range asSlice(mustResolve(listener, "tls.certificateRefs")) {
			kind := stringifyLookup(certRef, "kind")
			if kind == "" {
				kind = "Secret"
			}
			group := stringifyLookup(certRef, "group")
			if kind != "Secret" || group != "" {
				continue
			}
			secretName := stringifyLookup(certRef, "name")
			if secretName == "" {
				continue
			}
			secretNs := stringifyLookup(certRef, "namespace")
			if secretNs == "" {
				secretNs = gwNs
			}
			if !secretExists(secrets, secretNs, secretName) {
				findings = append(findings, Finding{Namespace: gwNs, Resource: "gateway/" + gwName, Value: secretNs + "/" + secretName, Message: "TLS Secret not found for listener " + listenerName})
				continue
			}
			if secretNs != gwNs && !hasReferenceGrant(referenceGrants, gwNs, secretNs, secretName) {
				findings = append(findings, Finding{Namespace: gwNs, Resource: "gateway/" + gwName, Value: secretNs + "/" + secretName, Message: "Cross-namespace Secret reference missing required ReferenceGrant for listener " + listenerName})
			}
		}
	}
	return findings, nil
}

func runNET018(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "metadata.name") != "" {
		return nil, nil
	}
	services, err := getCachedItems(cache, "services")
	if err != nil {
		return nil, err
	}
	grouped := map[string][]map[string]any{}
	for _, svc := range services {
		if stringifyLookup(svc, "spec.type") == "ExternalName" {
			continue
		}
		selector := selectorKey(mustResolve(svc, "spec.selector"))
		if selector == "" {
			continue
		}
		key := namespaceOf(svc) + "|" + selector
		grouped[key] = append(grouped[key], svc)
	}
	var findings []Finding
	for _, items := range grouped {
		if len(items) < 2 {
			continue
		}
		names := make([]string, 0, len(items))
		for _, svc := range items {
			names = append(names, stringifyLookup(svc, "metadata.name"))
		}
		sort.Strings(names)
		for _, svc := range items {
			findings = append(findings, Finding{
				Namespace: namespaceOf(svc),
				Resource:  "service/" + stringifyLookup(svc, "metadata.name"),
				Value:     selectorJSON(mustResolve(svc, "spec.selector")),
				Message:   "Service shares its selector with: " + strings.Join(names, ", "),
			})
		}
	}
	return findings, nil
}

func runNET019(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	externalIPs := asStringList(mustResolve(item, "spec.externalIPs"))
	if len(externalIPs) == 0 {
		return nil, nil
	}
	value := strings.Join(externalIPs, ", ")
	return []Finding{{
		Namespace: namespaceOf(item),
		Resource:  "service/" + stringifyLookup(item, "metadata.name"),
		Value:     value,
		Message:   "Service uses external IPs: " + value,
	}}, nil
}

func runNET020(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "metadata.name") != "" {
		return nil, nil
	}
	var findings []Finding
	seen := map[string]struct{}{}

	for _, kind := range []string{"deployments", "daemonsets", "statefulsets", "pods", "services"} {
		items, err := getCachedItems(cache, kind)
		if err != nil {
			continue
		}
		for _, candidate := range items {
			if !looksLikeIngressNginx(candidate) {
				continue
			}
			resource := resourceRef(kind, candidate)
			key := namespaceOf(candidate) + "/" + resource
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			findings = append(findings, Finding{
				Namespace: namespaceOf(candidate),
				Resource:  resource,
				Value:     ingressNginxEvidence(candidate),
				Message:   "Ingress-NGINX controller component detected; plan migration to Gateway API or a maintained ingress controller.",
			})
		}
	}

	classes, err := getCachedItems(cache, "ingressclasses")
	if err == nil {
		for _, class := range classes {
			controller := stringifyLookup(class, "spec.controller")
			if !strings.Contains(strings.ToLower(controller), "ingress-nginx") && !strings.Contains(strings.ToLower(controller), "k8s.io/ingress-nginx") {
				continue
			}
			name := stringifyLookup(class, "metadata.name")
			key := "(cluster)/ingressclass/" + name
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			findings = append(findings, Finding{Namespace: "(cluster)", Resource: "ingressclass/" + name, Value: controller, Message: "IngressClass uses the Ingress-NGINX controller."})
		}
	}
	return findings, nil
}

func runPV001(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "status.phase") == "Bound" {
		return nil, nil
	}
	pvcs, err := getCachedItems(cache, "persistentvolumeclaims")
	if err != nil {
		return nil, err
	}
	name := stringifyLookup(item, "metadata.name")
	for _, pvc := range pvcs {
		if stringifyLookup(pvc, "spec.volumeName") == name {
			return nil, nil
		}
	}
	return []Finding{{Namespace: "(cluster)", Resource: "pv/" + name, Value: stringifyLookup(item, "spec.capacity.storage"), Message: "PV is not bound to any PVC"}}, nil
}

func runPVC001(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if status, lastTransitionTime, ok := pvcUnusedCondition(item); ok {
		if !strings.EqualFold(status, "True") {
			return nil, nil
		}
		message := "PVC is not used by any non-terminal pod"
		value := stringifyLookup(item, "spec.resources.requests.storage")
		if strings.TrimSpace(lastTransitionTime) != "" {
			message += "; unused since " + lastTransitionTime
			value = appendDetail(value, "Unused since: "+lastTransitionTime)
		}
		return []Finding{{Namespace: namespaceOf(item), Resource: "pvc/" + stringifyLookup(item, "metadata.name"), Value: value, Message: message}}, nil
	}

	pods, err := getCachedItems(cache, "pods")
	if err != nil {
		return nil, err
	}
	ns := namespaceOf(item)
	name := stringifyLookup(item, "metadata.name")
	for _, pod := range pods {
		if namespaceOf(pod) != ns {
			continue
		}
		phase := stringifyLookup(pod, "status.phase")
		if phase == "Succeeded" || phase == "Failed" {
			continue
		}
		for _, volume := range asSlice(mustResolve(pod, "spec.volumes")) {
			if stringifyLookup(volume, "persistentVolumeClaim.claimName") == name {
				return nil, nil
			}
		}
	}
	return []Finding{{Namespace: ns, Resource: "pvc/" + name, Value: stringifyLookup(item, "spec.resources.requests.storage"), Message: "PVC is not used by any non-terminal pod"}}, nil
}

func pvcUnusedCondition(item map[string]any) (string, string, bool) {
	for _, condition := range asSlice(mustResolve(item, "status.conditions")) {
		if !strings.EqualFold(stringifyLookup(condition, "type"), "Unused") {
			continue
		}
		return stringifyLookup(condition, "status"), stringifyLookup(condition, "lastTransitionTime"), true
	}
	return "", "", false
}

func appendDetail(value string, detail string) string {
	if strings.TrimSpace(value) == "" {
		return detail
	}
	return value + ", " + detail
}

func runPVC003(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if !containsString(asSlice(mustResolve(item, "spec.accessModes")), "ReadWriteMany") {
		return nil, nil
	}
	storageClassName := stringifyLookup(item, "spec.storageClassName")
	if storageClassName == "" {
		return []Finding{{Namespace: namespaceOf(item), Resource: "pvc/" + stringifyLookup(item, "metadata.name"), Value: joinAny(asSlice(mustResolve(item, "spec.accessModes")), ", "), Message: "PVC requests ReadWriteMany access mode but uses default StorageClass (potential block storage)."}}, nil
	}
	storageClasses, err := getCachedItems(cache, "storageclasses")
	if err != nil {
		return nil, err
	}
	blockProvisioners := map[string]bool{
		"kubernetes.io/aws-ebs": true, "ebs.csi.aws.com": true,
		"kubernetes.io/gce-pd": true, "pd.csi.storage.gke.io": true,
		"kubernetes.io/azure-disk": true, "disk.csi.azure.com": true,
		"kubernetes.io/cinder": true, "cinder.csi.openstack.org": true,
		"kubernetes.io/portworx-volume": true, "rancher.io/local-path": true,
	}
	for _, sc := range storageClasses {
		if stringifyLookup(sc, "metadata.name") == storageClassName && blockProvisioners[stringifyLookup(sc, "provisioner")] {
			return []Finding{{Namespace: namespaceOf(item), Resource: "pvc/" + stringifyLookup(item, "metadata.name"), Value: "Access Modes: " + joinAny(asSlice(mustResolve(item, "spec.accessModes")), ", ") + ", Provisioner: " + stringifyLookup(sc, "provisioner"), Message: "PVC requests ReadWriteMany access mode, but StorageClass '" + stringifyLookup(sc, "provisioner") + "' is typically for block storage."}}, nil
		}
	}
	return nil, nil
}

func runPVC005(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	ns := namespaceOf(item)
	name := stringifyLookup(item, "metadata.name")
	var signals []string
	for _, status := range mapValues(mustResolve(item, "status.allocatedResourceStatuses")) {
		text := strings.TrimSpace(fmt.Sprint(status))
		if strings.Contains(strings.ToLower(text), "failed") {
			signals = append(signals, text)
		}
	}
	for _, condition := range asSlice(mustResolve(item, "status.conditions")) {
		conditionType := stringifyLookup(condition, "type")
		status := stringifyLookup(condition, "status")
		message := stringifyLookup(condition, "message")
		if strings.Contains(strings.ToLower(conditionType+" "+status+" "+message), "resize") && strings.Contains(strings.ToLower(conditionType+" "+status+" "+message), "fail") {
			signals = append(signals, strings.TrimSpace(conditionType+" "+status+" "+message))
		}
	}
	events, err := getCachedItems(cache, "events")
	if err == nil {
		for _, event := range events {
			if namespaceOf(event) != ns || eventObjectName(event) != name || eventObjectKind(event) != "PersistentVolumeClaim" {
				continue
			}
			reason := eventReason(event)
			message := stringifyLookup(event, "message")
			text := strings.ToLower(reason + " " + message)
			if strings.Contains(text, "resize") && strings.Contains(text, "fail") {
				signals = append(signals, strings.TrimSpace(reason+" "+message))
			}
		}
	}
	if len(signals) == 0 {
		return nil, nil
	}
	sort.Strings(signals)
	return []Finding{{Namespace: ns, Resource: "pvc/" + name, Value: strings.Join(uniqueStrings(signals), "; "), Message: "PVC has volume expansion failure signals."}}, nil
}

func runSC002AKS(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	p := stringifyLookup(item, "provisioner")
	if p != "kubernetes.io/azure-disk" && p != "kubernetes.io/azure-file" {
		return nil, nil
	}
	return []Finding{{Namespace: "(cluster)", Resource: "storageclass/" + stringifyLookup(item, "metadata.name"), Value: p, Message: "Azure in-tree provisioner is not AKS Automatic compatible"}}, nil
}

func runSC002Expansion(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if value, ok := readBool(item, "allowVolumeExpansion"); ok && value {
		return nil, nil
	}
	return []Finding{{Namespace: "(cluster)", Resource: "storageclass/" + stringifyLookup(item, "metadata.name"), Value: "", Message: "StorageClass does not allow volume expansion."}}, nil
}

func runSC003(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "metadata.name") != "" {
		return nil, nil
	}
	topByNode, err := parseTopNodes()
	if err != nil {
		return nil, nil
	}
	if len(topByNode) == 0 {
		return nil, nil
	}
	var sum float64
	var count float64
	for _, top := range topByNode {
		if top.DiskPct <= 0 {
			continue
		}
		sum += top.DiskPct
		count++
	}
	if count == 0 {
		return nil, nil
	}
	avg := sum / count
	if avg <= 80 {
		return nil, nil
	}
	return []Finding{{Namespace: "(cluster)", Resource: "cluster/storage", Value: fmt.Sprintf("%.2f%%", avg), Message: "Cluster storage usage is above recommended threshold."}}, nil
}

func runPOD009(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var signals []string
	for _, statusPath := range []string{"status.containerStatuses", "status.initContainerStatuses"} {
		for _, containerStatus := range asSlice(mustResolve(item, statusPath)) {
			containerName := stringifyLookup(containerStatus, "name")
			for _, resourceStatus := range asSlice(mustResolve(containerStatus, "allocatedResourcesStatus")) {
				for _, health := range asSlice(mustResolve(resourceStatus, "resources")) {
					state := strings.TrimSpace(stringifyLookup(health, "health"))
					if state != "Unhealthy" && state != "Unknown" {
						continue
					}
					resourceName := firstNonEmpty(stringifyLookup(resourceStatus, "name"), stringifyLookup(health, "resourceName"), stringifyLookup(health, "resourceID"))
					signals = append(signals, strings.TrimSpace(containerName+" "+resourceName+" "+state))
				}
			}
		}
	}
	if len(signals) == 0 {
		return nil, nil
	}
	sort.Strings(signals)
	return []Finding{{Namespace: namespaceOf(item), Resource: "pod/" + stringifyLookup(item, "metadata.name"), Value: strings.Join(uniqueStrings(signals), "; "), Message: "Pod has allocated device resources reporting Unhealthy or Unknown."}}, nil
}

func runPROM006(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	client, err := newPrometheusClient()
	if err != nil {
		return nil, nil
	}
	now := currentRuntime.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	start := now.Add(-7 * 24 * time.Hour)
	// Coverage check: try query candidates in order, use first that returns data.
	// Avoids compound OR expressions that can be rejected by GMP when metric names don't exist.
	coverageCandidates := []string{
		`(1 - avg(rate(node_cpu_seconds_total{mode="idle"}[5m]))) * 100`,
		`(1 - avg(rate(kubernetes_io:anthos_node_cpu_seconds_total{mode="idle"}[5m]))) * 100`,
		`sum(rate(container_cpu_usage_seconds_total{container!="",pod!=""}[5m])) / sum(machine_cpu_cores) * 100`,
	}
	var coverage []prom.Result
	for _, q := range coverageCandidates {
		s, e := client.QueryRange(q, start.Format(time.RFC3339), now.Format(time.RFC3339), "6h", int(numberThreshold("prometheus_query_retries", 2)), int(numberThreshold("prometheus_retry_delay_seconds", 2)))
		if e == nil && len(s) > 0 {
			coverage = s
			break
		}
	}
	coverageDays := maxCoverageDays(coverage)
	if coverageDays < 6.9 {
		return []Finding{{Namespace: "(cluster)", Resource: "prometheus/node-sizing", Value: fmt.Sprintf("%.2f", coverageDays), Message: "Insufficient Prometheus history for node sizing recommendations"}}, nil
	}
	cpuCandidates := []string{
		`quantile_over_time(0.95, ((1 - avg by(instance)(rate(node_cpu_seconds_total{mode="idle"}[5m]))) * 100)[7d:15m])`,
		`quantile_over_time(0.95, ((1 - avg by(instance)(rate(kubernetes_io:anthos_node_cpu_seconds_total{mode="idle"}[5m]))) * 100)[7d:15m])`,
		`quantile_over_time(0.95, (sum by(node)(rate(container_cpu_usage_seconds_total{container!="",pod!=""}[5m])) / on(node) machine_cpu_cores * 100)[7d:15m])`,
	}
	var cpuSeries []prom.Result
	for _, q := range cpuCandidates {
		s, e := client.Query(q, int(numberThreshold("prometheus_query_retries", 2)), int(numberThreshold("prometheus_retry_delay_seconds", 2)))
		if e == nil && len(s) > 0 {
			cpuSeries = s
			break
		}
	}
	memCandidates := []string{
		`quantile_over_time(0.95, ((1 - (node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes)) * 100)[7d:15m])`,
		`quantile_over_time(0.95, ((1 - (kubernetes_io:anthos_node_memory_MemAvailable_bytes / kubernetes_io:anthos_node_memory_MemTotal_bytes)) * 100)[7d:15m])`,
		`quantile_over_time(0.95, (sum by(node)(container_memory_working_set_bytes{container!="",pod!=""}) / on(node) machine_memory_bytes * 100)[7d:15m])`,
	}
	var memSeries []prom.Result
	for _, q := range memCandidates {
		s, e := client.Query(q, int(numberThreshold("prometheus_query_retries", 2)), int(numberThreshold("prometheus_retry_delay_seconds", 2)))
		if e == nil && len(s) > 0 {
			memSeries = s
			break
		}
	}
	nodes, err := getCachedItems(cache, "nodes")
	if err != nil {
		return nil, err
	}
	downCPU := numberThreshold("node_sizing_downsize_cpu_p95", 35)
	downMem := numberThreshold("node_sizing_downsize_mem_p95", 40)
	upCPU := numberThreshold("node_sizing_upsize_cpu_p95", 80)
	upMem := numberThreshold("node_sizing_upsize_mem_p95", 85)
	var findings []Finding
	for _, node := range nodes {
		name := stringifyLookup(node, "metadata.name")
		aliases := nodeAliases(node)
		cpu := findPromMetricValue(cpuSeries, name, aliases)
		mem := findPromMetricValue(memSeries, name, aliases)
		if cpu == nil && mem == nil {
			continue
		}
		switch {
		case (cpu != nil && *cpu >= upCPU) || (mem != nil && *mem >= upMem):
			findings = append(findings, Finding{Namespace: "(cluster)", Resource: "node/" + name, Value: fmt.Sprintf("cpu_p95=%.2f mem_p95=%.2f", valueOrZero(cpu), valueOrZero(mem)), Message: "Saturated"})
		case cpu != nil && mem != nil && *cpu <= downCPU && *mem <= downMem:
			findings = append(findings, Finding{Namespace: "(cluster)", Resource: "node/" + name, Value: fmt.Sprintf("cpu_p95=%.2f mem_p95=%.2f", *cpu, *mem), Message: "Underutilized"})
		}
	}
	return findings, nil
}

func runPROM007(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	client, err := newPrometheusClient()
	if err != nil {
		return nil, nil
	}
	now := currentRuntime.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	start := now.Add(-7 * 24 * time.Hour)
	coverage, err := client.QueryRange(`(sum(rate(container_cpu_usage_seconds_total{container!="",pod!=""}[5m])) * 1000) or (sum(rate(kubernetes_io:anthos_container_cpu_usage_seconds_total{container!="",pod!=""}[5m])) * 1000)`, start.Format(time.RFC3339), now.Format(time.RFC3339), "6h", int(numberThreshold("prometheus_query_retries", 2)), int(numberThreshold("prometheus_retry_delay_seconds", 2)))
	coverageDays := maxCoverageDays(coverage)
	if err != nil || coverageDays < 6.9 {
		return []Finding{{Namespace: "(cluster)", Resource: "prometheus/pod-sizing", Value: fmt.Sprintf("%.2f", coverageDays), Message: "Insufficient Prometheus history for pod sizing recommendations"}}, nil
	}
	cpuSeries, err := client.Query(`(quantile_over_time(0.95, (sum by(namespace,pod,container) (rate(container_cpu_usage_seconds_total{container!="",container!="POD",pod!=""}[5m])) * 1000)[7d:15m])) or (quantile_over_time(0.95, (sum by(namespace,pod,container) (rate(kubernetes_io:anthos_container_cpu_usage_seconds_total{container!="",container!="POD",pod!=""}[5m])) * 1000)[7d:15m]))`, int(numberThreshold("prometheus_query_retries", 2)), int(numberThreshold("prometheus_retry_delay_seconds", 2)))
	if err != nil {
		return nil, err
	}
	memSeries, err := client.Query(`(quantile_over_time(0.95, (max by(namespace,pod,container) (container_memory_working_set_bytes{container!="",container!="POD",pod!=""}) / 1024 / 1024)[7d:15m])) or (quantile_over_time(0.95, (max by(namespace,pod,container) (kubernetes_io:anthos_container_memory_working_set_bytes{container!="",container!="POD",pod!=""}) / 1024 / 1024)[7d:15m]))`, int(numberThreshold("prometheus_query_retries", 2)), int(numberThreshold("prometheus_retry_delay_seconds", 2)))
	if err != nil {
		return nil, err
	}
	cpuMap := metricMapByKey(cpuSeries)
	memMap := metricMapByKey(memSeries)
	targetCPU := numberThreshold("pod_sizing_target_cpu_utilization", 65)
	targetMem := numberThreshold("pod_sizing_target_mem_utilization", 75)
	cpuFloor := numberThreshold("pod_sizing_cpu_request_floor_mcores", 25)
	memFloor := numberThreshold("pod_sizing_mem_request_floor_mib", 128)
	memBuffer := numberThreshold("pod_sizing_mem_limit_buffer_percent", 20)
	pods, err := getCachedItems(cache, "pods")
	if err != nil {
		return nil, err
	}
	var findings []Finding
	for _, pod := range pods {
		ns := namespaceOf(pod)
		podName := stringifyLookup(pod, "metadata.name")
		for _, c := range containersOnly(pod) {
			name := stringifyLookup(c, "name")
			key := ns + "|" + podName + "|" + name
			cpuP95, hasCPU := cpuMap[key]
			memP95, hasMem := memMap[key]
			if !hasCPU && !hasMem {
				continue
			}
			cpuReq := cpuMillicores(stringifyLookup(c, "resources.requests.cpu"))
			memReq := memoryMi(stringifyLookup(c, "resources.requests.memory"))
			memLim := memoryMi(stringifyLookup(c, "resources.limits.memory"))
			recCPU := maxFloat(cpuFloor, ceilStep(cpuP95/targetCPU*100, 10))
			recMem := maxFloat(memFloor, ceilStep(memP95/targetMem*100, 16))
			recMemLimit := ceilStep(recMem*(1+(memBuffer/100)), 1)
			cpuNeeds := !approxWithin(cpuReq, recCPU, 0.8, 1.25)
			memNeeds := !approxWithin(memReq, recMem, 0.8, 1.25)
			memLimitNeeds := memLim == 0 || memLim < recMemLimit*0.9
			if !cpuNeeds && !memNeeds && !memLimitNeeds {
				continue
			}
			findings = append(findings, Finding{
				Namespace: ns,
				Resource:  "pod/" + podName,
				Value:     name,
				Message:   fmt.Sprintf("cpu_req=%0.fm cpu_rec=%0.fm mem_req=%0.fMi mem_rec=%0.fMi mem_limit=%0.fMi mem_limit_rec=%0.fMi", cpuReq, recCPU, memReq, recMem, memLim, recMemLimit),
			})
		}
	}
	return findings, nil
}

func runPROM008(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if !currentRuntime.Prometheus.Enabled {
		return nil, nil
	}
	daemonsets, err := getCachedItems(cache, "daemonsets")
	if err != nil {
		return nil, err
	}
	for _, ds := range daemonsets {
		name := strings.ToLower(stringifyLookup(ds, "metadata.name"))
		if strings.Contains(name, "node-exporter") || strings.Contains(name, "node_exporter") {
			return nil, nil
		}
	}
	return []Finding{{
		Namespace: "(cluster)",
		Resource:  "daemonset/node-exporter",
		Value:     "not found",
		Message:   "Node-exporter DaemonSet not found — node sizing (PROM006) and node-level metrics are unavailable",
	}}, nil
}

func runWRK013(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	ns := namespaceOf(item)
	podName := stringifyLookup(item, "metadata.name")
	specContainers := containersOnly(item)
	specByName := map[string]map[string]any{}
	for _, c := range specContainers {
		specByName[stringifyLookup(c, "name")] = c
	}
	var findings []Finding
	for _, cs := range asSlice(mustResolve(item, "status.containerStatuses")) {
		name := stringifyLookup(cs, "name")
		restartCount := asInt64(mustResolve(cs, "restartCount"))
		var reasons []string
		if stringifyLookup(cs, "state.waiting.reason") == "CrashLoopBackOff" {
			reasons = append(reasons, "CrashLoopBackOff")
		}
		if stringifyLookup(cs, "lastState.terminated.reason") == "OOMKilled" || stringifyLookup(cs, "state.terminated.reason") == "OOMKilled" {
			reasons = append(reasons, "OOMKilled")
		}
		if restartCount >= 5 {
			reasons = append(reasons, fmt.Sprintf("HighRestarts(%d)", restartCount))
		}
		if len(reasons) == 0 {
			continue
		}
		spec := specByName[name]
		findings = append(findings, Finding{
			Namespace: ns,
			Resource:  "pod/" + podName,
			Value:     name,
			Message:   strings.Join(reasons, ", ") + fmt.Sprintf(" cpuReq=%s cpuLimit=%s memReq=%s memLimit=%s", stringifyLookup(spec, "resources.requests.cpu"), stringifyLookup(spec, "resources.limits.cpu"), stringifyLookup(spec, "resources.requests.memory"), stringifyLookup(spec, "resources.limits.memory")),
		})
	}
	return findings, nil
}

func runWRK015(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "metadata.name") == "" {
		return runSyntheticWorkloadCheck(cache, func(workload map[string]any) []Finding {
			return spreadConstraintFindings(workload)
		})
	}
	return spreadConstraintFindings(item), nil
}

func runPOD010(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if isStaticMirrorPod(item) || isControlledPod(item) {
		return nil, nil
	}
	return []Finding{{
		Namespace: namespaceOf(item),
		Resource:  resourceRef("pod", item),
		Value:     "",
		Message:   "Pod is not managed by a workload controller",
	}}, nil
}

func runJOB003(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var issues []string
	if strings.TrimSpace(stringifyLookup(item, "spec.concurrencyPolicy")) == "" {
		issues = append(issues, "missing concurrencyPolicy")
	}
	if strings.TrimSpace(stringifyLookup(item, "spec.startingDeadlineSeconds")) == "" {
		issues = append(issues, "missing startingDeadlineSeconds")
	}
	if value := mustResolve(item, "spec.successfulJobsHistoryLimit"); value != nil && asInt64(value) == 0 {
		issues = append(issues, "successfulJobsHistoryLimit is zero")
	}
	if value := mustResolve(item, "spec.failedJobsHistoryLimit"); value != nil && asInt64(value) == 0 {
		issues = append(issues, "failedJobsHistoryLimit is zero")
	}
	if suspended, ok := readBool(item, "spec.suspend"); ok && suspended {
		issues = append(issues, "suspended")
	}
	if len(issues) == 0 {
		return nil, nil
	}
	return []Finding{{
		Namespace: namespaceOf(item),
		Resource:  resourceRef("cronjob", item),
		Value:     strings.Join(issues, ", "),
		Message:   "CronJob has risky scheduling or retention settings",
	}}, nil
}

func runWRK010(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	ns := namespaceOf(item)
	hpaName := stringifyLookup(item, "metadata.name")
	targetKind := stringifyLookup(item, "spec.scaleTargetRef.kind")
	targetName := stringifyLookup(item, "spec.scaleTargetRef.name")
	workload, err := resolveTargetWorkload(cache, ns, targetKind, targetName)
	if err != nil || workload == nil {
		return nil, err
	}
	resourceMetrics := []string{}
	for _, metric := range asSlice(mustResolve(item, "spec.metrics")) {
		if stringifyLookup(metric, "type") == "Resource" {
			name := stringifyLookup(metric, "resource.name")
			if name == "cpu" || name == "memory" {
				resourceMetrics = append(resourceMetrics, name)
			}
		}
	}
	if len(resourceMetrics) == 0 {
		return nil, nil
	}
	var findings []Finding
	for _, metricName := range resourceMetrics {
		var missing []string
		for _, c := range containersFromTemplate(workload) {
			req := stringifyLookup(c, "resources.requests."+metricName)
			if req == "" {
				missing = append(missing, stringifyLookup(c, "name"))
			}
		}
		if len(missing) == 0 {
			continue
		}
		findings = append(findings, Finding{
			Namespace: ns,
			Resource:  "hpa/" + hpaName,
			Value:     targetKind + "/" + targetName,
			Message:   fmt.Sprintf("Containers missing %s requests: %s", metricName, strings.Join(missing, ", ")),
		})
	}
	return findings, nil
}

func runWRK011(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	ns := namespaceOf(item)
	vpaName := stringifyLookup(item, "metadata.name")
	targetKind := stringifyLookup(item, "spec.targetRef.kind")
	targetName := stringifyLookup(item, "spec.targetRef.name")
	if targetKind == "" || targetName == "" {
		return nil, nil
	}
	updateMode := stringifyLookup(item, "spec.updatePolicy.updateMode")
	if updateMode == "" {
		updateMode = "Auto"
	}
	if updateMode != "Auto" && updateMode != "Recreate" {
		return nil, nil
	}
	workload, err := resolveTargetWorkload(cache, ns, targetKind, targetName)
	if err != nil || workload == nil {
		return nil, err
	}
	withRequests := false
	for _, c := range containersFromTemplate(workload) {
		if stringifyLookup(c, "resources.requests.cpu") != "" || stringifyLookup(c, "resources.requests.memory") != "" {
			withRequests = true
			break
		}
	}
	if !withRequests {
		return nil, nil
	}
	managedBy := stringifyLookup(workload, "metadata.labels.app.kubernetes.io/managed-by")
	if managedBy == "" {
		managedBy = "unknown"
	}
	isDeclarative := map[string]bool{"helm": true, "argocd": true, "flux": true, "kustomize": true, "terraform": true}[strings.ToLower(managedBy)]
	hpas, err := getCachedItems(cache, "horizontalpodautoscalers")
	if err != nil {
		return nil, err
	}
	hasHPAConflict := false
	for _, hpa := range hpas {
		if namespaceOf(hpa) != ns || stringifyLookup(hpa, "spec.scaleTargetRef.kind") != targetKind || stringifyLookup(hpa, "spec.scaleTargetRef.name") != targetName {
			continue
		}
		for _, metric := range asSlice(mustResolve(hpa, "spec.metrics")) {
			if stringifyLookup(metric, "type") == "Resource" {
				name := stringifyLookup(metric, "resource.name")
				if name == "cpu" || name == "memory" {
					hasHPAConflict = true
					break
				}
			}
		}
		if hasHPAConflict {
			break
		}
	}
	if !isDeclarative && !hasHPAConflict {
		return nil, nil
	}
	reasons := []string{}
	if isDeclarative {
		reasons = append(reasons, "Declarative manager detected ("+managedBy+")")
	}
	if hasHPAConflict {
		reasons = append(reasons, "HPA also scales this target via CPU/memory metrics")
	}
	return []Finding{{Namespace: ns, Resource: "verticalpodautoscaler/" + vpaName, Value: targetKind + "/" + targetName, Message: strings.Join(reasons, "; ")}}, nil
}

func runWRK012(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "metadata.name") != "" {
		return nil, nil
	}
	workloads, err := allTemplateWorkloads(cache)
	if err != nil {
		return nil, err
	}
	pdbs, err := getCachedItems(cache, "poddisruptionbudgets")
	if err != nil {
		return nil, err
	}
	var findings []Finding
	for _, w := range workloads {
		replicas := asInt64(mustResolve(w, "spec.replicas"))
		if replicas == 0 {
			replicas = 1
		}
		if replicas < 2 {
			continue
		}
		ns := namespaceOf(w)
		labels := mustResolve(w, "spec.template.metadata.labels")
		matching := []map[string]any{}
		for _, p := range pdbs {
			if namespaceOf(p) == ns && selectorMatchesLabels(mustResolve(p, "spec.selector.matchLabels"), labels) {
				matching = append(matching, p)
			}
		}
		workloadRef := stringifyLookup(w, "kind") + "/" + stringifyLookup(w, "metadata.name")
		if len(matching) == 0 {
			findings = append(findings, Finding{Namespace: ns, Resource: strings.ToLower(stringifyLookup(w, "kind")) + "/" + stringifyLookup(w, "metadata.name"), Value: fmt.Sprintf("%d", replicas), Message: "No matching PDB for replicated workload"})
			continue
		}
		for _, p := range matching {
			minRaw := fmt.Sprint(mustResolve(p, "spec.minAvailable"))
			maxRaw := fmt.Sprint(mustResolve(p, "spec.maxUnavailable"))
			minVal := resolveIntOrPercent(mustResolve(p, "spec.minAvailable"), replicas)
			maxVal := resolveIntOrPercent(mustResolve(p, "spec.maxUnavailable"), replicas)
			var issues []string
			if minVal != nil && *minVal >= replicas {
				issues = append(issues, "minAvailable may be too strict for disruptions")
			}
			if maxVal != nil && *maxVal <= 0 {
				issues = append(issues, "maxUnavailable blocks voluntary disruption")
			}
			if maxVal != nil && *maxVal >= replicas {
				issues = append(issues, "maxUnavailable may be too permissive")
			}
			if len(issues) == 0 {
				continue
			}
			setting := "unset"
			if minRaw != "<nil>" {
				setting = "minAvailable=" + minRaw
			} else if maxRaw != "<nil>" {
				setting = "maxUnavailable=" + maxRaw
			}
			findings = append(findings, Finding{Namespace: ns, Resource: workloadRef, Value: stringifyLookup(p, "metadata.name") + " " + setting, Message: strings.Join(issues, "; ")})
		}
	}
	return findings, nil
}

func runCFG001(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	name := strings.TrimSpace(stringifyLookup(item, "metadata.name"))
	if strings.HasPrefix(name, "sh.helm.release.v1.") || name == "kube-root-ca.crt" {
		return nil, nil
	}

	used, err := usedConfigMaps(cache)
	if err != nil {
		return nil, err
	}
	if used[name] {
		return nil, nil
	}

	return []Finding{{
		Namespace: namespaceOf(item),
		Resource:  "configmap/" + name,
		Value:     "-",
		Message:   "ConfigMap is not used by any workloads or services.",
	}}, nil
}

func isIgnoredDuplicateConfigMapName(name string) bool {
	return name == "kube-root-ca.crt" || name == "kube-root-ca" || name == "istio-ca-root"
}

func runCFG002(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	name := strings.TrimSpace(stringifyLookup(item, "metadata.name"))
	if isIgnoredDuplicateConfigMapName(name) {
		return nil, nil
	}
	all, err := getCachedItems(cache, "configmaps")
	if err != nil {
		return nil, err
	}
	var namespaces []string
	for _, cm := range all {
		cmName := strings.TrimSpace(stringifyLookup(cm, "metadata.name"))
		if cmName == name && !isIgnoredDuplicateConfigMapName(cmName) {
			namespaces = append(namespaces, namespaceOf(cm))
		}
	}
	if len(namespaces) <= 1 {
		return nil, nil
	}
	sort.Strings(namespaces)
	return []Finding{{
		Namespace: "-",
		Resource:  "configmap/" + name,
		Value:     "-",
		Message:   "Found in namespaces: " + strings.Join(namespaces, ", "),
	}}, nil
}

func runCFG003(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	data, _ := mustResolve(item, "data").(map[string]any)
	size := 0
	for _, v := range data {
		size += len(fmt.Sprint(v))
	}
	if size <= 1048576 {
		return nil, nil
	}
	return []Finding{{
		Namespace: namespaceOf(item),
		Resource:  "configmap/" + stringifyLookup(item, "metadata.name"),
		Value:     fmt.Sprintf("%d bytes", size),
		Message:   "ConfigMap exceeds 1 MiB",
	}}, nil
}

func runWRK016(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "metadata.name") == "" {
		return runSyntheticWorkloadCheck(cache, recommendedLabelFindings)
	}
	return recommendedLabelFindings(item), nil
}

func runNS001(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	ns := stringifyLookup(item, "metadata.name")
	switch ns {
	case "default", "kube-system", "kube-public", "kube-node-lease":
		return nil, nil
	}
	pods, err := getCachedItems(cache, "pods")
	if err != nil {
		return nil, err
	}
	hasPods := false
	for _, pod := range pods {
		if namespaceOf(pod) == ns {
			hasPods = true
			break
		}
	}
	if hasPods {
		return nil, nil
	}

	resourceKinds := []string{"secrets", "persistentvolumeclaims", "services", "configmaps", "deployments", "statefulsets", "daemonsets"}
	hasOther := false
	for _, kind := range resourceKinds {
		items, err := getCachedItems(cache, kind)
		if err != nil {
			return nil, err
		}
		for _, candidate := range items {
			if namespaceOf(candidate) == ns {
				hasOther = true
				break
			}
		}
		if hasOther {
			break
		}
	}

	status := "📂 Empty"
	issue := "No pods and no major resources"
	if hasOther {
		status = "⚠️ Partial"
		issue = "No pods, but other resources exist"
	}
	return []Finding{{
		Namespace: ns,
		Resource:  "namespace/" + ns,
		Value:     status,
		Message:   issue,
	}}, nil
}

func runNS002(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	ns := stringifyLookup(item, "metadata.name")
	quotas, err := getCachedItems(cache, "resourcequotas")
	if err != nil {
		return nil, err
	}
	var matches []map[string]any
	for _, q := range quotas {
		if namespaceOf(q) == ns {
			matches = append(matches, q)
		}
	}
	if len(matches) == 0 {
		return []Finding{{Namespace: ns, Resource: "namespace/" + ns, Value: "", Message: "❌ No ResourceQuota"}}, nil
	}
	hasCPU, hasMemory, hasPods := false, false, false
	for _, q := range matches {
		hard, _ := mustResolve(q, "status.hard").(map[string]any)
		for key := range hard {
			switch key {
			case "requests.cpu", "limits.cpu":
				hasCPU = true
			case "requests.memory", "limits.memory":
				hasMemory = true
			case "pods":
				hasPods = true
			}
		}
	}
	if hasCPU && hasMemory && hasPods {
		return nil, nil
	}
	var missing []string
	if !hasCPU {
		missing = append(missing, "CPU")
	}
	if !hasMemory {
		missing = append(missing, "Memory")
	}
	if !hasPods {
		missing = append(missing, "Pods")
	}
	return []Finding{{Namespace: ns, Resource: "namespace/" + ns, Value: "", Message: "⚠️ Missing: " + strings.Join(missing, ", ")}}, nil
}

func runNS003(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	ns := stringifyLookup(item, "metadata.name")
	limitRanges, err := getCachedItems(cache, "limitranges")
	if err != nil {
		return nil, err
	}
	for _, lr := range limitRanges {
		if namespaceOf(lr) == ns {
			return nil, nil
		}
	}
	return []Finding{{Namespace: ns, Resource: "namespace/" + ns, Value: "", Message: "❌ No LimitRange"}}, nil
}

func runNS004(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if namespaceOf(item) != "default" {
		return nil, nil
	}
	return []Finding{{Namespace: "default", Resource: "pod/" + stringifyLookup(item, "metadata.name"), Value: "", Message: "Pod is running in the default namespace"}}, nil
}

func runPOD001(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	restarts := int64(0)
	for _, st := range asSlice(mustResolve(item, "status.containerStatuses")) {
		restarts += asInt64(mustResolve(st, "restartCount"))
	}
	status := ""
	switch {
	case restarts > 10:
		status = "Critical"
	case restarts > 3:
		status = "Warning"
	default:
		return nil, nil
	}
	return []Finding{{Namespace: namespaceOf(item), Resource: "pod/" + stringifyLookup(item, "metadata.name"), Value: fmt.Sprintf("%d", restarts), Message: status}}, nil
}

func runPOD002(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "status.phase") != "Running" {
		return nil, nil
	}
	start := parseTime(stringifyLookup(item, "status.startTime"))
	if start.IsZero() {
		return nil, nil
	}
	ageDays := int(time.Since(start).Hours() / 24)
	status := ""
	switch {
	case ageDays > 30:
		status = "Critical"
	case ageDays > 15:
		status = "Warning"
	default:
		return nil, nil
	}
	return []Finding{{Namespace: namespaceOf(item), Resource: "pod/" + stringifyLookup(item, "metadata.name"), Value: fmt.Sprintf("%d", ageDays), Message: status}}, nil
}

func runPOD006(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	name := stringifyLookup(item, "metadata.name")
	if !strings.Contains(name, "debugger") {
		return nil, nil
	}
	return []Finding{{Namespace: namespaceOf(item), Resource: "pod/" + name, Value: stringifyLookup(item, "spec.nodeName"), Message: stringifyLookup(item, "status.phase")}}, nil
}

func runPOD007(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	podName := stringifyLookup(item, "metadata.name")
	var findings []Finding
	for _, c := range appendContainerSets(item) {
		image := strings.TrimSpace(stringifyLookup(c, "image"))
		if image == "" {
			continue
		}
		if strings.Contains(image, "@sha256:") {
			continue
		}
		lastSlash := strings.LastIndex(image, "/")
		tagIdx := strings.LastIndex(image, ":")
		missingTag := tagIdx <= lastSlash
		latest := strings.HasSuffix(image, ":latest")
		if !missingTag && !latest {
			continue
		}
		reason := "Image omits explicit tag"
		if latest {
			reason = "Image uses latest tag"
		}
		findings = append(findings, Finding{
			Namespace: namespaceOf(item),
			Resource:  "pod/" + podName,
			Value:     image,
			Message:   fmt.Sprintf("Container %s: %s", stringifyLookup(c, "name"), reason),
		})
	}
	return findings, nil
}

func runPOD008(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	value := mustResolve(item, "spec.automountServiceAccountToken")
	if flag, ok := value.(bool); ok && !flag {
		return nil, nil
	}
	displayValue := "not set (defaults to true)"
	if value != nil {
		displayValue = fmt.Sprint(value)
	}
	return []Finding{{
		Namespace: namespaceOf(item),
		Resource:  "pod/" + stringifyLookup(item, "metadata.name"),
		Value:     displayValue,
		Message:   "Pod automounts API credentials",
	}}, nil
}

func runPOD014(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var findings []Finding
	for _, container := range containersIncludingInit(item) {
		limits, _ := mustResolve(container, "resources.limits").(map[string]any)
		if len(limits) > 0 {
			continue
		}
		findings = append(findings, Finding{
			Namespace: namespaceOf(item),
			Resource:  resourceRef("pod", item),
			Value:     stringifyLookup(container, "name"),
			Message:   "Container has no resource limits",
		})
	}
	return findings, nil
}

func runCFG006(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	name := stringifyLookup(item, "metadata.name")
	namespace := namespaceOf(item)
	if name != "coredns" && !(namespace == "kube-system" && strings.Contains(strings.ToLower(name), "coredns")) {
		return nil, nil
	}
	corefile := stringifyLookup(item, "data.Corefile")
	if strings.TrimSpace(corefile) == "" {
		return nil, nil
	}

	var findings []Finding
	for _, raw := range strings.Split(corefile, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lower := strings.ToLower(line)
		reason := ""
		switch {
		case strings.HasPrefix(lower, "rewrite "):
			reason = "CoreDNS rewrite rule can redirect service names"
		case strings.HasPrefix(lower, "hosts "):
			reason = "CoreDNS hosts block can override DNS answers"
		case strings.HasPrefix(lower, "proxy "):
			reason = "CoreDNS proxy plugin can redirect DNS lookups"
		case strings.HasPrefix(lower, "forward . ") && !strings.Contains(lower, "/etc/resolv.conf"):
			reason = "CoreDNS forwards all unresolved names to a custom upstream"
		}
		if reason != "" {
			findings = append(findings, Finding{Namespace: namespace, Resource: "configmap/" + name, Value: line, Message: reason})
		}
	}
	return findings, nil
}

func runCFG007(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var findings []Finding
	for _, container := range allContainers(item) {
		seen := map[string]bool{}
		duplicates := map[string]bool{}
		for _, env := range asSlice(mustResolve(container, "env")) {
			envName := stringifyLookup(env, "name")
			if envName == "" {
				continue
			}
			if seen[envName] {
				duplicates[envName] = true
			}
			seen[envName] = true
		}
		if len(duplicates) == 0 {
			continue
		}
		names := make([]string, 0, len(duplicates))
		for name := range duplicates {
			names = append(names, name)
		}
		sort.Strings(names)
		findings = append(findings, Finding{Namespace: namespaceOf(item), Resource: "pod/" + stringifyLookup(item, "metadata.name"), Value: strings.Join(names, ","), Message: "Container " + stringifyLookup(container, "name") + " has duplicate environment variable keys"})
	}
	return findings, nil
}

func runCFG008(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var findings []Finding
	for _, kind := range []string{"pods", "deployments", "statefulsets", "daemonsets", "jobs", "cronjobs"} {
		items, err := getCachedItems(cache, kind)
		if err != nil {
			return nil, err
		}
		for _, resource := range items {
			path := "spec.serviceAccount"
			if kind != "pods" {
				path = "spec.template.spec.serviceAccount"
			}
			if kind == "cronjobs" {
				path = "spec.jobTemplate.spec.template.spec.serviceAccount"
			}
			value := stringifyLookup(resource, path)
			namePath := strings.TrimSuffix(path, "serviceAccount") + "serviceAccountName"
			if value == "" || value == stringifyLookup(resource, namePath) {
				continue
			}
			findings = append(findings, Finding{Namespace: namespaceOf(resource), Resource: workloadResourceRef(resource), Value: value, Message: "Deprecated serviceAccount field is set; use serviceAccountName"})
		}
	}
	return findings, nil
}

func runJOB001(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	start := parseTime(stringifyLookup(item, "status.startTime"))
	if start.IsZero() || time.Since(start) <= 2*time.Hour || jobComplete(item) {
		return nil, nil
	}
	return []Finding{{Namespace: namespaceOf(item), Resource: "job/" + stringifyLookup(item, "metadata.name"), Value: fmt.Sprintf("%d", int(time.Since(start).Hours())), Message: "🟡 Stuck"}}, nil
}

func runJOB002(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	failed := asInt64(mustResolve(item, "status.failed"))
	succeeded := asInt64(mustResolve(item, "status.succeeded"))
	start := parseTime(stringifyLookup(item, "status.startTime"))
	if failed == 0 || succeeded > 0 || start.IsZero() || time.Since(start) <= 2*time.Hour {
		return nil, nil
	}
	return []Finding{{Namespace: namespaceOf(item), Resource: "job/" + stringifyLookup(item, "metadata.name"), Value: fmt.Sprintf("%d", failed), Message: "🔴 Failed"}}, nil
}

func runWRK001(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	desired := asInt64(mustResolve(item, "status.desiredNumberScheduled"))
	ready := asInt64(mustResolve(item, "status.numberReady"))
	if desired == ready {
		return nil, nil
	}
	return []Finding{{Namespace: namespaceOf(item), Resource: "daemonset/" + stringifyLookup(item, "metadata.name"), Value: fmt.Sprintf("%d/%d", ready, desired), Message: "DaemonSet is not running on all desired nodes."}}, nil
}

func runWRK002(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	desired := asInt64(mustResolve(item, "spec.replicas"))
	if desired == 0 {
		desired = 1
	}
	available := asInt64(mustResolve(item, "status.availableReplicas"))
	if available >= desired {
		return nil, nil
	}
	return []Finding{{Namespace: namespaceOf(item), Resource: "deployment/" + stringifyLookup(item, "metadata.name"), Value: fmt.Sprintf("%d/%d", available, desired), Message: "Deployment has fewer available replicas than desired."}}, nil
}

func runWRK003(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	desired := asInt64(mustResolve(item, "spec.replicas"))
	if desired == 0 {
		desired = 1
	}
	ready := asInt64(mustResolve(item, "status.readyReplicas"))
	if ready >= desired {
		return nil, nil
	}
	return []Finding{{Namespace: namespaceOf(item), Resource: "statefulset/" + stringifyLookup(item, "metadata.name"), Value: fmt.Sprintf("%d/%d", ready, desired), Message: "StatefulSet has fewer ready replicas than desired."}}, nil
}

func runWRK004(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	ns := namespaceOf(item)
	targetKind := stringifyLookup(item, "spec.scaleTargetRef.kind")
	targetName := stringifyLookup(item, "spec.scaleTargetRef.name")
	targetRef := targetKind + "/" + targetName

	var findings []Finding
	if !hpaTargetExists(cache, ns, targetKind, targetName) {
		findings = append(findings, Finding{Namespace: ns, Resource: "hpa/" + stringifyLookup(item, "metadata.name"), Value: targetRef, Message: "❌ Target not found"})
		return findings, nil
	}
	if len(asSlice(mustResolve(item, "status.currentMetrics"))) == 0 {
		findings = append(findings, Finding{Namespace: ns, Resource: "hpa/" + stringifyLookup(item, "metadata.name"), Value: targetRef, Message: "❌ No metrics available"})
	}
	for _, c := range asSlice(mustResolve(item, "status.conditions")) {
		typ := stringifyLookup(c, "type")
		if stringifyLookup(c, "status") != "False" {
			continue
		}
		switch typ {
		case "AbleToScale":
			findings = append(findings, Finding{Namespace: ns, Resource: "hpa/" + stringifyLookup(item, "metadata.name"), Value: targetRef, Message: "⚠️ Scaling disabled: " + stringifyLookup(c, "reason")})
		case "ScalingActive":
			findings = append(findings, Finding{Namespace: ns, Resource: "hpa/" + stringifyLookup(item, "metadata.name"), Value: targetRef, Message: "⚠️ Scaling inactive: " + stringifyLookup(c, "reason")})
		}
	}
	current := asInt64(mustResolve(item, "status.currentReplicas"))
	desired := asInt64(mustResolve(item, "status.desiredReplicas"))
	if current != 0 && desired != 0 && current != desired {
		findings = append(findings, Finding{Namespace: ns, Resource: "hpa/" + stringifyLookup(item, "metadata.name"), Value: fmt.Sprintf("%d → %d", current, desired), Message: "⚠️ Scaling mismatch"})
	}
	return findings, nil
}

func runWRK005(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "metadata.name") == "" {
		return runSyntheticWorkloadCheck(cache, func(workload map[string]any) []Finding {
			return runWorkloadResourceRequirement(workload, "request", false)
		})
	}
	return runWorkloadResourceRequirement(item, "request", false), nil
}

func runWRK014(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "metadata.name") == "" {
		return runSyntheticWorkloadCheck(cache, func(workload map[string]any) []Finding {
			return runWorkloadResourceRequirement(workload, "limit", true)
		})
	}
	return runWorkloadResourceRequirement(item, "limit", true), nil
}

func runWRK006(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "metadata.name") == "" {
		pdbs, err := getCachedItems(cache, "poddisruptionbudgets")
		if err != nil {
			return nil, err
		}
		var findings []Finding
		for _, pdb := range pdbs {
			rows, err := runWRK006(check, pdb, cache)
			if err != nil {
				return nil, err
			}
			findings = append(findings, rows...)
		}
		return dedupeFindings(findings), nil
	}
	ns := namespaceOf(item)
	name := stringifyLookup(item, "metadata.name")
	var findings []Finding
	if asInt64(mustResolve(item, "status.expectedPods")) == 0 {
		findings = append(findings, Finding{Namespace: ns, Resource: "poddisruptionbudget/" + name, Value: name, Message: "⚠️ Matches 0 pods"})
	}
	if weak := weakPDB(item); weak != "" {
		findings = append(findings, Finding{Namespace: ns, Resource: "poddisruptionbudget/" + name, Value: name, Message: weak})
	}
	deployments, err := getCachedItems(cache, "deployments")
	if err != nil {
		return nil, err
	}
	statefulsets, err := getCachedItems(cache, "statefulsets")
	if err != nil {
		return nil, err
	}
	pdbs, err := getCachedItems(cache, "poddisruptionbudgets")
	if err != nil {
		return nil, err
	}
	for _, workload := range append(deployments, statefulsets...) {
		if namespaceOf(workload) != ns {
			continue
		}
		labels, _ := mustResolve(workload, "spec.template.metadata.labels").(map[string]any)
		if len(labels) == 0 {
			continue
		}
		matched := false
		for _, pdb := range pdbs {
			if namespaceOf(pdb) == ns && selectorMatchesLabels(mustResolve(pdb, "spec.selector.matchLabels"), labels) {
				matched = true
				break
			}
		}
		if !matched {
			findings = append(findings, Finding{Namespace: ns, Resource: strings.ToLower(stringifyLookup(workload, "kind")) + "/" + stringifyLookup(workload, "metadata.name"), Value: "", Message: "❌ No matching PDB"})
		}
	}
	return findings, nil
}

func runWRK007(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "metadata.name") == "" {
		return runSyntheticWorkloadCheck(cache, runProbeCheck)
	}
	return runProbeCheck(item), nil
}

func runWRK008(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	selector := mustResolve(item, "spec.selector.matchLabels")
	if selector == nil {
		return nil, nil
	}
	pods, err := getCachedItems(cache, "pods")
	if err != nil {
		return nil, err
	}
	ns := namespaceOf(item)
	for _, pod := range pods {
		if namespaceOf(pod) == ns && selectorMatchesLabels(selector, mustResolve(pod, "metadata.labels")) {
			return nil, nil
		}
	}
	return []Finding{{Namespace: ns, Resource: "deployment/" + stringifyLookup(item, "metadata.name"), Value: "0 matching pods", Message: "Deployment selector does not match any pods"}}, nil
}

func runWRK009(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	ns := namespaceOf(item)
	name := stringifyLookup(item, "metadata.name")
	selector := mustResolve(item, "spec.selector.matchLabels")
	templateLabels := mustResolve(item, "spec.template.metadata.labels")
	var findings []Finding
	if !selectorMatchesLabels(selector, templateLabels) {
		findings = append(findings, Finding{Namespace: ns, Resource: "deployment/" + name, Value: "", Message: "Deployment selector does not match pod template labels"})
	}
	services, err := getCachedItems(cache, "services")
	if err != nil {
		return nil, err
	}
	for _, svc := range services {
		if namespaceOf(svc) != ns {
			continue
		}
		sel := mustResolve(svc, "spec.selector")
		if sel == nil || selectorMatchesLabels(sel, templateLabels) {
			continue
		}
		hasTarget := false
		for _, kind := range []string{"deployments", "pods"} {
			targets, err := getCachedItems(cache, kind)
			if err != nil {
				return nil, err
			}
			for _, target := range targets {
				labels := mustResolve(target, "metadata.labels")
				if kind == "deployments" {
					labels = mustResolve(target, "spec.template.metadata.labels")
				}
				if namespaceOf(target) == ns && selectorMatchesLabels(sel, labels) {
					hasTarget = true
					break
				}
			}
		}
		if hasTarget {
			continue
		}
		if selectorOverlaps(sel, templateLabels) {
			findings = append(findings, Finding{Namespace: ns, Resource: "deployment/" + name, Value: "service/" + stringifyLookup(svc, "metadata.name"), Message: "Service selector does not align with deployment pod labels"})
		}
	}
	return findings, nil
}

func runRBAC001(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	return rbacMisconfigFindings(cache)
}

func runRBAC002(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	return rbacOverexposureFindings(cache)
}

func runRBAC012(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var findings []Finding
	for _, resource := range []string{"roles", "clusterroles"} {
		roles, err := getCachedItems(cache, resource)
		if err != nil {
			return nil, err
		}
		for _, role := range roles {
			name := stringifyLookup(role, "metadata.name")
			labels, _ := mustResolve(role, "metadata.labels").(map[string]any)
			if strings.HasPrefix(name, "system:") || labels["kubernetes.io/bootstrapping"] == "rbac-defaults" ||
				(resource == "clusterroles" && isBuiltInClusterRole(role)) {
				continue
			}
			for _, rule := range asSlice(mustResolve(role, "rules")) {
				if containsString(asSlice(mustResolve(rule, "verbs")), "*") && containsString(asSlice(mustResolve(rule, "resources")), "*") {
					kind := "role"
					ns := namespaceOf(role)
					if resource == "clusterroles" {
						kind = "clusterrole"
						ns = "(cluster)"
					}
					findings = append(findings, Finding{Namespace: ns, Resource: kind + "/" + name, Value: "*", Message: "Role grants all verbs on all resources in an API group"})
					break
				}
			}
		}
	}
	return findings, nil
}

func runRBAC003(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	name := stringifyLookup(item, "metadata.name")
	ns := namespaceOf(item)
	if name == "default" {
		return nil, nil
	}
	used, err := usedServiceAccounts(cache)
	if err != nil {
		return nil, err
	}
	if used[ns+"/"+name] {
		return nil, nil
	}
	return []Finding{{Namespace: ns, Resource: "serviceaccount/" + name, Value: name, Message: "ServiceAccount not used by pods or RBAC bindings"}}, nil
}

func runRBAC004(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	return orphanedRoles(cache)
}

func runRBAC005(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "metadata.name") != "" {
		return nil, nil
	}
	bound, err := boundRoleRefs(cache)
	if err != nil {
		return nil, err
	}
	var findings []Finding
	clusterRoles, err := getCachedItems(cache, "clusterroles")
	if err == nil {
		for _, role := range clusterRoles {
			name := stringifyLookup(role, "metadata.name")
			if !bound["ClusterRole:"+name] || !grantsKubeletProxy(role) {
				continue
			}
			findings = append(findings, Finding{Namespace: "(cluster)", Resource: "clusterrole/" + name, Value: "nodes/proxy", Message: "ClusterRole grants kubelet proxy access; prefer fine-grained kubelet subresources where possible."})
		}
	}
	roles, err := getCachedItems(cache, "roles")
	if err == nil {
		for _, role := range roles {
			ns := namespaceOf(role)
			name := stringifyLookup(role, "metadata.name")
			if !bound["Role:"+ns+"/"+name] || !grantsKubeletProxy(role) {
				continue
			}
			findings = append(findings, Finding{Namespace: ns, Resource: "role/" + name, Value: "nodes/proxy", Message: "Role grants kubelet proxy access; prefer fine-grained kubelet subresources where possible."})
		}
	}
	return findings, nil
}

func runRBAC006(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "metadata.name") != "" {
		if !roleIsBound(item, cache) {
			return nil, nil
		}
		return dangerousRBACFindingsForRole(item), nil
	}
	bound, err := boundRoleRefs(cache)
	if err != nil {
		return nil, err
	}
	var findings []Finding
	for _, kind := range []string{"clusterroles", "roles"} {
		items, err := getCachedItems(cache, kind)
		if err != nil {
			return nil, err
		}
		for _, role := range items {
			key := "ClusterRole:" + stringifyLookup(role, "metadata.name")
			if kind == "roles" {
				key = "Role:" + namespaceOf(role) + "/" + stringifyLookup(role, "metadata.name")
			}
			if !bound[key] {
				continue
			}
			findings = append(findings, dangerousRBACFindingsForRole(role)...)
		}
	}
	return findings, nil
}

func runNODE004(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	nodes, err := getCachedItems(cache, "nodes")
	if err != nil {
		return nil, err
	}
	pods, err := getCachedItems(cache, "pods")
	if err != nil {
		return nil, err
	}

	var tolerations []any
	for _, pod := range pods {
		tolerations = append(tolerations, asSlice(mustResolve(pod, "spec.tolerations"))...)
	}

	var findings []Finding
	for _, node := range nodes {
		nodeName := stringifyLookup(node, "metadata.name")
		nodeLabels, _ := mustResolve(node, "metadata.labels").(map[string]any)
		for _, rawTaint := range asSlice(mustResolve(node, "spec.taints")) {
			taint, ok := rawTaint.(map[string]any)
			if !ok {
				continue
			}
			key := strings.TrimSpace(fmt.Sprint(taint["key"]))
			value := strings.TrimSpace(fmt.Sprint(taint["value"]))
			effect := strings.TrimSpace(fmt.Sprint(taint["effect"]))
			if strings.EqualFold(fmt.Sprint(nodeLabels["kubernetes.azure.com/mode"]), "System") &&
				key == "CriticalAddonsOnly" && value == "true" && effect == "NoSchedule" {
				continue
			}
			if key == "" || taintTolerated(key, value, effect, tolerations) {
				continue
			}
			display := key
			if value != "" && value != "<nil>" {
				display += "=" + value
			}
			if effect != "" && effect != "<nil>" {
				display += ":" + effect
			}
			findings = append(findings, Finding{Namespace: "(cluster)", Resource: "node/" + nodeName, Value: display, Message: "No current pod toleration matches this node taint"})
		}
	}
	return findings, nil
}

func runWRK022(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	hpas, err := getCachedItems(cache, "horizontalpodautoscalers")
	if err != nil {
		return nil, err
	}
	nodes, err := getCachedItems(cache, "nodes")
	if err != nil {
		return nil, err
	}
	workloads, err := cachedWorkloads(cache)
	if err != nil {
		return nil, err
	}

	var allocCPU, allocMem float64
	for _, node := range nodes {
		allocCPU += cpuMillicores(stringifyLookup(node, "status.allocatable.cpu"))
		allocMem += memoryMi(stringifyLookup(node, "status.allocatable.memory"))
	}

	var totalCPU, totalMem float64
	var findings []Finding
	for _, hpa := range hpas {
		targetName := stringifyLookup(hpa, "spec.scaleTargetRef.name")
		targetKind := stringifyLookup(hpa, "spec.scaleTargetRef.kind")
		workload := findWorkload(workloads, namespaceOf(hpa), targetKind, targetName)
		if workload == nil {
			continue
		}
		maxReplicas := asInt64(mustResolve(hpa, "spec.maxReplicas"))
		if maxReplicas <= 0 {
			continue
		}
		reqCPU, reqMem := workloadRequestTotals(workload)
		burstCPU := reqCPU * float64(maxReplicas)
		burstMem := reqMem * float64(maxReplicas)
		totalCPU += burstCPU
		totalMem += burstMem
		var parts []string
		if allocCPU > 0 && burstCPU >= allocCPU {
			parts = append(parts, fmt.Sprintf("CPU burst %.0fm >= cluster allocatable %.0fm", burstCPU, allocCPU))
		}
		if allocMem > 0 && burstMem >= allocMem {
			parts = append(parts, fmt.Sprintf("memory burst %.0fMi >= cluster allocatable %.0fMi", burstMem, allocMem))
		}
		if len(parts) == 0 {
			continue
		}
		findings = append(findings, Finding{Namespace: namespaceOf(hpa), Resource: "horizontalpodautoscaler/" + stringifyLookup(hpa, "metadata.name"), Value: fmt.Sprintf("maxReplicas=%d", maxReplicas), Message: strings.Join(parts, "; ")})
	}

	var clusterParts []string
	if allocCPU > 0 && totalCPU >= allocCPU {
		clusterParts = append(clusterParts, fmt.Sprintf("all HPA CPU burst %.0fm >= cluster allocatable %.0fm", totalCPU, allocCPU))
	}
	if allocMem > 0 && totalMem >= allocMem {
		clusterParts = append(clusterParts, fmt.Sprintf("all HPA memory burst %.0fMi >= cluster allocatable %.0fMi", totalMem, allocMem))
	}
	if len(clusterParts) > 0 {
		findings = append(findings, Finding{Namespace: "(cluster)", Resource: "cluster/hpa-burst", Value: "all HPAs", Message: strings.Join(clusterParts, "; ")})
	}
	return findings, nil
}

func runWRK023(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	pdbs, err := getCachedItems(cache, "poddisruptionbudgets")
	if err != nil {
		return nil, err
	}
	workloads, err := cachedWorkloads(cache)
	if err != nil {
		return nil, err
	}

	var findings []Finding
	for _, workload := range workloads {
		labels := mustResolve(workload, "spec.template.metadata.labels")
		if labels == nil {
			continue
		}
		var matched []string
		for _, pdb := range pdbs {
			if namespaceOf(pdb) != namespaceOf(workload) {
				continue
			}
			if labelSelectorMatches(mustResolve(pdb, "spec.selector"), labels) {
				matched = append(matched, stringifyLookup(pdb, "metadata.name"))
			}
		}
		if len(matched) <= 1 {
			continue
		}
		sort.Strings(matched)
		findings = append(findings, Finding{Namespace: namespaceOf(workload), Resource: strings.ToLower(stringifyLookup(workload, "kind")) + "/" + stringifyLookup(workload, "metadata.name"), Value: strings.Join(matched, ", "), Message: "Multiple PodDisruptionBudgets match this workload"})
	}
	return findings, nil
}

func runWRK024(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	pdbs, err := getCachedItems(cache, "poddisruptionbudgets")
	if err != nil {
		return nil, err
	}
	var findings []Finding
	for _, pdb := range pdbs {
		expected := asInt64(mustResolve(pdb, "status.expectedPods"))
		desired := asInt64(mustResolve(pdb, "status.desiredHealthy"))
		current := asInt64(mustResolve(pdb, "status.currentHealthy"))
		allowed := asInt64(mustResolve(pdb, "status.disruptionsAllowed"))
		if expected <= 0 {
			continue
		}
		var reasons []string
		if desired > expected {
			reasons = append(reasons, fmt.Sprintf("desiredHealthy %d > expectedPods %d", desired, expected))
		}
		if current < desired {
			reasons = append(reasons, fmt.Sprintf("currentHealthy %d < desiredHealthy %d", current, desired))
		}
		if allowed == 0 && desired >= expected {
			reasons = append(reasons, "disruptionsAllowed is 0 because desiredHealthy blocks voluntary disruption")
		}
		if len(reasons) == 0 {
			continue
		}
		findings = append(findings, Finding{Namespace: namespaceOf(pdb), Resource: "poddisruptionbudget/" + stringifyLookup(pdb, "metadata.name"), Value: fmt.Sprintf("expected=%d current=%d desired=%d allowed=%d", expected, current, desired, allowed), Message: strings.Join(reasons, "; ")})
	}
	return findings, nil
}

func runWRK025(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var findings []Finding
	for _, container := range allContainers(item) {
		readiness := mustResolve(container, "readinessProbe")
		liveness := mustResolve(container, "livenessProbe")
		if readiness == nil || liveness == nil {
			continue
		}
		readinessJSON, _ := json.Marshal(readiness)
		livenessJSON, _ := json.Marshal(liveness)
		if string(readinessJSON) == string(livenessJSON) {
			findings = append(findings, Finding{Namespace: namespaceOf(item), Resource: "pod/" + stringifyLookup(item, "metadata.name"), Value: stringifyLookup(container, "name"), Message: "Container readinessProbe and livenessProbe are identical"})
		}
	}
	return findings, nil
}

func runWRK026(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var findings []Finding
	for _, container := range allContainers(item) {
		missing := []string{}
		if stringifyLookup(container, "resources.requests.ephemeral-storage") == "" {
			missing = append(missing, "requests.ephemeral-storage")
		}
		if stringifyLookup(container, "resources.limits.ephemeral-storage") == "" {
			missing = append(missing, "limits.ephemeral-storage")
		}
		if len(missing) > 0 {
			findings = append(findings, Finding{Namespace: namespaceOf(item), Resource: "pod/" + stringifyLookup(item, "metadata.name"), Value: stringifyLookup(container, "name"), Message: "Container missing " + strings.Join(missing, ", ")})
		}
	}
	return findings, nil
}

func runWRK027(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	statefulsets, err := getCachedItems(cache, "statefulsets")
	if err != nil {
		return nil, err
	}
	services, err := getCachedItems(cache, "services")
	if err != nil {
		return nil, err
	}
	var findings []Finding
	for _, sts := range statefulsets {
		serviceName := stringifyLookup(sts, "spec.serviceName")
		if serviceName == "" {
			findings = append(findings, Finding{Namespace: namespaceOf(sts), Resource: workloadResourceRef(sts), Value: "<missing>", Message: "StatefulSet spec.serviceName is missing"})
			continue
		}
		service := serviceByName(services, namespaceOf(sts), serviceName)
		if service == nil {
			findings = append(findings, Finding{Namespace: namespaceOf(sts), Resource: workloadResourceRef(sts), Value: serviceName, Message: "StatefulSet serviceName does not match a Service"})
			continue
		}
		if stringifyLookup(service, "spec.clusterIP") != "None" {
			findings = append(findings, Finding{Namespace: namespaceOf(sts), Resource: workloadResourceRef(sts), Value: serviceName, Message: "StatefulSet serviceName should reference a headless Service with clusterIP None"})
		}
	}
	return findings, nil
}

func runWRK028(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	hpas, err := getCachedItems(cache, "horizontalpodautoscalers")
	if err != nil {
		return nil, err
	}
	var findings []Finding
	for _, hpa := range hpas {
		refKind := stringifyLookup(hpa, "spec.scaleTargetRef.kind")
		refName := stringifyLookup(hpa, "spec.scaleTargetRef.name")
		if refKind == "" || refName == "" {
			findings = append(findings, Finding{Namespace: namespaceOf(hpa), Resource: "horizontalpodautoscaler/" + stringifyLookup(hpa, "metadata.name"), Value: "spec.scaleTargetRef", Message: "HPA scaleTargetRef is incomplete"})
			continue
		}
		targetKind := hpaTargetCacheKind(refKind)
		if targetKind == "" {
			continue
		}
		if !cachedKindNameExists(cache, targetKind, namespaceOf(hpa), refName) {
			findings = append(findings, Finding{Namespace: namespaceOf(hpa), Resource: "horizontalpodautoscaler/" + stringifyLookup(hpa, "metadata.name"), Value: refKind + "/" + refName, Message: "HPA target workload was not found"})
		}
	}
	return findings, nil
}

func runWRK029(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	pdbs, err := getCachedItems(cache, "poddisruptionbudgets")
	if err != nil {
		return nil, err
	}
	var findings []Finding
	for _, pdb := range pdbs {
		policy := stringifyLookup(pdb, "spec.unhealthyPodEvictionPolicy")
		if policy == "" {
			findings = append(findings, Finding{Namespace: namespaceOf(pdb), Resource: "poddisruptionbudget/" + stringifyLookup(pdb, "metadata.name"), Value: "<missing>", Message: "PDB unhealthyPodEvictionPolicy is not explicitly set"})
			continue
		}
		if policy == "IfHealthyBudget" && asInt64(mustResolve(pdb, "status.disruptionsAllowed")) == 0 {
			findings = append(findings, Finding{Namespace: namespaceOf(pdb), Resource: "poddisruptionbudget/" + stringifyLookup(pdb, "metadata.name"), Value: policy, Message: "PDB uses IfHealthyBudget while disruptionsAllowed is 0"})
		}
	}
	return findings, nil
}

func runNET023(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	policies, err := getCachedItems(cache, "networkpolicies")
	if err != nil {
		return nil, err
	}
	pods, err := getCachedItems(cache, "pods")
	if err != nil {
		return nil, err
	}
	namespaces, err := getCachedItems(cache, "namespaces")
	if err != nil {
		return nil, err
	}

	var findings []Finding
	for _, policy := range policies {
		ns := namespaceOf(policy)
		name := stringifyLookup(policy, "metadata.name")
		if !selectorMatchesAnyPod(mustResolve(policy, "spec.podSelector"), podsInNamespaces(pods, map[string]struct{}{ns: struct{}{}})) {
			findings = append(findings, Finding{Namespace: ns, Resource: "networkpolicy/" + name, Value: "spec.podSelector", Message: "NetworkPolicy podSelector matches no pods in its namespace"})
		}
		for _, direction := range []string{"ingress", "egress"} {
			for _, rule := range asSlice(mustResolve(policy, "spec."+direction)) {
				peersPath := "from"
				if direction == "egress" {
					peersPath = "to"
				}
				for _, peer := range asSlice(mustResolve(rule, peersPath)) {
					findings = append(findings, networkPolicyPeerNoMatchFindings(policy, peer, pods, namespaces, direction)...)
				}
			}
		}
	}
	return findings, nil
}

func runNET024(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var findings []Finding
	services, err := getCachedItems(cache, "services")
	if err != nil {
		return nil, err
	}
	serviceIndex := map[string]map[string]any{}
	for _, service := range services {
		serviceIndex[namespaceOf(service)+"/"+stringifyLookup(service, "metadata.name")] = service
		if servicePubliclyExposed(service) && sensitiveAdminName(stringifyLookup(service, "metadata.name")) {
			findings = append(findings, Finding{Namespace: namespaceOf(service), Resource: "service/" + stringifyLookup(service, "metadata.name"), Value: stringifyLookup(service, "spec.type"), Message: "Sensitive service appears publicly exposed"})
		}
	}

	for _, kind := range []string{"ingresses", "gateways", "httproutes"} {
		items, err := getCachedItems(cache, kind)
		if err != nil {
			return nil, err
		}
		for _, resource := range items {
			reasons := sensitiveRoutingReasons(resource, kind, serviceIndex)
			for _, reason := range reasons {
				findings = append(findings, Finding{Namespace: namespaceOf(resource), Resource: strings.TrimSuffix(kind, "s") + "/" + stringifyLookup(resource, "metadata.name"), Value: reason, Message: "Sensitive admin interface appears exposed by routing resource"})
			}
		}
	}
	return findings, nil
}

func taintTolerated(key string, value string, effect string, tolerations []any) bool {
	for _, raw := range tolerations {
		tol, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		tolKey := strings.TrimSpace(fmt.Sprint(tol["key"]))
		tolValue := strings.TrimSpace(fmt.Sprint(tol["value"]))
		tolEffect := strings.TrimSpace(fmt.Sprint(tol["effect"]))
		operator := strings.TrimSpace(fmt.Sprint(tol["operator"]))
		if operator == "" || operator == "<nil>" {
			operator = "Equal"
		}
		if tolEffect != "" && tolEffect != "<nil>" && effect != "" && effect != "<nil>" && tolEffect != effect {
			continue
		}
		if operator == "Exists" {
			if tolKey == "" || tolKey == "<nil>" || tolKey == key {
				return true
			}
			continue
		}
		if tolKey == key && (tolValue == value || (tolValue == "<nil>" && value == "")) {
			return true
		}
	}
	return false
}

func cachedWorkloads(cache map[string][]map[string]any) ([]map[string]any, error) {
	var out []map[string]any
	for _, kind := range []string{"deployments", "statefulsets", "daemonsets", "replicasets"} {
		items, err := getCachedItems(cache, kind)
		if err != nil {
			return nil, err
		}
		out = append(out, items...)
	}
	return out, nil
}

func findWorkload(workloads []map[string]any, ns string, kind string, name string) map[string]any {
	kind = strings.ToLower(strings.TrimSpace(kind))
	name = strings.TrimSpace(name)
	for _, workload := range workloads {
		if namespaceOf(workload) != ns || stringifyLookup(workload, "metadata.name") != name {
			continue
		}
		if kind == "" || strings.ToLower(stringifyLookup(workload, "kind")) == kind {
			return workload
		}
	}
	return nil
}

func workloadRequestTotals(workload map[string]any) (float64, float64) {
	var cpu, mem float64
	for _, raw := range asSlice(mustResolve(workload, "spec.template.spec.containers")) {
		container, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		cpu += cpuMillicores(stringifyLookup(container, "resources.requests.cpu"))
		mem += memoryMi(stringifyLookup(container, "resources.requests.memory"))
	}
	return cpu, mem
}

func networkPolicyPeerNoMatchFindings(policy map[string]any, peer any, pods []map[string]any, namespaces []map[string]any, direction string) []Finding {
	if mustResolve(peer, "ipBlock") != nil {
		return nil
	}
	ns := namespaceOf(policy)
	name := stringifyLookup(policy, "metadata.name")
	namespaceSelector := mustResolve(peer, "namespaceSelector")
	podSelector := mustResolve(peer, "podSelector")

	selectedNamespaces := map[string]struct{}{}
	if namespaceSelector == nil {
		selectedNamespaces[ns] = struct{}{}
	} else {
		for _, namespace := range namespaces {
			if labelSelectorMatches(namespaceSelector, mustResolve(namespace, "metadata.labels")) {
				selectedNamespaces[stringifyLookup(namespace, "metadata.name")] = struct{}{}
			}
		}
		if len(selectedNamespaces) == 0 {
			return []Finding{{Namespace: ns, Resource: "networkpolicy/" + name, Value: direction + ".namespaceSelector", Message: "NetworkPolicy peer namespaceSelector matches no namespaces"}}
		}
	}

	if podSelector != nil && !selectorMatchesAnyPod(podSelector, podsInNamespaces(pods, selectedNamespaces)) {
		return []Finding{{Namespace: ns, Resource: "networkpolicy/" + name, Value: direction + ".podSelector", Message: "NetworkPolicy peer podSelector matches no pods"}}
	}
	return nil
}

func podsInNamespaces(pods []map[string]any, namespaces map[string]struct{}) []map[string]any {
	out := make([]map[string]any, 0, len(pods))
	for _, pod := range pods {
		if _, ok := namespaces[namespaceOf(pod)]; ok {
			out = append(out, pod)
		}
	}
	return out
}

func selectorMatchesAnyPod(selector any, pods []map[string]any) bool {
	if selectorIsEmpty(selector) {
		return len(pods) > 0
	}
	for _, pod := range pods {
		if labelSelectorMatches(selector, mustResolve(pod, "metadata.labels")) {
			return true
		}
	}
	return false
}

func selectorIsEmpty(selector any) bool {
	if selector == nil {
		return true
	}
	if values, ok := selector.(map[string]any); ok {
		if len(values) == 0 {
			return true
		}
		matchLabels, hasMatchLabels := values["matchLabels"]
		matchExpressions, hasMatchExpressions := values["matchExpressions"]
		return (!hasMatchLabels || len(asSlice(matchLabels)) == 0 && len(asMap(matchLabels)) == 0) &&
			(!hasMatchExpressions || len(asSlice(matchExpressions)) == 0)
	}
	return false
}

func asMap(value any) map[string]any {
	if values, ok := value.(map[string]any); ok {
		return values
	}
	return nil
}

func labelSelectorMatches(selector any, labels any) bool {
	if selectorIsEmpty(selector) {
		return true
	}
	labelValues, ok := labels.(map[string]any)
	if !ok {
		return false
	}
	selectorValues, ok := selector.(map[string]any)
	if !ok {
		return false
	}
	matchLabels := selectorValues
	if nested, ok := selectorValues["matchLabels"].(map[string]any); ok {
		matchLabels = nested
	}
	for key, expected := range matchLabels {
		if key == "matchLabels" || key == "matchExpressions" {
			continue
		}
		if fmt.Sprint(labelValues[key]) != fmt.Sprint(expected) {
			return false
		}
	}
	for _, expression := range asSlice(selectorValues["matchExpressions"]) {
		expr, ok := expression.(map[string]any)
		if !ok {
			continue
		}
		key := strings.TrimSpace(fmt.Sprint(expr["key"]))
		operator := strings.TrimSpace(fmt.Sprint(expr["operator"]))
		values := map[string]struct{}{}
		for _, value := range asSlice(expr["values"]) {
			values[fmt.Sprint(value)] = struct{}{}
		}
		labelValue, exists := labelValues[key]
		switch operator {
		case "In":
			if _, ok := values[fmt.Sprint(labelValue)]; !exists || !ok {
				return false
			}
		case "NotIn":
			if _, ok := values[fmt.Sprint(labelValue)]; exists && ok {
				return false
			}
		case "Exists":
			if !exists {
				return false
			}
		case "DoesNotExist":
			if exists {
				return false
			}
		}
	}
	return true
}

func getCachedItems(cache map[string][]map[string]any, kind string) ([]map[string]any, error) {
	return getItems(currentRuntime.KubeContext, currentRuntime.KubeClient, cache, kind)
}

func loadRequiredItems(cache map[string][]map[string]any, kinds ...string) error {
	for _, kind := range kinds {
		if _, err := getCachedItems(cache, kind); err != nil {
			return fmt.Errorf("load %s: %w", kind, err)
		}
	}
	return nil
}

func usedConfigMaps(cache map[string][]map[string]any) (map[string]bool, error) {
	used := map[string]bool{}
	for _, kind := range []string{"pods", "deployments", "statefulsets", "daemonsets", "cronjobs", "jobs", "replicasets"} {
		items, err := getCachedItems(cache, kind)
		if err != nil {
			continue
		}
		for _, item := range items {
			addMountedRefNames(used, item, "configMap", "configMap.name")
			addContainerRefs(used, item, "configMapKeyRef.name", "configMapRef.name")
		}
	}
	return used, nil
}

func usedSecrets(cache map[string][]map[string]any) (map[string]bool, error) {
	used := map[string]bool{}
	for _, kind := range []string{"pods", "deployments", "statefulsets", "daemonsets"} {
		items, err := getCachedItems(cache, kind)
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			ns := namespaceOf(item)
			podSpecItem := podSpecView(item)
			for _, volume := range asSlice(mustResolve(podSpecItem, "spec.volumes")) {
				if name := stringifyLookup(volume, "secret.secretName"); name != "" {
					used[ns+"/"+name] = true
					used["*/"+name] = true
				}
			}
			for _, container := range allContainers(podSpecItem) {
				for _, env := range asSlice(mustResolve(container, "env")) {
					if name := stringifyLookup(env, "valueFrom.secretKeyRef.name"); name != "" {
						used[ns+"/"+name] = true
						used["*/"+name] = true
					}
				}
				for _, envFrom := range asSlice(mustResolve(container, "envFrom")) {
					if name := stringifyLookup(envFrom, "secretRef.name"); name != "" {
						used[ns+"/"+name] = true
						used["*/"+name] = true
					}
				}
			}
		}
	}
	for _, kind := range []string{"ingresses", "serviceaccounts"} {
		items, err := getCachedItems(cache, kind)
		if err != nil {
			continue
		}
		for _, item := range items {
			ns := namespaceOf(item)
			if kind == "ingresses" {
				for _, tls := range asSlice(mustResolve(item, "spec.tls")) {
					if name := stringifyLookup(tls, "secretName"); name != "" {
						used[ns+"/"+name] = true
						used["*/"+name] = true
					}
				}
				continue
			}
			for _, secret := range asSlice(mustResolve(item, "secrets")) {
				if name := stringifyLookup(secret, "name"); name != "" {
					used[ns+"/"+name] = true
					used["*/"+name] = true
				}
			}
		}
	}
	return used, nil
}

func podSpecView(item map[string]any) map[string]any {
	templateSpec, ok := mustResolve(item, "spec.template.spec").(map[string]any)
	if !ok {
		return item
	}
	return map[string]any{
		"metadata": map[string]any{
			"namespace": namespaceOf(item),
		},
		"spec": templateSpec,
	}
}

func usedServiceAccounts(cache map[string][]map[string]any) (map[string]bool, error) {
	used := map[string]bool{}
	pods, err := getCachedItems(cache, "pods")
	if err != nil {
		return nil, err
	}
	for _, pod := range pods {
		if sa := stringifyLookup(pod, "spec.serviceAccountName"); sa != "" {
			used[namespaceOf(pod)+"/"+sa] = true
		}
	}
	for _, kind := range []string{"rolebindings", "clusterrolebindings"} {
		items, err := getCachedItems(cache, kind)
		if err != nil {
			return nil, err
		}
		for _, binding := range items {
			for _, s := range asSlice(mustResolve(binding, "subjects")) {
				if stringifyLookup(s, "kind") != "ServiceAccount" {
					continue
				}
				ns := stringifyLookup(s, "namespace")
				if ns == "" {
					ns = namespaceOf(binding)
				}
				name := stringifyLookup(s, "name")
				if ns != "" && name != "" {
					used[ns+"/"+name] = true
				}
			}
		}
	}
	return used, nil
}

func weakPDB(item map[string]any) string {
	if asInt64(mustResolve(item, "spec.minAvailable")) == 0 && stringifyLookup(item, "spec.minAvailable") != "" {
		return "⚠️ minAvailable = 0"
	}
	maxUnavailable := stringifyLookup(item, "spec.maxUnavailable")
	if maxUnavailable == "1" || maxUnavailable == "100%" {
		return "⚠️ maxUnavailable = 100%"
	}
	return ""
}

func runProbeCheck(item map[string]any) []Finding {
	ns := namespaceOf(item)
	name := stringifyLookup(item, "metadata.name")
	kind := strings.TrimSpace(stringifyLookup(item, "kind"))
	if kind == "" {
		kind = "Deployment"
	}
	var findings []Finding
	for _, c := range containersFromTemplate(item) {
		var missing []string
		if mustResolve(c, "readinessProbe") == nil {
			missing = append(missing, "readiness")
		}
		if mustResolve(c, "livenessProbe") == nil {
			missing = append(missing, "liveness")
		}
		if len(missing) == 0 {
			continue
		}
		findings = append(findings, Finding{
			Namespace: ns,
			Resource:  strings.ToLower(kind) + "/" + name,
			Value:     stringifyLookup(c, "name"),
			Message:   strings.Join(missing, ", ") + " missing",
		})
	}
	return findings
}

func runWorkloadResourceRequirement(item map[string]any, mode string, memoryOnly bool) []Finding {
	ns := namespaceOf(item)
	name := stringifyLookup(item, "metadata.name")
	kind := strings.TrimSpace(stringifyLookup(item, "kind"))
	if kind == "" {
		kind = "Pod"
	}
	var findings []Finding
	for _, c := range append(containersFromTemplate(item), initContainersFromTemplate(item)...) {
		containerType := "Container"
		if isInitContainer(item, c) {
			containerType = "InitContainer"
		}
		missing := []string{}
		if mode == "request" {
			if stringifyLookup(c, "resources.requests.cpu") == "" {
				missing = append(missing, "CPU request")
			}
			if stringifyLookup(c, "resources.requests.memory") == "" {
				missing = append(missing, "Memory request")
			}
		} else if memoryOnly {
			if stringifyLookup(c, "resources.limits.memory") == "" {
				missing = append(missing, "Memory limit")
			}
		}
		if len(missing) == 0 {
			continue
		}
		findings = append(findings, Finding{
			Namespace: ns,
			Resource:  strings.ToLower(kind) + "/" + name,
			Value:     stringifyLookup(c, "name"),
			Message:   containerType + ": " + strings.Join(missing, ", ") + " missing",
		})
	}
	return findings
}

func runSyntheticWorkloadCheck(cache map[string][]map[string]any, fn func(map[string]any) []Finding) ([]Finding, error) {
	workloads, err := allTemplateWorkloads(cache)
	if err != nil {
		return nil, err
	}
	var findings []Finding
	for _, workload := range workloads {
		findings = append(findings, fn(workload)...)
	}
	return dedupeFindings(findings), nil
}

func spreadConstraintFindings(workload map[string]any) []Finding {
	replicas := asInt64(mustResolve(workload, "spec.replicas"))
	if replicas == 0 {
		replicas = 1
	}
	if replicas <= 1 {
		return nil
	}
	podSpec := mustResolve(workload, "spec.template.spec")
	if podSpec == nil {
		return nil
	}
	required := asSlice(mustResolve(workload, "spec.template.spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution"))
	preferred := asSlice(mustResolve(workload, "spec.template.spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution"))
	spread := asSlice(mustResolve(workload, "spec.template.spec.topologySpreadConstraints"))
	if len(required) > 0 || len(preferred) > 0 || len(spread) > 0 {
		return nil
	}
	kind := stringifyLookup(workload, "kind")
	if kind == "" {
		kind = "Deployment"
	}
	return []Finding{{
		Namespace: namespaceOf(workload),
		Resource:  strings.ToLower(kind) + "/" + stringifyLookup(workload, "metadata.name"),
		Value:     fmt.Sprintf("%d", replicas),
		Message:   "Replicated workload defines neither pod anti-affinity nor topology spread constraints",
	}}
}

func allTemplateWorkloads(cache map[string][]map[string]any) ([]map[string]any, error) {
	var workloads []map[string]any
	for kind, resource := range map[string]string{
		"Deployment":  "deployments",
		"StatefulSet": "statefulsets",
		"DaemonSet":   "daemonsets",
	} {
		items, err := getCachedItems(cache, resource)
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			item["kind"] = kind
			workloads = append(workloads, item)
		}
	}
	return workloads, nil
}

func dedupeFindings(in []Finding) []Finding {
	seen := map[string]bool{}
	out := make([]Finding, 0, len(in))
	for _, finding := range in {
		key := finding.Namespace + "\x00" + finding.Resource + "\x00" + finding.Value + "\x00" + finding.Message
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, finding)
	}
	return out
}

func containersFromTemplate(item map[string]any) []map[string]any {
	return containerList(mustResolve(item, "spec.template.spec.containers"))
}

func initContainersFromTemplate(item map[string]any) []map[string]any {
	return containerList(mustResolve(item, "spec.template.spec.initContainers"))
}

func containerList(value any) []map[string]any {
	var out []map[string]any
	for _, v := range asSlice(value) {
		if m, ok := v.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func isInitContainer(item map[string]any, container map[string]any) bool {
	name := stringifyLookup(container, "name")
	for _, c := range initContainersFromTemplate(item) {
		if stringifyLookup(c, "name") == name {
			return true
		}
	}
	return false
}

func addMountedRefNames(used map[string]bool, item map[string]any, volumeField string, path string) {
	for _, volume := range asSlice(mustResolve(item, "spec.volumes")) {
		if mustResolve(volume, volumeField) != nil {
			if name := stringifyLookup(volume, path); name != "" {
				used[name] = true
			}
		}
	}
}

func addContainerRefs(used map[string]bool, item map[string]any, envPath string, envFromPath string) {
	for _, container := range allContainers(item) {
		for _, env := range asSlice(mustResolve(container, "env")) {
			if name := stringifyLookup(env, "valueFrom."+envPath); name != "" {
				used[name] = true
			}
		}
		for _, envFrom := range asSlice(mustResolve(container, "envFrom")) {
			if name := stringifyLookup(envFrom, envFromPath); name != "" {
				used[name] = true
			}
		}
	}
}

func hpaTargetExists(cache map[string][]map[string]any, ns, targetKind, targetName string) bool {
	var kind string
	switch targetKind {
	case "Deployment":
		kind = "deployments"
	case "StatefulSet":
		kind = "statefulsets"
	default:
		return false
	}
	items, err := getCachedItems(cache, kind)
	if err != nil {
		return false
	}
	for _, item := range items {
		if namespaceOf(item) == ns && stringifyLookup(item, "metadata.name") == targetName {
			return true
		}
	}
	return false
}

func selectorMatchesLabels(selector any, labelsAny any) bool {
	labels, _ := labelsAny.(map[string]any)
	sel, _ := selector.(map[string]any)
	if len(sel) == 0 {
		return false
	}
	for k, v := range sel {
		if fmt.Sprint(labels[k]) != fmt.Sprint(v) {
			return false
		}
	}
	return true
}

func selectorOverlaps(selector any, labelsAny any) bool {
	labels, _ := labelsAny.(map[string]any)
	sel, _ := selector.(map[string]any)
	if len(sel) == 0 || len(labels) == 0 {
		return false
	}
	for k, v := range sel {
		if fmt.Sprint(labels[k]) == fmt.Sprint(v) {
			return true
		}
	}
	return false
}

func jobComplete(item map[string]any) bool {
	for _, c := range asSlice(mustResolve(item, "status.conditions")) {
		if stringifyLookup(c, "type") == "Complete" && stringifyLookup(c, "status") == "True" {
			return true
		}
	}
	return false
}

func parseTime(value string) time.Time {
	if strings.TrimSpace(value) == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}
	}
	return t
}

func asInt64(value any) int64 {
	switch v := value.(type) {
	case int:
		return int64(v)
	case int32:
		return int64(v)
	case int64:
		return v
	case float64:
		return int64(v)
	case string:
		var out int64
		fmt.Sscan(v, &out)
		return out
	default:
		return 0
	}
}

func rbacMisconfigFindings(cache map[string][]map[string]any) ([]Finding, error) {
	roleBindings, err := getCachedItems(cache, "rolebindings")
	if err != nil {
		return nil, err
	}
	clusterRoleBindings, err := getCachedItems(cache, "clusterrolebindings")
	if err != nil {
		return nil, err
	}
	roles, err := getCachedItems(cache, "roles")
	if err != nil {
		return nil, err
	}
	clusterRoles, err := getCachedItems(cache, "clusterroles")
	if err != nil {
		return nil, err
	}
	namespaces, err := getCachedItems(cache, "namespaces")
	if err != nil {
		return nil, err
	}
	serviceAccounts, err := getCachedItems(cache, "serviceaccounts")
	if err != nil {
		return nil, err
	}
	nsSet := map[string]bool{}
	for _, ns := range namespaces {
		nsSet[stringifyLookup(ns, "metadata.name")] = true
	}
	roleSet := map[string]bool{}
	for _, role := range roles {
		roleSet[namespaceOf(role)+"/"+stringifyLookup(role, "metadata.name")] = true
	}
	clusterRoleSet := map[string]bool{}
	for _, role := range clusterRoles {
		clusterRoleSet[stringifyLookup(role, "metadata.name")] = true
	}
	saSet := map[string]bool{}
	for _, sa := range serviceAccounts {
		saSet[namespaceOf(sa)+"/"+stringifyLookup(sa, "metadata.name")] = true
	}
	var findings []Finding
	for _, rb := range roleBindings {
		ns := namespaceOf(rb)
		name := stringifyLookup(rb, "metadata.name")
		roleRef := mustResolve(rb, "roleRef")
		if roleRef == nil {
			findings = append(findings, Finding{Namespace: ns, Resource: "rolebinding/" + name, Value: "-", Message: "Missing roleRef in RoleBinding"})
			continue
		}
		refKind := stringifyLookup(rb, "roleRef.kind")
		refName := stringifyLookup(rb, "roleRef.name")
		if refKind == "Role" && !roleSet[ns+"/"+refName] {
			findings = append(findings, Finding{Namespace: ns, Resource: "rolebinding/" + name, Value: refName, Message: "Missing Role: " + refName})
		}
		if refKind == "ClusterRole" && !clusterRoleSet[refName] {
			findings = append(findings, Finding{Namespace: ns, Resource: "rolebinding/" + name, Value: refName, Message: "Missing ClusterRole: " + refName})
		}
		for _, subject := range asSlice(mustResolve(rb, "subjects")) {
			if stringifyLookup(subject, "kind") != "ServiceAccount" {
				continue
			}
			subjectNS := stringifyLookup(subject, "namespace")
			if subjectNS == "" {
				subjectNS = ns
			}
			if isExcludedNamespace(subjectNS) {
				continue
			}
			subjectName := stringifyLookup(subject, "name")
			if !nsSet[subjectNS] {
				findings = append(findings, Finding{Namespace: "(unknown)", Resource: "rolebinding/" + name, Value: "ServiceAccount/" + subjectName, Message: "Namespace does not exist: " + subjectNS})
			} else if !saSet[subjectNS+"/"+subjectName] {
				findings = append(findings, Finding{Namespace: subjectNS, Resource: "rolebinding/" + name, Value: "ServiceAccount/" + subjectName, Message: "ServiceAccount not found"})
			}
		}
	}
	for _, crb := range clusterRoleBindings {
		name := stringifyLookup(crb, "metadata.name")
		if mustResolve(crb, "roleRef") == nil {
			findings = append(findings, Finding{Namespace: "(cluster)", Resource: "clusterrolebinding/" + name, Value: "-", Message: "Missing roleRef in ClusterRoleBinding"})
			continue
		}
		roleName := stringifyLookup(crb, "roleRef.name")
		if roleName != "" && !clusterRoleSet[roleName] {
			findings = append(findings, Finding{Namespace: "(cluster)", Resource: "clusterrolebinding/" + name, Value: roleName, Message: "Missing ClusterRole: " + roleName})
		}
		for _, subject := range asSlice(mustResolve(crb, "subjects")) {
			if stringifyLookup(subject, "kind") != "ServiceAccount" {
				continue
			}
			subjectNS := stringifyLookup(subject, "namespace")
			subjectName := stringifyLookup(subject, "name")
			if subjectNS == "" {
				findings = append(findings, Finding{Namespace: "(cluster)", Resource: "clusterrolebinding/" + name, Value: "ServiceAccount/" + subjectName, Message: "Missing namespace in ClusterRoleBinding subject"})
				continue
			}
			if isExcludedNamespace(subjectNS) {
				continue
			}
			if !nsSet[subjectNS] {
				findings = append(findings, Finding{Namespace: "(unknown)", Resource: "clusterrolebinding/" + name, Value: "ServiceAccount/" + subjectName, Message: "Namespace does not exist: " + subjectNS})
			} else if !saSet[subjectNS+"/"+subjectName] {
				findings = append(findings, Finding{Namespace: subjectNS, Resource: "clusterrolebinding/" + name, Value: "ServiceAccount/" + subjectName, Message: "ServiceAccount not found"})
			}
		}
	}
	return findings, nil
}

func rbacOverexposureFindings(cache map[string][]map[string]any) ([]Finding, error) {
	roles, err := getCachedItems(cache, "roles")
	if err != nil {
		return nil, err
	}
	clusterRoles, err := getCachedItems(cache, "clusterroles")
	if err != nil {
		return nil, err
	}
	roleBindings, err := getCachedItems(cache, "rolebindings")
	if err != nil {
		return nil, err
	}
	clusterRoleBindings, err := getCachedItems(cache, "clusterrolebindings")
	if err != nil {
		return nil, err
	}
	wildcardRoles := map[string]bool{}
	sensitiveRoles := map[string]bool{}
	builtIn := map[string]bool{"cluster-admin": true, "admin": true, "edit": true, "view": true}
	for _, cr := range clusterRoles {
		name := stringifyLookup(cr, "metadata.name")
		if strings.HasPrefix(name, "system:") || stringifyLookup(cr, "metadata.labels.kubernetes.io/bootstrapping") == "rbac-defaults" {
			builtIn[name] = true
		}
		if roleIsWildcard(cr) {
			wildcardRoles[name] = true
		}
		if roleIsSensitive(cr) {
			sensitiveRoles[name] = true
		}
	}
	for _, r := range roles {
		key := namespaceOf(r) + "/" + stringifyLookup(r, "metadata.name")
		if roleIsWildcard(r) {
			wildcardRoles[key] = true
		}
		if roleIsSensitive(r) {
			sensitiveRoles[key] = true
		}
	}
	var findings []Finding
	for _, crb := range clusterRoleBindings {
		if isDefaultKubernetesRBACBinding(crb) {
			continue
		}
		roleName := stringifyLookup(crb, "roleRef.name")
		if roleName != "cluster-admin" && !wildcardRoles[roleName] && !sensitiveRoles[roleName] {
			continue
		}
		for _, subject := range asSlice(mustResolve(crb, "subjects")) {
			if !isReportableRBACSubject(subject, "") {
				continue
			}
			value := stringifyLookup(subject, "kind") + "/" + stringifyLookup(subject, "name")
			message := overexposureMessage(roleName, wildcardRoles[roleName], sensitiveRoles[roleName])
			if builtIn[roleName] {
				message += " (built-in)"
			}
			if stringifyLookup(subject, "kind") == "ServiceAccount" && stringifyLookup(subject, "name") == "default" {
				message += " (default ServiceAccount)"
			}
			findings = append(findings, Finding{Namespace: "🌍 Cluster-Wide", Resource: "clusterrolebinding/" + stringifyLookup(crb, "metadata.name"), Value: value, Message: message})
		}
	}
	for _, rb := range roleBindings {
		ns := namespaceOf(rb)
		roleName := stringifyLookup(rb, "roleRef.name")
		key := ns + "/" + roleName
		if roleName != "cluster-admin" && !wildcardRoles[key] && !sensitiveRoles[key] {
			continue
		}
		for _, subject := range asSlice(mustResolve(rb, "subjects")) {
			if !isReportableRBACSubject(subject, ns) {
				continue
			}
			value := stringifyLookup(subject, "kind") + "/" + stringifyLookup(subject, "name")
			message := overexposureMessage(roleName, wildcardRoles[key], sensitiveRoles[key])
			if builtIn[roleName] {
				message += " (built-in)"
			}
			if stringifyLookup(subject, "kind") == "ServiceAccount" && stringifyLookup(subject, "name") == "default" {
				message += " (default ServiceAccount)"
			}
			findings = append(findings, Finding{Namespace: ns, Resource: "rolebinding/" + stringifyLookup(rb, "metadata.name"), Value: value, Message: message})
		}
	}
	return findings, nil
}

func orphanedRoles(cache map[string][]map[string]any) ([]Finding, error) {
	roles, err := getCachedItems(cache, "roles")
	if err != nil {
		return nil, err
	}
	clusterRoles, err := getCachedItems(cache, "clusterroles")
	if err != nil {
		return nil, err
	}
	roleBindings, err := getCachedItems(cache, "rolebindings")
	if err != nil {
		return nil, err
	}
	clusterRoleBindings, err := getCachedItems(cache, "clusterrolebindings")
	if err != nil {
		return nil, err
	}
	used := map[string]bool{}
	var findings []Finding
	for _, rb := range roleBindings {
		refKind := stringifyLookup(rb, "roleRef.kind")
		refName := stringifyLookup(rb, "roleRef.name")
		if refKind == "Role" {
			used[namespaceOf(rb)+"/"+refName] = true
		} else if refKind == "ClusterRole" {
			used[refName] = true
		}
		if len(asSlice(mustResolve(rb, "subjects"))) == 0 {
			findings = append(findings, Finding{Namespace: namespaceOf(rb), Resource: "rolebinding/" + stringifyLookup(rb, "metadata.name"), Value: refName, Message: "RoleBinding has no subjects"})
		}
	}
	for _, crb := range clusterRoleBindings {
		refName := stringifyLookup(crb, "roleRef.name")
		if refName != "" {
			used[refName] = true
		}
		if !isDefaultKubernetesRBACBinding(crb) && len(asSlice(mustResolve(crb, "subjects"))) == 0 {
			findings = append(findings, Finding{Namespace: "cluster-wide", Resource: "clusterrolebinding/" + stringifyLookup(crb, "metadata.name"), Value: refName, Message: "ClusterRoleBinding has no subjects"})
		}
	}
	for _, role := range roles {
		key := namespaceOf(role) + "/" + stringifyLookup(role, "metadata.name")
		if used[key] {
			continue
		}
		msg := "Role is not referenced by any RoleBinding"
		if len(asSlice(mustResolve(role, "rules"))) == 0 {
			msg = "Role defines no rules"
		}
		findings = append(findings, Finding{Namespace: namespaceOf(role), Resource: "role/" + stringifyLookup(role, "metadata.name"), Value: "", Message: msg})
	}
	for _, role := range clusterRoles {
		key := stringifyLookup(role, "metadata.name")
		if isBuiltInClusterRole(role) {
			if len(asSlice(mustResolve(role, "rules"))) == 0 {
				findings = append(findings, Finding{Namespace: "cluster-wide", Resource: "clusterrole/" + key, Value: key, Message: "ClusterRole has no rules"})
			}
			continue
		}
		for _, aggregate := range clusterRoles {
			for _, selector := range asSlice(mustResolve(aggregate, "aggregationRule.clusterRoleSelectors")) {
				if labelSelectorMatches(selector, mustResolve(role, "metadata.labels")) {
					used[key] = true
				}
			}
		}
		if used[key] {
			if len(asSlice(mustResolve(role, "rules"))) == 0 {
				findings = append(findings, Finding{Namespace: "cluster-wide", Resource: "clusterrole/" + key, Value: key, Message: "ClusterRole has no rules"})
			}
			continue
		}
		msg := "Unused ClusterRole"
		if len(asSlice(mustResolve(role, "rules"))) == 0 {
			msg = "ClusterRole defines no rules"
		}
		findings = append(findings, Finding{Namespace: "cluster-wide", Resource: "clusterrole/" + key, Value: key, Message: msg})
	}
	return findings, nil
}

func isExcludedNamespace(ns string) bool {
	ns = strings.ToLower(strings.TrimSpace(ns))
	if ns == "" {
		return false
	}
	_, ok := currentRuntime.Excluded[ns]
	return ok
}

func isBuiltInClusterRole(role map[string]any) bool {
	name := stringifyLookup(role, "metadata.name")
	if name == "cluster-admin" || name == "admin" || name == "edit" || name == "view" || name == "system:public-info-viewer" {
		return true
	}
	switch name {
	case "aks-secretproviderclasses-admin-role", "aks-secretproviderclasses-viewer-role", "aks-service", "aks:trustedaccessrole:defender-cloudposture:microsoft-defender-operator":
		return true
	}
	if strings.HasPrefix(name, "system:") || strings.HasPrefix(name, "system:kube-") || strings.HasPrefix(name, "system:node") {
		return true
	}
	labels, _ := mustResolve(role, "metadata.labels").(map[string]any)
	return labels["kubernetes.io/bootstrapping"] == "rbac-defaults"
}

func roleIsWildcard(role map[string]any) bool {
	for _, rule := range asSlice(mustResolve(role, "rules")) {
		if containsString(asSlice(mustResolve(rule, "verbs")), "*") &&
			containsString(asSlice(mustResolve(rule, "resources")), "*") &&
			containsString(asSlice(mustResolve(rule, "apiGroups")), "*") {
			return true
		}
	}
	return false
}

func roleIsSensitive(role map[string]any) bool {
	sensitive := map[string]bool{"secrets": true, "pods/exec": true, "roles": true, "clusterroles": true, "bindings": true, "clusterrolebindings": true}
	dangerous := map[string]bool{"*": true, "create": true, "update": true, "delete": true}
	for _, rule := range asSlice(mustResolve(role, "rules")) {
		hasSensitive := false
		for _, r := range asSlice(mustResolve(rule, "resources")) {
			if sensitive[fmt.Sprint(r)] {
				hasSensitive = true
				break
			}
		}
		if !hasSensitive {
			continue
		}
		for _, v := range asSlice(mustResolve(rule, "verbs")) {
			if dangerous[fmt.Sprint(v)] {
				return true
			}
		}
	}
	return false
}

func dangerousRBACFindingsForRole(role map[string]any) []Finding {
	if isBuiltInClusterRole(role) {
		return nil
	}
	var findings []Finding
	for _, rule := range asSlice(mustResolve(role, "rules")) {
		reasons := dangerousRBACReasons(rule)
		if len(reasons) == 0 {
			continue
		}
		namespace := namespaceOf(role)
		resourceKind := "role"
		if namespace == "(cluster)" {
			resourceKind = "clusterrole"
		}
		findings = append(findings, Finding{
			Namespace: namespace,
			Resource:  resourceKind + "/" + stringifyLookup(role, "metadata.name"),
			Value:     strings.Join(reasons, ", "),
			Message:   "Role grants dangerous RBAC access",
		})
	}
	return findings
}

func dangerousRBACReasons(rule any) []string {
	verbs := asSlice(mustResolve(rule, "verbs"))
	resources := asSlice(mustResolve(rule, "resources"))
	var reasons []string
	for _, verb := range verbs {
		switch fmt.Sprint(verb) {
		case "impersonate", "bind", "escalate":
			reasons = append(reasons, fmt.Sprint(verb))
		}
	}
	for _, resource := range resources {
		switch fmt.Sprint(resource) {
		case "pods/exec", "pods/portforward":
			reasons = append(reasons, fmt.Sprint(resource))
		case "secrets":
			if containsString(verbs, "*") || containsString(verbs, "get") || containsString(verbs, "list") || containsString(verbs, "watch") {
				reasons = append(reasons, "secret read")
			}
		}
	}
	return uniqueStrings(reasons)
}

func roleIsBound(role map[string]any, cache map[string][]map[string]any) bool {
	bound, err := boundRoleRefs(cache)
	if err != nil {
		return false
	}
	name := stringifyLookup(role, "metadata.name")
	if namespaceOf(role) == "(cluster)" {
		return bound["ClusterRole:"+name]
	}
	return bound["Role:"+namespaceOf(role)+"/"+name]
}

func recommendedLabelFindings(workload map[string]any) []Finding {
	labels, _ := mustResolve(workload, "metadata.labels").(map[string]any)
	templateLabels, _ := mustResolve(workload, "spec.template.metadata.labels").(map[string]any)
	required := []string{
		"app.kubernetes.io/name",
		"app.kubernetes.io/instance",
		"app.kubernetes.io/version",
		"app.kubernetes.io/component",
		"app.kubernetes.io/part-of",
		"app.kubernetes.io/managed-by",
	}
	var missing []string
	for _, key := range required {
		if !hasNonEmptyMapValue(labels, key) && !hasNonEmptyMapValue(templateLabels, key) {
			missing = append(missing, key)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return []Finding{{
		Namespace: namespaceOf(workload),
		Resource:  workloadResourceRef(workload),
		Value:     strings.Join(missing, ", "),
		Message:   "Workload is missing recommended app.kubernetes.io labels",
	}}
}

func hasNonEmptyMapValue(values map[string]any, key string) bool {
	if values == nil {
		return false
	}
	value, ok := values[key]
	return ok && strings.TrimSpace(fmt.Sprint(value)) != "" && strings.TrimSpace(fmt.Sprint(value)) != "<nil>"
}

func workloadResourceRef(workload map[string]any) string {
	kind := strings.ToLower(strings.TrimSpace(stringifyLookup(workload, "kind")))
	if kind == "" {
		kind = "workload"
	}
	return kind + "/" + stringifyLookup(workload, "metadata.name")
}

func isControlledPod(pod map[string]any) bool {
	for _, owner := range asSlice(mustResolve(pod, "metadata.ownerReferences")) {
		controller, _ := readBool(owner, "controller")
		if controller {
			return true
		}
	}
	return false
}

func isStaticMirrorPod(pod map[string]any) bool {
	annotations, _ := mustResolve(pod, "metadata.annotations").(map[string]any)
	for key := range annotations {
		if key == "kubernetes.io/config.mirror" || key == "kubernetes.io/config.source" {
			return true
		}
	}
	return false
}

func isSensitiveHostPath(path string) bool {
	normalized := strings.TrimRight(strings.ToLower(strings.ReplaceAll(strings.TrimSpace(path), "\\", "/")), "/")
	if normalized == "" {
		return false
	}
	sensitiveExact := map[string]bool{
		"/":                                   true,
		"/etc":                                true,
		"/proc":                               true,
		"/sys":                                true,
		"/var/run/docker.sock":                true,
		"/run/docker.sock":                    true,
		"/run/containerd/containerd.sock":     true,
		"/var/run/containerd/containerd.sock": true,
	}
	if sensitiveExact[normalized] {
		return true
	}
	for _, prefix := range []string{"/etc/", "/proc/", "/sys/", "/var/lib/kubelet", "/var/lib/containerd", "/var/run/secrets"} {
		if strings.HasPrefix(normalized, prefix) {
			return true
		}
	}
	return false
}

func admissionWebhookFindings(config map[string]any) []Finding {
	var findings []Finding
	configName := stringifyLookup(config, "metadata.name")
	for _, webhook := range asSlice(mustResolve(config, "webhooks")) {
		webhookName := stringifyLookup(webhook, "name")
		var issues []string
		if strings.EqualFold(stringifyLookup(webhook, "failurePolicy"), "Ignore") {
			issues = append(issues, "failurePolicy=Ignore")
		}
		sideEffects := stringifyLookup(webhook, "sideEffects")
		if sideEffects == "" || (sideEffects != "None" && sideEffects != "NoneOnDryRun") {
			issues = append(issues, "sideEffects not None/NoneOnDryRun")
		}
		if webhookHasBroadScope(webhook) {
			issues = append(issues, "broad wildcard scope")
		}
		if len(issues) == 0 {
			continue
		}
		findings = append(findings, Finding{
			Namespace: "(cluster)",
			Resource:  "admissionwebhook/" + configName,
			Value:     strings.Join(issues, ", "),
			Message:   fmt.Sprintf("Webhook %s may fail open or apply too broadly", webhookName),
		})
	}
	return findings
}

func webhookHasBroadScope(webhook any) bool {
	hasNamespaceSelector := mustResolve(webhook, "namespaceSelector") != nil
	for _, rule := range asSlice(mustResolve(webhook, "rules")) {
		if containsString(asSlice(mustResolve(rule, "resources")), "*") && containsString(asSlice(mustResolve(rule, "operations")), "*") && !hasNamespaceSelector {
			return true
		}
	}
	return false
}

func overexposureMessage(roleName string, wildcard bool, sensitive bool) string {
	switch {
	case roleName == "cluster-admin":
		return "cluster-admin binding"
	case wildcard:
		return "Wildcard permission role"
	case sensitive:
		return "Access to sensitive resources"
	default:
		return "RBAC overexposure"
	}
}

func containsString(values []any, expected string) bool {
	for _, value := range values {
		if fmt.Sprint(value) == expected {
			return true
		}
	}
	return false
}

func asStringList(value any) []string {
	var out []string
	for _, item := range asSlice(value) {
		out = append(out, fmt.Sprint(item))
	}
	return out
}

func asBool(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case string:
		return strings.EqualFold(v, "true")
	default:
		return false
	}
}

func rbacRuleMatchesAny(rule map[string]any, field string, expected []string) bool {
	values := asStringList(rule[field])
	for _, want := range expected {
		for _, value := range values {
			if value == want {
				return true
			}
		}
	}
	return false
}

func servicePubliclyExposed(service map[string]any) bool {
	serviceType := stringifyLookup(service, "spec.type")
	if serviceType == "LoadBalancer" || serviceType == "NodePort" {
		return true
	}
	return len(asSlice(mustResolve(service, "spec.externalIPs"))) > 0
}

func sensitiveAdminName(value string) bool {
	lower := strings.ToLower(value)
	keywords := []string{
		"kubernetes-dashboard",
		"dashboard",
		"argo-server",
		"argocd-server",
		"prometheus",
		"grafana",
		"jenkins",
		"kubeflow",
		"nifi",
		"weave-scope",
	}
	for _, keyword := range keywords {
		if strings.Contains(lower, keyword) {
			return true
		}
	}
	return false
}

func sensitiveRoutingReasons(resource map[string]any, kind string, serviceIndex map[string]map[string]any) []string {
	reasons := map[string]bool{}
	if sensitiveAdminName(stringifyLookup(resource, "metadata.name")) {
		reasons["resource name matches sensitive admin interface"] = true
	}
	for _, host := range routingHosts(resource, kind) {
		if sensitiveAdminName(host) {
			reasons["host matches sensitive admin interface: "+host] = true
		}
	}
	for _, serviceName := range routingBackendServices(resource, kind) {
		if sensitiveAdminName(serviceName) {
			reasons["backend service matches sensitive admin interface: "+serviceName] = true
			continue
		}
		service := serviceIndex[namespaceOf(resource)+"/"+serviceName]
		if service != nil && sensitiveAdminName(stringifyLookup(service, "metadata.name")) {
			reasons["backend service matches sensitive admin interface: "+serviceName] = true
		}
	}
	var out []string
	for reason := range reasons {
		out = append(out, reason)
	}
	sort.Strings(out)
	return out
}

func routingHosts(resource map[string]any, kind string) []string {
	var hosts []string
	switch kind {
	case "ingresses":
		for _, rule := range asSlice(mustResolve(resource, "spec.rules")) {
			host := stringifyLookup(rule, "host")
			if host != "" {
				hosts = append(hosts, host)
			}
		}
	case "httproutes":
		for _, host := range asSlice(mustResolve(resource, "spec.hostnames")) {
			hosts = append(hosts, fmt.Sprint(host))
		}
	case "gateways":
		for _, listener := range asSlice(mustResolve(resource, "spec.listeners")) {
			host := stringifyLookup(listener, "hostname")
			if host != "" {
				hosts = append(hosts, host)
			}
		}
	}
	return hosts
}

func routingBackendServices(resource map[string]any, kind string) []string {
	services := map[string]bool{}
	addService := func(name string) {
		name = strings.TrimSpace(name)
		if name != "" {
			services[name] = true
		}
	}
	switch kind {
	case "ingresses":
		addService(stringifyLookup(resource, "spec.defaultBackend.service.name"))
		for _, rule := range asSlice(mustResolve(resource, "spec.rules")) {
			for _, path := range asSlice(mustResolve(rule, "http.paths")) {
				addService(stringifyLookup(path, "backend.service.name"))
			}
		}
	case "httproutes":
		for _, rule := range asSlice(mustResolve(resource, "spec.rules")) {
			for _, ref := range asSlice(mustResolve(rule, "backendRefs")) {
				kind := stringifyLookup(ref, "kind")
				if kind == "" || kind == "Service" {
					addService(stringifyLookup(ref, "name"))
				}
			}
		}
	}
	var out []string
	for service := range services {
		out = append(out, service)
	}
	sort.Strings(out)
	return out
}

func joinAny(values []any, sep string) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, fmt.Sprint(value))
	}
	return strings.Join(parts, sep)
}

func selectorKey(value any) string {
	selector, _ := value.(map[string]any)
	if len(selector) == 0 {
		return ""
	}
	keys := make([]string, 0, len(selector))
	for key := range selector {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+fmt.Sprint(selector[key]))
	}
	return strings.Join(parts, ";")
}

func selectorJSON(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(data)
}

func looksLikeIPv4(value string) bool {
	ip := net.ParseIP(strings.TrimSpace(value))
	return ip != nil && ip.To4() != nil
}

func isInternalIP(value string) bool {
	ip := net.ParseIP(strings.TrimSpace(value))
	if ip == nil {
		return false
	}
	privateCIDRs := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"127.0.0.0/8",
		"169.254.0.0/16",
		"100.64.0.0/10",
		"0.0.0.0/8",
	}
	for _, cidr := range privateCIDRs {
		_, network, _ := net.ParseCIDR(cidr)
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

func resolveIntOrPercent(raw any, replicas int64) *int64 {
	if raw == nil {
		return nil
	}
	text := fmt.Sprint(raw)
	if strings.HasSuffix(text, "%") {
		var pct int64
		fmt.Sscan(strings.TrimSuffix(text, "%"), &pct)
		value := int64((float64(replicas*pct) + 99) / 100)
		return &value
	}
	value := asInt64(raw)
	return &value
}

func resolveTargetWorkload(cache map[string][]map[string]any, ns, targetKind, targetName string) (map[string]any, error) {
	var resource string
	switch targetKind {
	case "Deployment":
		resource = "deployments"
	case "StatefulSet":
		resource = "statefulsets"
	default:
		return nil, nil
	}
	items, err := getCachedItems(cache, resource)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if namespaceOf(item) == ns && stringifyLookup(item, "metadata.name") == targetName {
			return item, nil
		}
	}
	return nil, nil
}

func findCondition(conditions []any, conditionType string) any {
	for _, condition := range conditions {
		if stringifyLookup(condition, "type") == conditionType {
			return condition
		}
	}
	return nil
}

func secretExists(secrets []map[string]any, ns, name string) bool {
	for _, secret := range secrets {
		if namespaceOf(secret) == ns && stringifyLookup(secret, "metadata.name") == name {
			return true
		}
	}
	return false
}

func hasReferenceGrant(grants []map[string]any, fromNamespace, toNamespace, secretName string) bool {
	for _, grant := range grants {
		if namespaceOf(grant) != toNamespace {
			continue
		}
		fromAllowed := false
		for _, from := range asSlice(mustResolve(grant, "spec.from")) {
			group := stringifyLookup(from, "group")
			kind := stringifyLookup(from, "kind")
			ns := stringifyLookup(from, "namespace")
			groupOk := group == "" || group == "gateway.networking.k8s.io"
			kindOk := kind == "" || kind == "Gateway"
			nsOk := ns == "" || ns == fromNamespace
			if groupOk && kindOk && nsOk {
				fromAllowed = true
				break
			}
		}
		if !fromAllowed {
			continue
		}
		for _, to := range asSlice(mustResolve(grant, "spec.to")) {
			group := stringifyLookup(to, "group")
			kind := stringifyLookup(to, "kind")
			name := stringifyLookup(to, "name")
			groupOk := group == ""
			kindOk := kind == "" || kind == "Secret"
			nameOk := name == "" || name == secretName
			if groupOk && kindOk && nameOk {
				return true
			}
		}
	}
	return false
}

func serviceByName(services []map[string]any, ns, name string) map[string]any {
	for _, svc := range services {
		if namespaceOf(svc) == ns && stringifyLookup(svc, "metadata.name") == name {
			return svc
		}
	}
	return nil
}

func cachedKindNameExists(cache map[string][]map[string]any, kind string, ns string, name string) bool {
	items, err := getCachedItems(cache, kind)
	if err != nil {
		return false
	}
	for _, item := range items {
		if namespaceOf(item) == ns && stringifyLookup(item, "metadata.name") == name {
			return true
		}
	}
	return false
}

func hpaTargetCacheKind(kind string) string {
	switch normalizedKind(kind) {
	case "deployments", "statefulsets", "replicasets":
		return normalizedKind(kind)
	default:
		return ""
	}
}

func serviceHasPort(service map[string]any, target string) bool {
	for _, port := range asSlice(mustResolve(service, "spec.ports")) {
		if stringifyLookup(port, "port") == target || stringifyLookup(port, "name") == target || stringifyLookup(port, "targetPort") == target {
			return true
		}
	}
	return false
}

func serviceTargetPortMatchesPods(targetPort string, pods []map[string]any) bool {
	for _, pod := range pods {
		for _, container := range containersOnly(pod) {
			for _, port := range asSlice(mustResolve(container, "ports")) {
				if stringifyLookup(port, "name") == targetPort || stringifyLookup(port, "containerPort") == targetPort {
					return true
				}
			}
		}
	}
	return false
}

func looksLikeIngressNginx(item map[string]any) bool {
	return strings.Contains(strings.ToLower(ingressNginxEvidence(item)), "ingress-nginx")
}

func ingressNginxEvidence(item map[string]any) string {
	var values []string
	for _, path := range []string{
		"metadata.name",
		"metadata.labels.app.kubernetes.io/name",
		"metadata.labels.app.kubernetes.io/component",
		"metadata.labels.app",
		"metadata.labels.name",
		"spec.ingressClassName",
		"spec.controller",
	} {
		if value := stringifyLookup(item, path); value != "" {
			values = append(values, value)
		}
	}
	for _, container := range allContainers(item) {
		if image := stringifyLookup(container, "image"); image != "" {
			values = append(values, image)
		}
	}
	return strings.Join(values, " ")
}

func eventObjectKind(event map[string]any) string {
	return firstNonEmpty(
		stringifyLookup(event, "regarding.kind"),
		stringifyLookup(event, "involvedObject.kind"),
	)
}

func eventObjectName(event map[string]any) string {
	return firstNonEmpty(
		stringifyLookup(event, "regarding.name"),
		stringifyLookup(event, "involvedObject.name"),
	)
}

func eventReason(event map[string]any) string {
	return firstNonEmpty(stringifyLookup(event, "reason"), stringifyLookup(event, "deprecatedReason"))
}

func boundRoleRefs(cache map[string][]map[string]any) (map[string]bool, error) {
	out := map[string]bool{}
	roleBindings, err := getCachedItems(cache, "rolebindings")
	if err != nil {
		return nil, err
	}
	for _, binding := range roleBindings {
		if !bindingHasReportableRBACSubject(binding, namespaceOf(binding)) {
			continue
		}
		kind := firstNonEmpty(stringifyLookup(binding, "roleRef.kind"), "Role")
		name := stringifyLookup(binding, "roleRef.name")
		if name == "" {
			continue
		}
		if kind == "ClusterRole" {
			out["ClusterRole:"+name] = true
			continue
		}
		out["Role:"+namespaceOf(binding)+"/"+name] = true
	}
	clusterRoleBindings, err := getCachedItems(cache, "clusterrolebindings")
	if err != nil {
		return nil, err
	}
	for _, binding := range clusterRoleBindings {
		if isDefaultKubernetesRBACBinding(binding) || !bindingHasReportableRBACSubject(binding, "") {
			continue
		}
		name := stringifyLookup(binding, "roleRef.name")
		if name != "" {
			out["ClusterRole:"+name] = true
		}
	}
	return out, nil
}

func bindingHasReportableRBACSubject(binding map[string]any, defaultNamespace string) bool {
	subjects := asSlice(mustResolve(binding, "subjects"))
	if len(subjects) == 0 {
		return true
	}
	for _, subject := range subjects {
		if isReportableRBACSubject(subject, defaultNamespace) {
			return true
		}
	}
	return false
}

func isReportableRBACSubject(subject any, defaultNamespace string) bool {
	kind := strings.TrimSpace(stringifyLookup(subject, "kind"))
	name := strings.TrimSpace(stringifyLookup(subject, "name"))
	if kind == "ServiceAccount" {
		ns := strings.TrimSpace(stringifyLookup(subject, "namespace"))
		if ns == "" {
			ns = strings.TrimSpace(defaultNamespace)
		}
		if isExcludedNamespace(ns) {
			return false
		}
		return true
	}
	if kind == "User" {
		if ns := namespaceFromServiceAccountUsername(name); ns != "" && isExcludedNamespace(ns) {
			return false
		}
		return !isKubernetesSystemSubjectName(name)
	}
	if kind == "Group" {
		return !isKubernetesSystemSubjectName(name)
	}
	return true
}

func isDefaultKubernetesRBACBinding(binding map[string]any) bool {
	name := stringifyLookup(binding, "metadata.name")
	aksManagedBindings := map[string]bool{
		"aks-cluster-admin-binding":             true,
		"aks-cluster-admin-binding-aad":         true,
		"aks-secretprovidersyncing-rolebinding": true,
		"aks-service-rolebinding":               true,
	}
	if strings.HasPrefix(name, "system:") {
		return true
	}
	if aksManagedBindings[name] {
		return true
	}
	labels, _ := mustResolve(binding, "metadata.labels").(map[string]any)
	return labels["kubernetes.io/bootstrapping"] == "rbac-defaults"
}

func isKubernetesSystemSubjectName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "system:masters" || name == "system:nodes" || strings.HasPrefix(name, "system:node:") {
		return true
	}
	if strings.HasPrefix(name, "system:kube-") || strings.HasPrefix(name, "system:serviceaccount:kube-system:") {
		return true
	}
	return false
}

func namespaceFromServiceAccountUsername(name string) string {
	const prefix = "system:serviceaccount:"
	if !strings.HasPrefix(name, prefix) {
		return ""
	}
	rest := strings.TrimPrefix(name, prefix)
	parts := strings.SplitN(rest, ":", 2)
	if len(parts) != 2 {
		return ""
	}
	return parts[0]
}

func grantsKubeletProxy(role map[string]any) bool {
	for _, rule := range asSlice(mustResolve(role, "rules")) {
		if !containsString(asSlice(mustResolve(rule, "resources")), "nodes/proxy") {
			continue
		}
		if len(asSlice(mustResolve(rule, "verbs"))) == 0 {
			continue
		}
		return true
	}
	return false
}

func runSEC031(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if isSystemNamespaceName(namespaceOf(item)) || strings.HasPrefix(stringifyLookup(item, "type"), "kubernetes.io/service-account-token") || stringifyLookup(item, "type") == "helm.sh/release.v1" {
		return nil, nil
	}
	var findings []Finding
	data := mustResolve(item, "data")
	for _, key := range sortedMapKeys(data) {
		raw := mapStringValue(data, key)
		decoded := decodeSecretData(raw)
		if decoded == "" {
			continue
		}
		if title, ok := secretMaterialTitle(key, decoded); ok {
			if isExpectedSecretPrivateKey(item, key, title) {
				continue
			}
			findings = append(findings, Finding{Namespace: namespaceOf(item), Resource: "secret/" + stringifyLookup(item, "metadata.name"), Value: key, Message: title})
		}
		if isSensitiveKeyName(key) && len(decoded) > 0 && len(decoded) < 8 {
			findings = append(findings, Finding{Namespace: namespaceOf(item), Resource: "secret/" + stringifyLookup(item, "metadata.name"), Value: key, Message: "Weak short secret value"})
		}
	}
	return findings, nil
}

func runSEC032(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if stringifyLookup(item, "type") != "kubernetes.io/tls" {
		return nil, nil
	}
	certPEM := []byte(decodeSecretData(mapStringValue(mustResolve(item, "data"), "tls.crt")))
	now := time.Now()
	soon := now.Add(30 * 24 * time.Hour)
	var earliest *x509.Certificate
	for _, cert := range parseCertificates(certPEM) {
		if !cert.NotAfter.After(soon) && (earliest == nil || cert.NotAfter.Before(earliest.NotAfter)) {
			earliest = cert
		}
	}
	if earliest == nil {
		return nil, nil
	}
	state := "expires"
	if earliest.NotAfter.Before(now) {
		state = "expired"
	}
	return []Finding{{Namespace: namespaceOf(item), Resource: "secret/" + stringifyLookup(item, "metadata.name"), Value: earliest.NotAfter.Format("2006-01-02"), Message: "TLS certificate " + state + " " + earliest.NotAfter.Format("2006-01-02")}}, nil
}

func runSEC033(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if isSystemNamespaceName(namespaceOf(item)) {
		return nil, nil
	}
	var findings []Finding
	data := mustResolve(item, "data")
	for _, key := range sortedMapKeys(data) {
		value := stringifyLookup(data, key)
		title := sensitiveTextReason(value)
		if title == "" {
			continue
		}
		findings = append(findings, Finding{Namespace: namespaceOf(item), Resource: "configmap/" + stringifyLookup(item, "metadata.name"), Value: key, Message: title})
	}
	return findings, nil
}

func runSEC034(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if err := loadRequiredItems(cache, "pods", "deployments", "statefulsets", "daemonsets"); err != nil {
		return nil, err
	}
	var findings []Finding
	pods := cache["pods"]
	for _, workload := range append(allControllerWorkloads(cache), pods...) {
		for _, container := range containersIncludingInit(podSpecView(workload)) {
			image := strings.ToLower(stringifyLookup(container, "image"))
			if title := eolImageTitle(image); title != "" {
				findings = append(findings, Finding{Namespace: namespaceOf(workload), Resource: workloadResourceRef(workload), Value: stringifyLookup(container, "image"), Message: title})
			}
		}
	}
	return findings, nil
}

func runSEC035(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if err := loadRequiredItems(cache, "pods", "deployments", "statefulsets", "daemonsets"); err != nil {
		return nil, err
	}
	var findings []Finding
	pods := cache["pods"]
	for _, workload := range append(allControllerWorkloads(cache), pods...) {
		for _, container := range containersIncludingInit(podSpecView(workload)) {
			image := stringifyLookup(container, "image")
			if image == "" || strings.Contains(image, "@sha256:") {
				continue
			}
			findings = append(findings, Finding{Namespace: namespaceOf(workload), Resource: workloadResourceRef(workload), Value: image, Message: "Image is not pinned to a digest: " + image})
		}
	}
	return findings, nil
}

func runSEC036(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var findings []Finding
	for _, container := range allContainers(item) {
		image := strings.ToLower(stringifyLookup(container, "image"))
		if strings.Contains(image, "docker:dind") || strings.Contains(image, "docker-in-docker") || strings.Contains(image, "jpetazzo/dind") {
			findings = append(findings, Finding{Namespace: namespaceOf(item), Resource: "pod/" + stringifyLookup(item, "metadata.name"), Value: stringifyLookup(container, "image"), Message: "Docker-in-Docker image detected"})
		}
	}
	return findings, nil
}

func runNET021(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if err := loadRequiredItems(cache, "pods", "networkpolicies"); err != nil {
		return nil, err
	}
	pods := cache["pods"]
	namespaces := map[string]struct{}{}
	for _, pod := range pods {
		if ns := namespaceOf(pod); ns != "" {
			namespaces[ns] = struct{}{}
		}
	}
	var findings []Finding
	for _, name := range sortedStringSet(namespaces) {
		if namespaceBlocksMetadata(cache, name) {
			continue
		}
		findings = append(findings, Finding{Namespace: name, Resource: "namespace/" + name, Value: "169.254.169.254", Message: "Namespace lacks egress policy blocking cloud metadata API"})
	}
	return findings, nil
}

func runNET022(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var findings []Finding
	for _, subset := range asSlice(mustResolve(item, "subsets")) {
		for _, address := range asSlice(mustResolve(subset, "addresses")) {
			ip := stringifyLookup(address, "ip")
			if isMetadataIP(ip) {
				findings = append(findings, Finding{Namespace: namespaceOf(item), Resource: "endpoints/" + stringifyLookup(item, "metadata.name"), Value: ip, Message: "Endpoint points to cloud metadata IP"})
			}
		}
	}
	return findings, nil
}

func runRBAC007(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if err := loadRequiredItems(cache, "rolebindings", "clusterrolebindings"); err != nil {
		return nil, err
	}
	return broadSubjectBindingFindings(cache), nil
}

func runRBAC008(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if err := loadRequiredItems(cache, "rolebindings"); err != nil {
		return nil, err
	}
	var findings []Finding
	for _, rb := range cache["rolebindings"] {
		ns := namespaceOf(rb)
		for _, subject := range asSlice(mustResolve(rb, "subjects")) {
			if stringifyLookup(subject, "kind") == "ServiceAccount" {
				saNS := stringifyLookup(subject, "namespace")
				if saNS != "" && saNS != ns {
					findings = append(findings, Finding{Namespace: ns, Resource: "rolebinding/" + stringifyLookup(rb, "metadata.name"), Value: saNS + "/" + stringifyLookup(subject, "name"), Message: "RoleBinding grants access to a ServiceAccount from another namespace"})
				}
			}
		}
	}
	return findings, nil
}

func runRBAC009(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if err := loadRequiredItems(cache, "rolebindings", "clusterrolebindings", "roles", "clusterroles"); err != nil {
		return nil, err
	}
	return defaultSADangerousPermissionFindings(cache), nil
}

func runSEC037(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var findings []Finding
	podRef := "pod/" + stringifyLookup(item, "metadata.name")
	for _, container := range allContainers(item) {
		containerName := stringifyLookup(container, "name")
		commandLine := strings.ToLower(strings.Join(append(asStringList(mustResolve(container, "command")), asStringList(mustResolve(container, "args"))...), " "))
		hasSSHCommand := strings.Contains(commandLine, "sshd") || strings.Contains(commandLine, "openssh-server") || strings.Contains(commandLine, "/usr/sbin/sshd")
		hasSSHPort := false
		for _, port := range asSlice(mustResolve(container, "ports")) {
			portName := strings.ToLower(stringifyLookup(port, "name"))
			containerPort := stringifyLookup(port, "containerPort")
			if containerPort == "22" || strings.Contains(portName, "ssh") {
				hasSSHPort = true
				break
			}
		}
		if hasSSHCommand || hasSSHPort {
			value := containerName
			if hasSSHPort {
				value += " exposes ssh"
			}
			findings = append(findings, Finding{Namespace: namespaceOf(item), Resource: podRef, Value: strings.TrimSpace(value), Message: "Container appears to run or expose SSH"})
		}
	}
	return findings, nil
}

func runSEC038(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	hostPathVolumes := map[string]string{}
	for _, volume := range asSlice(mustResolve(item, "spec.volumes")) {
		volumeMap := asMap(volume)
		if volumeMap == nil || asMap(volumeMap["hostPath"]) == nil {
			continue
		}
		path := strings.TrimSpace(stringifyLookup(volumeMap, "hostPath.path"))
		if path == "" || !isSensitiveHostPath(path) {
			continue
		}
		hostPathVolumes[stringifyLookup(volumeMap, "name")] = path
	}
	if len(hostPathVolumes) == 0 {
		return nil, nil
	}

	var findings []Finding
	for _, container := range allContainers(item) {
		containerName := stringifyLookup(container, "name")
		for _, mount := range asSlice(mustResolve(container, "volumeMounts")) {
			mountMap := asMap(mount)
			if mountMap == nil {
				continue
			}
			volumeName := stringifyLookup(mountMap, "name")
			hostPath := hostPathVolumes[volumeName]
			if hostPath == "" || asBool(mountMap["readOnly"]) {
				continue
			}
			findings = append(findings, Finding{Namespace: namespaceOf(item), Resource: "pod/" + stringifyLookup(item, "metadata.name"), Value: hostPath, Message: "Container " + containerName + " mounts sensitive hostPath volume " + volumeName + " read-write"})
		}
	}
	return findings, nil
}

func runSEC040(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var findings []Finding
	for _, volume := range asSlice(mustResolve(item, "spec.volumes")) {
		volumeMap := asMap(volume)
		if volumeMap == nil {
			continue
		}
		projected := asMap(volumeMap["projected"])
		if projected == nil {
			continue
		}
		volumeName := stringifyLookup(volumeMap, "name")
		if strings.HasPrefix(volumeName, "kube-api-access-") {
			continue
		}
		for _, source := range asSlice(projected["sources"]) {
			sourceMap := asMap(source)
			if sourceMap == nil {
				continue
			}
			token := asMap(sourceMap["serviceAccountToken"])
			if token == nil {
				continue
			}
			reasons := []string{}
			audience := strings.TrimSpace(fmt.Sprint(token["audience"]))
			expiration := asInt64(token["expirationSeconds"])
			if audience == "" || audience == "<nil>" {
				reasons = append(reasons, "missing audience")
			} else if audience == "api" || audience == "kubernetes" || audience == "https://kubernetes.default.svc" {
				reasons = append(reasons, "broad Kubernetes API audience")
			}
			if expiration == 0 {
				reasons = append(reasons, "missing expirationSeconds")
			} else if expiration > 3600 {
				reasons = append(reasons, fmt.Sprintf("long expirationSeconds=%d", expiration))
			}
			if len(reasons) > 0 {
				findings = append(findings, Finding{Namespace: namespaceOf(item), Resource: "pod/" + stringifyLookup(item, "metadata.name"), Value: volumeName, Message: "Projected ServiceAccount token has weak scoping: " + strings.Join(reasons, ", ")})
			}
		}
	}
	return findings, nil
}

func runRBAC011(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var findings []Finding
	for _, kind := range []string{"roles", "clusterroles"} {
		roles, err := getCachedItems(cache, kind)
		if err != nil {
			return nil, err
		}
		for _, role := range roles {
			for _, rule := range asSlice(mustResolve(role, "rules")) {
				ruleMap := asMap(rule)
				if ruleMap == nil {
					continue
				}
				if !rbacRuleMatchesAny(ruleMap, "resources", []string{"events", "*"}) {
					continue
				}
				if !rbacRuleMatchesAny(ruleMap, "apiGroups", []string{"", "events.k8s.io", "*"}) {
					continue
				}
				if !rbacRuleMatchesAny(ruleMap, "verbs", []string{"delete", "deletecollection", "*"}) {
					continue
				}
				resourceKind := strings.TrimSuffix(kind, "s")
				findings = append(findings, Finding{Namespace: namespaceOf(role), Resource: resourceKind + "/" + stringifyLookup(role, "metadata.name"), Value: strings.Join(asStringList(ruleMap["verbs"]), ","), Message: "Role grants event deletion permissions"})
			}
		}
	}
	return findings, nil
}

func runRBAC010(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if err := loadRequiredItems(cache, "rolebindings", "clusterrolebindings", "roles", "clusterroles", "pods"); err != nil {
		return nil, err
	}
	return sensitiveServiceAccountWorkloadFindings(cache), nil
}

func runWRK017(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if err := loadRequiredItems(cache, "deployments", "statefulsets"); err != nil {
		return nil, err
	}
	var findings []Finding
	for _, workload := range append(cache["deployments"], cache["statefulsets"]...) {
		if asInt64(mustResolve(workload, "spec.replicas")) == 1 {
			findings = append(findings, Finding{Namespace: namespaceOf(workload), Resource: workloadResourceRef(workload), Value: "1", Message: "Workload has a single replica"})
		}
	}
	return findings, nil
}

func runWRK018(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if err := loadRequiredItems(cache, "deployments"); err != nil {
		return nil, err
	}
	var findings []Finding
	for _, d := range cache["deployments"] {
		if stringifyLookup(d, "spec.strategy.type") == "Recreate" {
			findings = append(findings, Finding{Namespace: namespaceOf(d), Resource: "deployment/" + stringifyLookup(d, "metadata.name"), Value: "Recreate", Message: "Deployment uses Recreate strategy"})
		}
	}
	return findings, nil
}

func runWRK019(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if err := loadRequiredItems(cache, "deployments"); err != nil {
		return nil, err
	}
	var findings []Finding
	for _, d := range cache["deployments"] {
		if value := mustResolve(d, "spec.revisionHistoryLimit"); value != nil && asInt64(value) == 0 {
			findings = append(findings, Finding{Namespace: namespaceOf(d), Resource: "deployment/" + stringifyLookup(d, "metadata.name"), Value: "0", Message: "Deployment revision history is disabled"})
		}
	}
	return findings, nil
}

func runWRK020(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if err := loadRequiredItems(cache, "pods", "deployments", "statefulsets", "daemonsets"); err != nil {
		return nil, err
	}
	var findings []Finding
	pods := cache["pods"]
	for _, workload := range append(allControllerWorkloads(cache), pods...) {
		spec := podSpecView(workload)
		var values []string
		if policy := stringifyLookup(spec, "spec.dnsPolicy"); policy != "" && policy != "ClusterFirst" {
			values = append(values, "dnsPolicy: "+policy)
		}
		if len(asSlice(mustResolve(spec, "spec.dnsConfig"))) > 0 || mustResolve(spec, "spec.dnsConfig") != nil {
			values = append(values, "dnsConfig")
		}
		if len(asSlice(mustResolve(spec, "spec.hostAliases"))) > 0 {
			values = append(values, "hostAliases")
		}
		if len(values) > 0 {
			findings = append(findings, Finding{Namespace: namespaceOf(workload), Resource: workloadResourceRef(workload), Value: strings.Join(values, ", "), Message: "DNS policy/config or hostAliases overridden"})
		}
	}
	return findings, nil
}

func runWRK021(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if err := loadRequiredItems(cache, "deployments", "statefulsets", "daemonsets"); err != nil {
		return nil, err
	}
	var findings []Finding
	for _, workload := range allControllerWorkloads(cache) {
		if stringifyLookup(podSpecView(workload), "spec.priorityClassName") == "" {
			findings = append(findings, Finding{Namespace: namespaceOf(workload), Resource: workloadResourceRef(workload), Value: "", Message: "Workload does not set priorityClassName"})
		}
	}
	return findings, nil
}

func runPOD011(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if flag, ok := readBool(item, "spec.shareProcessNamespace"); ok && flag {
		return []Finding{{Namespace: namespaceOf(item), Resource: "pod/" + stringifyLookup(item, "metadata.name"), Value: "true", Message: "Pod shares process namespace across containers"}}, nil
	}
	return nil, nil
}

func runPOD012(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	if value := mustResolve(item, "spec.terminationGracePeriodSeconds"); value != nil && asInt64(value) == 0 {
		return []Finding{{Namespace: namespaceOf(item), Resource: "pod/" + stringifyLookup(item, "metadata.name"), Value: "0", Message: "Pod has zero termination grace period"}}, nil
	}
	return nil, nil
}

func runPOD013(check checks.Check, item map[string]any, cache map[string][]map[string]any) ([]Finding, error) {
	var findings []Finding
	for _, container := range allContainers(item) {
		for _, mount := range asSlice(mustResolve(container, "volumeMounts")) {
			if stringifyLookup(mount, "mountPropagation") == "Bidirectional" {
				findings = append(findings, Finding{Namespace: namespaceOf(item), Resource: "pod/" + stringifyLookup(item, "metadata.name"), Value: stringifyLookup(mount, "name"), Message: "Container uses Bidirectional mount propagation"})
			}
		}
	}
	return findings, nil
}

var secretRegexes = []struct {
	re    *regexp.Regexp
	title string
}{
	{regexp.MustCompile(`(?i)(AKIA|AGPA|AIPA|ANPA|ANVA|ASIA)[A-Z0-9]{16}`), "Potential AWS access key"},
	{regexp.MustCompile(`(?i)ghp_[A-Za-z0-9]{36}|github_pat_[A-Za-z0-9_]{40,}`), "Potential GitHub token"},
	{regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`), "private key material"},
	{regexp.MustCompile(`(?i)xoxb-[0-9]{10,13}-[0-9]{10,13}-[A-Za-z0-9]{24}`), "Potential Slack token"},
	{regexp.MustCompile(`(?i)(mysql|postgres|mongodb|redis)://[^:\s]+:[^@\s]+@`), "Potential database credentials"},
	{regexp.MustCompile(`(?i)(password|passwd|pwd|secret|api[_-]?key|token|auth)[_\s]*[=:]+\s*[^\s]{8,}`), "Potential generic secret"},
}

func secretMaterialTitle(key, value string) (string, bool) {
	if isPlaceholderSecretValue(value) {
		return "", false
	}
	for _, item := range secretRegexes {
		if item.re.MatchString(value) {
			return item.title, true
		}
	}
	if isSensitiveKeyName(key) && strings.Contains(value, "://") {
		return "Sensitive connection string", true
	}
	return "", false
}

func sensitiveTextReason(value string) string {
	text := strings.TrimSpace(value)
	if text == "" {
		return ""
	}
	patterns := []struct {
		reason string
		re     *regexp.Regexp
	}{
		{"private key material", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
		{"AWS access key", regexp.MustCompile(`AKIA[0-9A-Z]{16}`)},
		{"GitHub token", regexp.MustCompile(`gh[pousr]_[A-Za-z0-9_]{20,}`)},
		{"database connection string", regexp.MustCompile(`(?i)postgres(ql)?://|mysql://|mongodb(\+srv)?://`)},
		{"storage account key", regexp.MustCompile(`(?i)AccountKey=[A-Za-z0-9+/=]{40,}`)},
		{"password-like value", regexp.MustCompile(`(?i)password\s*[:=]\s*[^;&\s]{8,}`)},
	}
	for _, pattern := range patterns {
		if pattern.re.MatchString(text) {
			return pattern.reason
		}
	}
	return ""
}

func isExpectedSecretPrivateKey(secret map[string]any, key, title string) bool {
	if title != "Potential private key" && title != "private key material" {
		return false
	}
	secretType := strings.ToLower(stringifyLookup(secret, "type"))
	if secretType == "kubernetes.io/tls" || secretType == "kubernetes.io/ssh-auth" {
		return true
	}

	normalizedKey := strings.ToLower(strings.TrimSpace(key))
	if normalizedKey == "ssh-privatekey" {
		return true
	}
	if !isCertificatePrivateKeyName(normalizedKey) {
		return false
	}
	data := mustResolve(secret, "data")
	for _, candidate := range sortedMapKeys(data) {
		if isCertificatePublicMaterialName(strings.ToLower(strings.TrimSpace(candidate))) {
			return true
		}
	}
	return false
}

func isCertificatePrivateKeyName(key string) bool {
	switch key {
	case "key", "tls.key", "ca.key", "cert.key", "server.key", "private.key", "key.pem", "tls.key.pem", "server-key.pem", "private-key.pem":
		return true
	default:
		return false
	}
}

func isCertificatePublicMaterialName(key string) bool {
	switch key {
	case "ca", "cert", "tls.crt", "ca.crt", "cert.crt", "server.crt", "certificate.crt", "cert.pem", "server.pem", "tls.crt.pem", "ca.pem":
		return true
	default:
		return false
	}
}

func decodeSecretData(value string) string {
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(value))
	if err != nil {
		return value
	}
	return string(decoded)
}

func parseCertificates(data []byte) []*x509.Certificate {
	var certs []*x509.Certificate
	remaining := bytesTrimSpace(data)
	for len(remaining) > 0 {
		block, rest := pem.Decode(remaining)
		if block == nil {
			break
		}
		remaining = rest
		if block.Type != "CERTIFICATE" {
			continue
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err == nil {
			certs = append(certs, cert)
		}
	}
	if len(certs) > 0 {
		return certs
	}
	cert, err := x509.ParseCertificate(data)
	if err == nil {
		return []*x509.Certificate{cert}
	}
	return nil
}

func bytesTrimSpace(data []byte) []byte {
	return []byte(strings.TrimSpace(string(data)))
}

func sortedMapKeys(value any) []string {
	v := reflect.ValueOf(value)
	for v.IsValid() && (v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface) {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}
	if !v.IsValid() || v.Kind() != reflect.Map {
		return nil
	}
	keys := make([]string, 0, v.Len())
	for _, key := range v.MapKeys() {
		keys = append(keys, fmt.Sprint(key.Interface()))
	}
	sort.Strings(keys)
	return keys
}

func isSensitiveKeyName(key string) bool {
	key = strings.ToLower(key)
	for _, token := range []string{"password", "passwd", "pwd", "secret", "token", "key", "api", "auth", "credential", "private", "cert"} {
		if strings.Contains(key, token) {
			return true
		}
	}
	return false
}

func isPlaceholderSecretValue(value string) bool {
	value = strings.TrimSpace(value)
	lower := strings.ToLower(value)
	return strings.HasPrefix(value, "{{") || strings.HasPrefix(value, "$(") || lower == "changeme" || lower == "placeholder" || lower == "todo" || (strings.HasPrefix(value, "<") && strings.HasSuffix(value, ">"))
}

func looksBase64Value(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) < 20 {
		return false
	}
	decoded, err := base64.StdEncoding.DecodeString(value)
	return err == nil && len(decoded) >= 10
}

func eolImageTitle(image string) string {
	checks := []struct{ needle, title string }{
		{"centos:6", "End-of-life CentOS base image"}, {"centos:7", "End-of-life CentOS base image"}, {"centos:8", "End-of-life CentOS base image"},
		{"ubuntu:14.04", "End-of-life Ubuntu base image"}, {"ubuntu:16.04", "End-of-life Ubuntu base image"}, {"ubuntu:18.04", "End-of-life Ubuntu base image"},
		{"debian:jessie", "End-of-life Debian base image"}, {"debian:stretch", "End-of-life Debian base image"}, {"debian:buster", "End-of-life Debian base image"},
		{"python:2", "End-of-life Python 2 image"}, {"python:2.7", "End-of-life Python 2 image"},
		{"node:10", "End-of-life Node.js image"}, {"node:12", "End-of-life Node.js image"}, {"node:14", "End-of-life Node.js image"},
	}
	for _, check := range checks {
		if strings.Contains(image, check.needle) {
			return check.title
		}
	}
	return ""
}

func imageHasExplicitTag(image string) bool {
	last := image
	if idx := strings.LastIndex(last, "/"); idx >= 0 {
		last = last[idx+1:]
	}
	return strings.Contains(last, ":")
}

func namespaceHasPods(cache map[string][]map[string]any, ns string) bool {
	for _, pod := range cache["pods"] {
		if namespaceOf(pod) == ns {
			return true
		}
	}
	return false
}

func namespaceBlocksMetadata(cache map[string][]map[string]any, ns string) bool {
	for _, policy := range cache["networkpolicies"] {
		if namespaceOf(policy) != ns {
			continue
		}
		for _, rule := range asSlice(mustResolve(policy, "spec.egress")) {
			for _, to := range asSlice(mustResolve(rule, "to")) {
				for _, except := range asSlice(mustResolve(to, "ipBlock.except")) {
					if isMetadataIP(fmt.Sprint(except)) {
						return true
					}
				}
			}
		}
		if containsString(asSlice(mustResolve(policy, "spec.policyTypes")), "Egress") && len(asSlice(mustResolve(policy, "spec.egress"))) == 0 {
			return true
		}
	}
	return false
}

func isMetadataIP(ip string) bool {
	ip = strings.TrimSpace(ip)
	return strings.HasPrefix(ip, "169.254.169.254") || strings.HasPrefix(ip, "100.100.100.200") || strings.HasPrefix(strings.ToLower(ip), "fd00:ec2::254")
}

func broadSubjectBindingFindings(cache map[string][]map[string]any) []Finding {
	var findings []Finding
	for _, binding := range append(cache["rolebindings"], cache["clusterrolebindings"]...) {
		if isDefaultKubernetesRBACBinding(binding) {
			continue
		}
		kind := strings.ToLower(stringifyLookup(binding, "kind"))
		if kind == "" {
			kind = "rolebinding"
		}
		for _, subject := range asSlice(mustResolve(binding, "subjects")) {
			name := stringifyLookup(subject, "name")
			if name == "system:anonymous" || name == "system:unauthenticated" || name == "system:authenticated" {
				findings = append(findings, Finding{Namespace: namespaceOf(binding), Resource: kind + "/" + stringifyLookup(binding, "metadata.name"), Value: name, Message: "Binding grants access to broad or anonymous subject"})
			}
		}
	}
	return findings
}

func defaultSADangerousPermissionFindings(cache map[string][]map[string]any) []Finding {
	var findings []Finding
	for _, binding := range append(cache["rolebindings"], cache["clusterrolebindings"]...) {
		for _, subject := range asSlice(mustResolve(binding, "subjects")) {
			if stringifyLookup(subject, "kind") != "ServiceAccount" || stringifyLookup(subject, "name") != "default" {
				continue
			}
			role := findReferencedRole(cache, binding)
			if role != nil && roleHasDangerousPermission(role) {
				findings = append(findings, Finding{Namespace: namespaceOf(binding), Resource: strings.ToLower(stringifyLookup(binding, "kind")) + "/" + stringifyLookup(binding, "metadata.name"), Value: stringifyLookup(binding, "roleRef.name"), Message: "Default ServiceAccount is bound to dangerous permissions"})
			}
		}
	}
	return findings
}

func sensitiveServiceAccountWorkloadFindings(cache map[string][]map[string]any) []Finding {
	sensitive := map[string]string{}
	for _, binding := range append(cache["rolebindings"], cache["clusterrolebindings"]...) {
		role := findReferencedRole(cache, binding)
		if role == nil || !roleHasDangerousPermission(role) {
			continue
		}
		for _, subject := range asSlice(mustResolve(binding, "subjects")) {
			if stringifyLookup(subject, "kind") != "ServiceAccount" {
				continue
			}
			saNS := stringifyLookup(subject, "namespace")
			if saNS == "" {
				saNS = namespaceOf(binding)
			}
			sensitive[saNS+"/"+stringifyLookup(subject, "name")] = stringifyLookup(binding, "roleRef.name")
		}
	}
	var findings []Finding
	for _, pod := range cache["pods"] {
		sa := stringifyLookup(pod, "spec.serviceAccountName")
		if sa == "" || sa == "default" {
			continue
		}
		key := namespaceOf(pod) + "/" + sa
		if role := sensitive[key]; role != "" {
			findings = append(findings, Finding{Namespace: namespaceOf(pod), Resource: "pod/" + stringifyLookup(pod, "metadata.name"), Value: sa, Message: "ServiceAccount has sensitive RBAC permissions via " + role})
		}
	}
	return findings
}

func findReferencedRole(cache map[string][]map[string]any, binding map[string]any) map[string]any {
	roleName := stringifyLookup(binding, "roleRef.name")
	roleKind := stringifyLookup(binding, "roleRef.kind")
	if roleKind == "Role" {
		for _, role := range cache["roles"] {
			if namespaceOf(role) == namespaceOf(binding) && stringifyLookup(role, "metadata.name") == roleName {
				return role
			}
		}
	}
	for _, role := range cache["clusterroles"] {
		if stringifyLookup(role, "metadata.name") == roleName {
			return role
		}
	}
	return nil
}

func roleHasDangerousPermission(role map[string]any) bool {
	return role != nil && (stringifyLookup(role, "metadata.name") == "cluster-admin" || roleIsWildcard(role) || roleIsSensitive(role))
}

func allControllerWorkloads(cache map[string][]map[string]any) []map[string]any {
	out := append([]map[string]any{}, cache["deployments"]...)
	out = append(out, cache["statefulsets"]...)
	out = append(out, cache["daemonsets"]...)
	return out
}

func isSystemNamespaceName(ns string) bool {
	ns = strings.ToLower(strings.TrimSpace(ns))
	return ns == "kube-system" || ns == "kube-public" || ns == "kube-node-lease" || ns == "monitoring" || ns == "logging" || ns == "cert-manager" || ns == "istio-system"
}
func mapValues(value any) []any {
	if value == nil {
		return nil
	}
	v := reflect.ValueOf(value)
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Map {
		return nil
	}
	out := make([]any, 0, v.Len())
	for _, key := range v.MapKeys() {
		out = append(out, v.MapIndex(key).Interface())
	}
	return out
}

func uniqueStrings(values []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}

func sortedStringSet(values map[string]struct{}) []string {
	out := make([]string, 0, len(values))
	for value := range values {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

type topNodeRow struct {
	CPUPct  float64
	MemPct  float64
	DiskPct float64
}

func parseTopNodes() (map[string]topNodeRow, error) {
	if currentRuntime.KubeClient == nil {
		return nil, fmt.Errorf("kubernetes client not configured")
	}
	items, err := currentRuntime.KubeClient.List(currentRuntime.KubeContext, "nodes", false)
	if err != nil {
		return nil, err
	}
	metrics, err := currentRuntime.KubeClient.NodeMetrics(currentRuntime.KubeContext)
	if err != nil {
		return nil, err
	}
	rows := map[string]topNodeRow{}
	for _, node := range items {
		name := stringifyLookup(node, "metadata.name")
		if name == "" {
			continue
		}
		metric, ok := metrics[name]
		if !ok {
			continue
		}
		row := topNodeRow{
			CPUPct: percentOf(metric.CPUMilli, milliCPUCapacity(node)),
			MemPct: percentOf(metric.MemBytes, memoryCapacityBytes(node)),
		}
		rows[name] = row
	}
	return rows, nil
}

func percentOf(used int64, total int64) float64 {
	if used <= 0 || total <= 0 {
		return 0
	}
	return (float64(used) / float64(total)) * 100
}

func milliCPUCapacity(node map[string]any) int64 {
	value := strings.TrimSpace(stringifyLookup(node, "status.capacity.cpu"))
	if strings.HasSuffix(value, "m") {
		var out int64
		fmt.Sscan(strings.TrimSuffix(value, "m"), &out)
		return out
	}
	var out int64
	fmt.Sscan(value, &out)
	return out * 1000
}

func memoryCapacityBytes(node map[string]any) int64 {
	value := strings.TrimSpace(strings.ToLower(stringifyLookup(node, "status.capacity.memory")))
	suffixes := []struct {
		unit string
		mult int64
	}{
		{"ki", 1024},
		{"mi", 1024 * 1024},
		{"gi", 1024 * 1024 * 1024},
		{"ti", 1024 * 1024 * 1024 * 1024},
		{"k", 1000},
		{"m", 1000 * 1000},
		{"g", 1000 * 1000 * 1000},
	}
	for _, suffix := range suffixes {
		if strings.HasSuffix(value, suffix.unit) {
			var out int64
			fmt.Sscan(strings.TrimSuffix(value, suffix.unit), &out)
			return out * suffix.mult
		}
	}
	var out int64
	fmt.Sscan(value, &out)
	return out
}

func parsePercent(value string) float64 {
	value = strings.TrimSpace(strings.TrimSuffix(value, "%"))
	var out float64
	fmt.Sscan(value, &out)
	return out
}

func nodeReady(node map[string]any) bool {
	for _, condition := range asSlice(mustResolve(node, "status.conditions")) {
		if stringifyLookup(condition, "type") == "Ready" && stringifyLookup(condition, "status") == "True" {
			return true
		}
	}
	return false
}

func appendContainerSets(item map[string]any) []map[string]any {
	return collectContainers(item, true)
}

func allContainers(item map[string]any) []map[string]any {
	return collectContainers(item, false)
}

func containersOnly(item map[string]any) []map[string]any {
	value := mustResolve(item, "spec.containers")
	values := asSlice(value)
	var out []map[string]any
	for _, value := range values {
		if m, ok := value.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func containersIncludingInit(item map[string]any) []map[string]any {
	var out []map[string]any
	for _, path := range []string{"spec.initContainers", "spec.containers"} {
		for _, value := range asSlice(mustResolve(item, path)) {
			if m, ok := value.(map[string]any); ok {
				out = append(out, m)
			}
		}
	}
	return out
}

func collectContainers(item map[string]any, includeMissingSlots bool) []map[string]any {
	var out []map[string]any
	for _, path := range []string{
		"spec.containers",
		"spec.initContainers",
		"spec.ephemeralContainers",
	} {
		value := mustResolve(item, path)
		values := asSlice(value)
		if includeMissingSlots && value == nil {
			// Match the current report compatibility behavior, which appends a null slot
			// for missing init/ephemeral container arrays and then counts it as a root-default hit.
			out = append(out, map[string]any{})
			continue
		}
		for _, value := range values {
			if m, ok := value.(map[string]any); ok {
				out = append(out, m)
			}
		}
	}
	return out
}

func readRunAsUser(item any, path string) (int64, bool) {
	value := mustResolve(item, path)
	switch v := value.(type) {
	case int:
		return int64(v), true
	case int64:
		return v, true
	case float64:
		return int64(v), true
	default:
		return 0, false
	}
}

func readBool(item any, path string) (bool, bool) {
	value := mustResolve(item, path)
	if value == nil {
		return false, false
	}
	if flag, ok := value.(bool); ok {
		return flag, true
	}
	return false, false
}

func stringifyLookup(item any, path string) string {
	value := mustResolve(item, path)
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}

func mapStringValue(item any, key string) string {
	if values, ok := item.(map[string]any); ok {
		if value, ok := values[key]; ok && value != nil {
			return fmt.Sprint(value)
		}
	}
	return ""
}

func mustResolve(item any, path string) any {
	value, _ := checks.ResolvePath(item, path)
	return value
}

func formatBoolPointer(present bool, value bool) string {
	if !present {
		return ""
	}
	if value {
		return "True"
	}
	return "False"
}

func asSlice(value any) []any {
	if value == nil {
		return nil
	}
	v := reflect.ValueOf(value)
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return []any{value}
	}
	out := make([]any, 0, v.Len())
	for i := 0; i < v.Len(); i++ {
		out = append(out, v.Index(i).Interface())
	}
	return out
}
