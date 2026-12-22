import { describe, it, expect, jest } from "@jest/globals";
import { AuthenticationFlowConfig, PortalAPIAppConfig } from "../../../types";
import {
  DEFAULT_OPTIONS,
  StandardFlows,
  StandardOptions,
  flowStatus,
  hasStandardUpdate,
  resetStandardFlow,
  rewriteStandardFlows,
  isStandardMode,
  readStandardOptions,
  writeCustomFlows,
  writeStandardFlows,
} from "./standardFlows";

// apollo.ts constructs an Authgear web client on import.
jest.mock("../apollo", () => ({ usePortalClient: jest.fn() }));

function std(
  name = "default",
  steps: unknown[] = []
): AuthenticationFlowConfig {
  return { name, standard: true, steps } as AuthenticationFlowConfig;
}

const flows: StandardFlows = {
  signup: std("default", [{ type: "identify", name: "signup_identify" }]),
  promote: std(),
  login: std(),
  signupLogin: std(),
  reauth: std(),
  accountRecovery: std(),
};

function cfg(af: unknown): PortalAPIAppConfig {
  return { id: "app", authentication_flow: af } as PortalAPIAppConfig;
}

describe("readStandardOptions", () => {
  it("returns defaults without authentication_flow", () => {
    expect(readStandardOptions({ id: "app" })).toEqual(DEFAULT_OPTIONS);
    expect(DEFAULT_OPTIONS).toEqual({
      signupLoginIDs: "one_of",
      formFields: [],
    });
  });

  it("is one_of with single-option identify steps", () => {
    const c = cfg({
      signup_flows: [
        {
          name: "default",
          steps: [
            {
              type: "identify",
              name: "signup_identify",
              one_of: [
                { identification: "email" },
                { identification: "phone" },
              ],
            },
          ],
        },
      ],
    });
    expect(readStandardOptions(c).signupLoginIDs).toEqual("one_of");
  });

  it("is all_of with a nested signup_identify_ step", () => {
    const c = cfg({
      signup_flows: [
        {
          name: "default",
          steps: [
            {
              type: "identify",
              name: "signup_identify",
              one_of: [
                {
                  identification: "email",
                  steps: [
                    { type: "verify", target_step: "signup_identify" },
                    {
                      type: "identify",
                      name: "signup_identify_phone",
                      one_of: [{ identification: "phone" }],
                    },
                  ],
                },
              ],
            },
          ],
        },
      ],
    });
    expect(readStandardOptions(c).signupLoginIDs).toEqual("all_of");
  });

  it("reads fields from the signup_profile fill_form step", () => {
    const c = cfg({
      signup_flows: [
        {
          name: "default",
          steps: [
            { type: "fill_form", form: { name: "other", fields: [] } },
            {
              type: "fill_form",
              form: {
                name: "signup_profile",
                fields: [
                  { user_profile: { pointer: "/name", required: true } },
                  { user_profile: { pointer: "/nickname" } },
                ],
              },
            },
          ],
        },
      ],
    });
    expect(readStandardOptions(c).formFields).toEqual([
      { pointer: "/name", required: true },
      { pointer: "/nickname", required: false },
    ]);
  });
});

describe("isStandardMode", () => {
  it("is true with no written flows", () => {
    expect(isStandardMode({ id: "app" })).toBe(true);
  });

  it("is true when all written defaults are standard", () => {
    expect(isStandardMode(cfg({ login_flows: [std(), { name: "vip" }] }))).toBe(
      true
    );
  });

  it("is false when a default is not marked standard", () => {
    expect(
      isStandardMode(cfg({ login_flows: [{ name: "default", steps: [] }] }))
    ).toBe(false);
  });
});

describe("writeStandardFlows", () => {
  it("keeps non-default flows and drops account recovery when null", () => {
    const c = cfg({
      login_flows: [{ name: "default", steps: [] }, { name: "vip" }],
      account_recovery_flows: [{ name: "default" }],
    });
    const out = writeStandardFlows(c, { ...flows, accountRecovery: null });
    expect(out.authentication_flow?.login_flows).toEqual([
      flows.login,
      { name: "vip" },
    ]);
    expect(out.authentication_flow?.account_recovery_flows).toBeUndefined();
    expect(out.authentication_flow?.signup_flows).toEqual([flows.signup]);
    expect(out.authentication_flow?.signup_login_flows).toEqual([
      flows.signupLogin,
    ]);
    expect(out.authentication_flow?.promote_flows).toEqual([flows.promote]);
    expect(out.authentication_flow?.reauth_flows).toEqual([flows.reauth]);
  });
});

describe("writeCustomFlows", () => {
  it("writes the six defaults without the marker, keeping other flows and groups", () => {
    const c = {
      ...cfg({
        login_flows: [std(), { name: "vip" }],
        signup_flows: [{ name: "default", steps: [] }],
      }),
      ui: { authentication_flow: { groups: [{ name: "g", flows: [] }] } },
    } as PortalAPIAppConfig;
    const out = writeCustomFlows(c, flows);
    const af = out.authentication_flow;
    const { standard: _, ...login } = flows.login;
    const { standard: __, ...signup } = flows.signup;
    expect(af?.login_flows).toEqual([login, { name: "vip" }]);
    expect(af?.signup_flows).toEqual([signup]);
    for (const list of [
      af?.signup_flows,
      af?.promote_flows,
      af?.login_flows,
      af?.signup_login_flows,
      af?.reauth_flows,
      af?.account_recovery_flows,
    ]) {
      expect(list?.find((f) => f.name === "default")?.standard).toBeUndefined();
    }
    expect(out.ui).toBe(c.ui);
    expect(isStandardMode(out)).toBe(false);
  });

  it("drops account recovery when null", () => {
    const c = cfg({ account_recovery_flows: [{ name: "default" }] });
    const out = writeCustomFlows(c, { ...flows, accountRecovery: null });
    expect(out.authentication_flow?.account_recovery_flows).toBeUndefined();
  });
});

describe("flowStatus", () => {
  it("is standard for the same flow with keys reordered and no marker", () => {
    const written: AuthenticationFlowConfig = {
      steps: [{ name: "signup_identify", type: "identify" }],
      name: "default",
    };
    expect(flowStatus(written, flows.signup)).toEqual("standard");
  });

  it("ignores the marker on either side", () => {
    const { standard: _, ...unmarked } = flows.signup;
    expect(flowStatus(flows.signup, unmarked)).toEqual("standard");
    expect(flowStatus({ ...unmarked, standard: false }, flows.signup)).toEqual(
      "standard"
    );
  });

  it("is edited when a step differs", () => {
    expect(
      flowStatus(
        std("default", [{ type: "identify", name: "other" }]),
        flows.signup
      )
    ).toEqual("edited");
  });

  it("is edited when nothing is built for the written flow", () => {
    expect(flowStatus(std(), null)).toEqual("edited");
  });
});

describe("hasStandardUpdate", () => {
  it("is false for the same flows with keys reordered", () => {
    const written = writeStandardFlows(cfg(undefined), flows);
    const reordered: StandardFlows = {
      ...flows,
      signup: {
        steps: [{ name: "signup_identify", type: "identify" }],
        standard: true,
        name: "default",
      },
    };
    expect(hasStandardUpdate(written, reordered)).toBe(false);
  });

  it("is true when a step differs", () => {
    const written = writeStandardFlows(cfg(undefined), flows);
    const changed: StandardFlows = {
      ...flows,
      signup: std("default", [{ type: "identify", name: "other" }]),
    };
    expect(hasStandardUpdate(written, changed)).toBe(true);
  });

  it("is false when nothing is written", () => {
    expect(hasStandardUpdate({ id: "app" }, flows)).toBe(false);
  });

  it("compares only the written types", () => {
    const written = cfg({ login_flows: [flows.login] });
    expect(hasStandardUpdate(written, flows)).toBe(false);
    expect(
      hasStandardUpdate(written, {
        ...flows,
        login: std("default", [{ type: "identify" }]),
      })
    ).toBe(true);
  });
});

describe("resetStandardFlow", () => {
  const edited = cfg({
    signup_flows: [{ name: "default", steps: [{ type: "identify" }] }],
    login_flows: [{ name: "default", steps: [{ type: "identify" }] }],
  });

  it("in custom mode writes only that type's server build, without the marker", async () => {
    const build = jest.fn(async (_c: PortalAPIAppConfig, _o: StandardOptions) =>
      Promise.resolve(flows)
    );
    expect(isStandardMode(edited)).toBe(false);
    const next = await resetStandardFlow(edited, "login", build);
    expect(build).toHaveBeenCalledWith(edited, readStandardOptions(edited));
    const { standard: _, ...unmarked } = flows.login;
    expect(next.authentication_flow?.login_flows).toEqual([unmarked]);
    expect(next.authentication_flow?.signup_flows).toBe(
      edited.authentication_flow?.signup_flows
    );
    expect(isStandardMode(next)).toBe(false);
  });

  it("in standard mode writes the server build with the marker", async () => {
    const stale = cfg({
      signup_flows: [flows.signup],
      login_flows: [std("default", [{ type: "identify" }])],
    });
    expect(isStandardMode(stale)).toBe(true);
    const build = async (_c: PortalAPIAppConfig, _o: StandardOptions) =>
      Promise.resolve(flows);
    const next = await resetStandardFlow(stale, "login", build);
    expect(next.authentication_flow?.login_flows).toEqual([flows.login]);
    expect(isStandardMode(next)).toBe(true);
  });

  it("rejects when the flows cannot be built, leaving nothing deleted", async () => {
    const build = async (_c: PortalAPIAppConfig, _o: StandardOptions) =>
      Promise.reject<StandardFlows>(new Error("boom"));
    await expect(resetStandardFlow(edited, "login", build)).rejects.toThrow(
      "boom"
    );
    // No config comes back, and the one passed in still has its flow.
    expect(edited.authentication_flow?.login_flows).toEqual([
      { name: "default", steps: [{ type: "identify" }] },
    ]);
  });
});

describe("rewriteStandardFlows", () => {
  const built: StandardFlows = {
    signup: std("default", [{ type: "identify", name: "built" }]),
    promote: std("default", [{ type: "built" }]),
    login: std("default", [{ type: "built" }]),
    signupLogin: std("default", [{ type: "built" }]),
    reauth: std("default", [{ type: "built" }]),
    accountRecovery: std("default", [{ type: "built" }]),
  };
  function mockBuild() {
    return jest.fn(async (_c: PortalAPIAppConfig, _o: StandardOptions) =>
      Promise.resolve(built)
    );
  }

  it("returns the config unchanged without building when nothing is written", async () => {
    const build = mockBuild();
    const c = cfg({ login_flows: [{ name: "vip" }] });
    expect(await rewriteStandardFlows(c, build)).toBe(c);
    expect(build).not.toHaveBeenCalled();
  });

  it("replaces all six marked defaults", async () => {
    const build = mockBuild();
    const c = writeStandardFlows(cfg(undefined), flows);
    const out = await rewriteStandardFlows(c, build);
    expect(build).toHaveBeenCalledWith(c, readStandardOptions(c));
    expect(out).toEqual(writeStandardFlows(c, built));
  });

  it("replaces only marked types, leaving custom and unwritten ones", async () => {
    const build = mockBuild();
    const custom = { name: "default", steps: [{ type: "identify" }] };
    const c = cfg({ login_flows: [std()], signup_flows: [custom] });
    const out = await rewriteStandardFlows(c, build);
    expect(out.authentication_flow?.login_flows).toEqual([built.login]);
    expect(out.authentication_flow?.signup_flows).toBe(
      c.authentication_flow?.signup_flows
    );
    expect(out.authentication_flow?.reauth_flows).toBeUndefined();
    expect(out.authentication_flow?.account_recovery_flows).toBeUndefined();
  });

  it("replaces marked defaults in custom mode", async () => {
    const build = mockBuild();
    const c = cfg({
      login_flows: [std()],
      reauth_flows: [std()],
      signup_flows: [{ name: "default", steps: [] }],
    });
    expect(isStandardMode(c)).toBe(false);
    const out = await rewriteStandardFlows(c, build);
    expect(out.authentication_flow?.login_flows).toEqual([built.login]);
    expect(out.authentication_flow?.reauth_flows).toEqual([built.reauth]);
    expect(out.authentication_flow?.signup_flows).toEqual([
      { name: "default", steps: [] },
    ]);
  });
});
