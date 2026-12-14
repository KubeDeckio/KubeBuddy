export function isBuiltInNamespace(name: string): boolean {
  return ['default', 'kube-system', 'kube-public', 'kube-node-lease'].includes(name);
}

export function namespaceNeedsNetworkPolicy(name: string, policyNamespaces: Set<string>): boolean {
  return !(name !== 'default' && isBuiltInNamespace(name)) && !policyNamespaces.has(name);
}

export function podContainers<T>(spec: {
  containers?: T[];
  initContainers?: T[];
  ephemeralContainers?: T[];
}): T[] {
  return [
    ...(spec.containers || []),
    ...(spec.initContainers || []),
    ...(spec.ephemeralContainers || []),
  ];
}

type SeccompContainer = {
  name?: string;
  securityContext?: { seccompProfile?: { type?: string } };
};

type SecretReference = { name?: string };
type SecretEnvironment = {
  env?: { name?: string; valueFrom?: { secretKeyRef?: SecretReference } }[];
  envFrom?: { secretRef?: SecretReference }[];
};

export function secretEnvironmentReferences(container: SecretEnvironment): (
  | { kind: 'env'; name?: string; secret: SecretReference }
  | { kind: 'envFrom'; secret: SecretReference }
)[] {
  const references: (
    | { kind: 'env'; name?: string; secret: SecretReference }
    | { kind: 'envFrom'; secret: SecretReference }
  )[] = [];
  for (const env of container.env || []) {
    if (env.valueFrom?.secretKeyRef?.name) {
      references.push({ kind: 'env', name: env.name, secret: env.valueFrom.secretKeyRef });
    }
  }
  for (const envFrom of container.envFrom || []) {
    if (envFrom.secretRef?.name) {
      references.push({ kind: 'envFrom', secret: envFrom.secretRef });
    }
  }
  return references;
}

export function unconfinedSeccompTargets<T extends SeccompContainer>(spec: {
  securityContext?: { seccompProfile?: { type?: string } };
  containers?: T[];
  initContainers?: T[];
  ephemeralContainers?: T[];
}): ({ scope: 'pod' } | { scope: 'container'; container: T })[] {
  const targets: ({ scope: 'pod' } | { scope: 'container'; container: T })[] = [];
  if (spec.securityContext?.seccompProfile?.type === 'Unconfined') {
    targets.push({ scope: 'pod' });
  }
  for (const container of podContainers(spec)) {
    if (container.securityContext?.seccompProfile?.type === 'Unconfined') {
      targets.push({ scope: 'container', container });
    }
  }
  return targets;
}

export function hasResourceLimits(resources?: { limits?: Record<string, unknown> | null } | null): boolean {
  return Object.keys(resources?.limits || {}).length > 0;
}

export function hasWildcardRule(rules: { verbs?: string[]; resources?: string[] }[] = []): boolean {
  return rules.some(rule => (rule.verbs || []).includes('*') && (rule.resources || []).includes('*'));
}

export function isSystemIsolationTaint(
  taint: { key?: string; value?: string; effect?: string },
  labels: Record<string, unknown>
): boolean {
  const mode = labels['kubernetes.azure.com/mode'];
  return (
    typeof mode === 'string' &&
    mode.toLowerCase() === 'system' &&
    taint.key === 'CriticalAddonsOnly' &&
    taint.value === 'true' &&
    taint.effect === 'NoSchedule'
  );
}

type SecurityContext = { runAsUser?: unknown; runAsNonRoot?: boolean };

export function isExplicitRootUser(
  container: SecurityContext = {},
  pod: SecurityContext = {}
): boolean {
  const user = container.runAsUser ?? pod.runAsUser;
  return typeof user === 'number' && user === 0;
}

export function rootUserIssue(
  container: SecurityContext = {},
  pod: SecurityContext = {}
): string | null {
  const user = container.runAsUser ?? pod.runAsUser;
  if (user !== undefined && user !== null) {
    return Number(user) === 0 ? 'runs as UID 0' : null;
  }
  if ((container.runAsNonRoot ?? pod.runAsNonRoot) === true) {
    return null;
  }
  return 'has no explicit runAsUser or runAsNonRoot guarantee; verify the image user';
}
