import { describe, expect, it } from 'vitest';
import {
  hasResourceLimits,
  hasWildcardRule,
  isBuiltInNamespace,
  isExplicitRootUser,
  isSystemIsolationTaint,
  namespaceNeedsNetworkPolicy,
  podContainers,
  rootUserIssue,
} from './checkHygiene';

describe('built-in resources and security evidence', () => {
  it('distinguishes missing and empty limits from configured limits', () => {
    expect(hasResourceLimits()).toBe(false);
    expect(hasResourceLimits({ limits: {} })).toBe(false);
    expect(hasResourceLimits({ limits: { memory: '256Mi' } })).toBe(true);
  });

  it('requires wildcard verbs and resources in the same rule', () => {
    expect(hasWildcardRule([{ verbs: ['*'], resources: ['*'] }])).toBe(true);
    expect(hasWildcardRule([{ verbs: ['*'], resources: ['pods'] }, { verbs: ['get'], resources: ['*'] }])).toBe(false);
  });

  it('checks empty and default namespaces while excluding Kubernetes system namespaces', () => {
    const policyNamespaces = new Set(['covered']);
    expect(namespaceNeedsNetworkPolicy('empty', policyNamespaces)).toBe(true);
    expect(namespaceNeedsNetworkPolicy('default', policyNamespaces)).toBe(true);
    expect(namespaceNeedsNetworkPolicy('covered', policyNamespaces)).toBe(false);
    for (const name of ['kube-system', 'kube-public', 'kube-node-lease']) {
      expect(namespaceNeedsNetworkPolicy(name, policyNamespaces)).toBe(false);
    }
  });
  it.each(['default', 'kube-system', 'kube-public', 'kube-node-lease'])(
    'does not classify %s as namespace clutter',
    name => expect(isBuiltInNamespace(name)).toBe(true)
  );

  it('still checks application namespaces', () => {
    expect(isBuiltInNamespace('unused-app')).toBe(false);
  });

  it('only returns real containers, including init and ephemeral containers', () => {
    const web = { name: 'web' };
    const init = { name: 'init' };
    const debug = { name: 'debug' };
    expect(podContainers({ containers: [web] })).toEqual([web]);
    expect(podContainers({})).toEqual([]);
    expect(
      podContainers({
        containers: [web],
        initContainers: [init],
        ephemeralContainers: [debug],
      })
    ).toEqual([web, init, debug]);
  });

  it('only exempts the standard taint on a labelled AKS system node', () => {
    const taint = { key: 'CriticalAddonsOnly', value: 'true', effect: 'NoSchedule' };
    const labels = { 'kubernetes.azure.com/mode': 'system' };
    expect(isSystemIsolationTaint(taint, labels)).toBe(true);
    expect(isSystemIsolationTaint(taint, {})).toBe(false);
    expect(isSystemIsolationTaint(taint, { 'kubernetes.azure.com/mode': 'user' })).toBe(false);
    expect(isSystemIsolationTaint({ ...taint, key: 'custom' }, labels)).toBe(false);
    expect(isSystemIsolationTaint({ ...taint, effect: 'NoExecute' }, labels)).toBe(false);
  });

  it('respects effective container and pod security settings', () => {
    expect(rootUserIssue({ runAsUser: 1000 }, { runAsUser: 0 })).toBeNull();
    expect(rootUserIssue({ runAsUser: 0 }, { runAsUser: 1000 })).toBe('runs as UID 0');
    expect(rootUserIssue({}, { runAsNonRoot: true })).toBeNull();
    expect(rootUserIssue({ runAsNonRoot: true })).toBeNull();
    expect(rootUserIssue({ runAsNonRoot: false }, { runAsNonRoot: true })).toContain(
      'verify the image user'
    );
    expect(rootUserIssue()).toContain('verify the image user');
    expect(rootUserIssue({ runAsUser: 0, runAsNonRoot: true })).toBe('runs as UID 0');
  });

  it('only reports an explicitly configured effective UID 0', () => {
    expect(isExplicitRootUser()).toBe(false);
    expect(isExplicitRootUser({}, { runAsUser: 1000 })).toBe(false);
    expect(isExplicitRootUser({}, { runAsUser: 0 })).toBe(true);
    expect(isExplicitRootUser({ runAsUser: 1000 }, { runAsUser: 0 })).toBe(false);
    expect(isExplicitRootUser({ runAsUser: 0 }, { runAsUser: 1000 })).toBe(true);
  });
});
