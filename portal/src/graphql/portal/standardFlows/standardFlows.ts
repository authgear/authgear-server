import {
  AuthenticationFlowConfig,
  AuthenticationFlowStepConfig,
  PortalAPIAppConfig,
} from "../../../types";
import { DEFAULT_FLOW_NAME, FlowType, flowListKey } from "../authflows/model";
import { putFlow, removeFlows } from "../authflows/edit/save";
import { usePortalClient } from "../apollo";
import { fetchStandardFlows } from "../query/standardAuthenticationFlowsQuery";
import { useCallback } from "react";

export type SignupLoginIDsMode = "one_of" | "all_of";

export interface StandardOptions {
  signupLoginIDs: SignupLoginIDsMode;
  formFields: { pointer: string; required: boolean }[];
}

export interface StandardFlows {
  signup: AuthenticationFlowConfig;
  promote: AuthenticationFlowConfig;
  login: AuthenticationFlowConfig;
  signupLogin: AuthenticationFlowConfig;
  reauth: AuthenticationFlowConfig;
  accountRecovery: AuthenticationFlowConfig | null;
}

export const DEFAULT_OPTIONS: StandardOptions = {
  signupLoginIDs: "one_of",
  formFields: [],
};

const SIGNUP_IDENTIFY_STEP = "signup_identify";
const SIGNUP_PROFILE_FORM = "signup_profile";

const standardTypes: { type: FlowType; key: keyof StandardFlows }[] = [
  { type: "signup", key: "signup" },
  { type: "promote", key: "promote" },
  { type: "login", key: "login" },
  { type: "signup_login", key: "signupLogin" },
  { type: "reauth", key: "reauth" },
  { type: "account_recovery", key: "accountRecovery" },
];

// The default flow of type in authgear.yaml, if written.
export function writtenDefault(
  config: PortalAPIAppConfig,
  type: FlowType
): AuthenticationFlowConfig | undefined {
  return config.authentication_flow?.[flowListKey(type)]?.find(
    (f) => f.name === DEFAULT_FLOW_NAME
  );
}

// all_of puts each login ID after the first in a nested identify step named
// signup_identify_<type> inside the first login ID's option.
function hasNestedIdentify(step: AuthenticationFlowStepConfig): boolean {
  return (step.one_of ?? []).some((option) =>
    (option.steps ?? []).some(
      (s) =>
        s.type === "identify" &&
        (s.name ?? "").startsWith(SIGNUP_IDENTIFY_STEP + "_")
    )
  );
}

// The options the written default signup flow was generated from.
export function readStandardOptions(
  config: PortalAPIAppConfig
): StandardOptions {
  const steps = writtenDefault(config, "signup")?.steps;
  if (steps == null) {
    return DEFAULT_OPTIONS;
  }
  const identify = steps.find(
    (s) => s.type === "identify" && s.name === SIGNUP_IDENTIFY_STEP
  );
  const form = steps.find(
    (s) => s.type === "fill_form" && s.form?.name === SIGNUP_PROFILE_FORM
  );
  const formFields: StandardOptions["formFields"] = [];
  for (const field of form?.form?.fields ?? []) {
    if (field.user_profile?.pointer != null) {
      formFields.push({
        pointer: field.user_profile.pointer,
        required: field.user_profile.required ?? false,
      });
    }
  }
  return {
    signupLoginIDs:
      identify != null && hasNestedIdentify(identify) ? "all_of" : "one_of",
    formFields,
  };
}

// Standard mode: no default flow is written, or every written one is marked
// standard.
export function isStandardMode(config: PortalAPIAppConfig): boolean {
  return standardTypes.every(({ type }) => {
    const flow = writtenDefault(config, type);
    return flow == null || flow.standard === true;
  });
}

// config with the six default flows replaced by flows. Account recovery is
// removed when null. Other flows are kept.
export function writeStandardFlows(
  config: PortalAPIAppConfig,
  flows: StandardFlows
): PortalAPIAppConfig {
  return writeTypes(config, flows, standardTypes);
}

// writeStandardFlows without the marker, so the project stays in custom mode.
export function writeCustomFlows(
  config: PortalAPIAppConfig,
  flows: StandardFlows
): PortalAPIAppConfig {
  const unmarked = { ...flows };
  for (const { key } of standardTypes) {
    const flow = flows[key];
    if (flow != null) {
      const { standard: _, ...custom } = flow;
      unmarked[key] = custom;
    }
  }
  return writeTypes(config, unmarked, standardTypes);
}

function writeTypes(
  config: PortalAPIAppConfig,
  flows: StandardFlows,
  types: typeof standardTypes
): PortalAPIAppConfig {
  let next = config;
  for (const { type, key } of types) {
    const flow = flows[key];
    next =
      flow == null
        ? removeFlows(next, [{ type, name: DEFAULT_FLOW_NAME }])
        : putFlow(next, type, DEFAULT_FLOW_NAME, flow);
  }
  return next;
}

// config with the default flow of type replaced by its standard flow, built
// from the options already written. In custom mode the flow is written
// without the marker, so the project stays custom. Other types are left
// alone. Rejects when the flows cannot be built.
export async function resetStandardFlow(
  config: PortalAPIAppConfig,
  type: FlowType,
  build: (
    config: PortalAPIAppConfig,
    options: StandardOptions
  ) => Promise<StandardFlows>
): Promise<PortalAPIAppConfig> {
  const flows = await build(config, readStandardOptions(config));
  const flow = builtFlowOf(flows, type);
  // No built flow (account recovery without forgot password) means the
  // runtime generates it, so the written default goes.
  if (flow == null) {
    return removeFlows(config, [{ type, name: DEFAULT_FLOW_NAME }]);
  }
  if (isStandardMode(config)) {
    return putFlow(config, type, DEFAULT_FLOW_NAME, flow);
  }
  const { standard: _, ...custom } = flow;
  return putFlow(config, type, DEFAULT_FLOW_NAME, custom);
}

// JSON with object keys sorted, so key order does not matter.
function normalize(v: unknown): string {
  return JSON.stringify(v, (_k, val: unknown) => {
    if (val != null && typeof val === "object" && !Array.isArray(val)) {
      return Object.fromEntries(
        Object.entries(val).sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0))
      );
    }
    return val;
  });
}

// Same steps, ignoring key order and the standard marker.
function sameFlow(
  a: AuthenticationFlowConfig,
  b: AuthenticationFlowConfig | null
): boolean {
  if (b == null) {
    return false;
  }
  const { standard: _a, ...restA } = a;
  const { standard: _b, ...restB } = b;
  return normalize(restA) === normalize(restB);
}

// Whether a written default flow differs from flows. Unwritten types are
// generated at runtime, so they never need an update.
export function hasStandardUpdate(
  config: PortalAPIAppConfig,
  flows: StandardFlows
): boolean {
  return standardTypes.some(({ type, key }) => {
    const written = writtenDefault(config, type);
    return written != null && !sameFlow(written, flows[key]);
  });
}

// The built flow of a type; null for a type the build has no flow for.
export function builtFlowOf(
  flows: StandardFlows,
  type: FlowType
): AuthenticationFlowConfig | null {
  const key = standardTypes.find((t) => t.type === type)?.key;
  return key != null ? flows[key] : null;
}

// A written default flow against its server build. A flow with no build
// (account recovery without a way to recover) is edited.
export function flowStatus(
  written: AuthenticationFlowConfig,
  built: AuthenticationFlowConfig | null
): "standard" | "edited" {
  return sameFlow(written, built) ? "standard" : "edited";
}

// config with every written default flow marked standard replaced by its
// standard flow, built from the options already written. Unmarked and
// unwritten types are left alone.
export async function rewriteStandardFlows(
  config: PortalAPIAppConfig,
  build: (
    config: PortalAPIAppConfig,
    options: StandardOptions
  ) => Promise<StandardFlows>
): Promise<PortalAPIAppConfig> {
  const marked = standardTypes.filter(
    ({ type }) => writtenDefault(config, type)?.standard === true
  );
  if (marked.length === 0) {
    return config;
  }
  const flows = await build(config, readStandardOptions(config));
  return writeTypes(config, flows, marked);
}

export function useStandardFlows(appID: string): {
  build: (
    config: PortalAPIAppConfig,
    options: StandardOptions
  ) => Promise<StandardFlows>;
} {
  const client = usePortalClient();
  const build = useCallback(
    async (config: PortalAPIAppConfig, options: StandardOptions) => {
      const f = await fetchStandardFlows(client, appID, config, options);
      return {
        signup: f.signupFlow,
        promote: f.promoteFlow,
        login: f.loginFlow,
        signupLogin: f.signupLoginFlow,
        reauth: f.reauthFlow,
        accountRecovery: f.accountRecoveryFlow ?? null,
      };
    },
    [client, appID]
  );
  return { build };
}

// For transformConfig on pages that shape the flows: see rewriteStandardFlows.
export function useRewriteStandardFlows(
  appID: string
): (config: PortalAPIAppConfig) => Promise<PortalAPIAppConfig> {
  const { build } = useStandardFlows(appID);
  return useCallback(
    async (config) => rewriteStandardFlows(config, build),
    [build]
  );
}
