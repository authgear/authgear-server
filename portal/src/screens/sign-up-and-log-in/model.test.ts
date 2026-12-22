import { describe, it, expect, jest } from "@jest/globals";
import { produce } from "immer";
import { PortalAPIAppConfig } from "../../types";
import { StandardFlows } from "../../graphql/portal/standardFlows/standardFlows";
import {
  CustomPageState,
  FormState,
  NewAccounts,
  PageState,
  allowedLoginIDsOf,
  canRemoveLastLoginID,
  constructCustomPageConfig,
  constructCustomPageState,
  constructFormConfig,
  constructFormState,
  constructPageConfig,
  constructPageState,
  customStateForSwitch,
  fromMinutes,
  hasLegacyFlows,
  loginIDsUsedByFlows,
  noWayToLogIn,
  pageOptions,
  toMinutes,
  writeFlowsForSave,
} from "./model";

// apollo.ts constructs an Authgear web client on import.
jest.mock("../../graphql/portal/apollo", () => ({
  usePortalClient: jest.fn(),
}));

function typicalConfig(): PortalAPIAppConfig {
  return {
    id: "app",
    identity: {
      login_id: {
        keys: [
          { type: "email", create_disabled: true },
          { type: "phone" },
          { type: "username" },
        ],
      },
    },
    authentication: {
      identities: ["login_id", "biometric", "anonymous"],
      primary_authenticators: ["password", "oob_otp_sms"],
    },
    verification: {
      claims: {
        email: { enabled: true, required: true },
        phone_number: { enabled: true, required: true },
      },
    },
    authenticator: {
      oob_otp: {
        email: { email_otp_mode: "code" },
        sms: { phone_otp_mode: "sms" },
      },
    },
    ui: { signup_login_flow_enabled: false },
    forgot_password: { valid_periods: { link: "20m", code: "20m" } },
  };
}

function edit(
  config: PortalAPIAppConfig,
  fn: (s: PageState) => void
): PortalAPIAppConfig {
  const initial = constructPageState(config);
  const current = produce(initial, fn);
  return constructPageConfig(config, initial, current, config);
}

describe("page model", () => {
  it("round-trips a typical config unchanged", () => {
    const config = typicalConfig();
    const state = constructPageState(config);
    expect(constructPageConfig(config, state, state, config)).toEqual(config);
  });

  it("reads the typical config", () => {
    const state = constructPageState(typicalConfig());
    expect(state.newAccounts).toBe("page");
    expect(state.loginIDs.map((l) => l.type)).toEqual([
      "email",
      "phone",
      "username",
    ]);
    expect(state.password).toBe(true);
    expect(state.code).toEqual({ email: false, phone: true });
    expect(pageOptions(state)).toEqual({
      signupLoginIDs: "one_of",
      formFields: [],
    });
  });

  it("removing phone removes its key and oob_otp_sms", () => {
    const next = edit(typicalConfig(), (s) => {
      s.loginIDs = s.loginIDs.filter((l) => l.type !== "phone");
    });
    expect(next.identity?.login_id?.keys?.map((k) => k.type)).toEqual([
      "email",
      "username",
    ]);
    expect(next.authentication?.primary_authenticators).toEqual(["password"]);
  });

  it("keeps permission flags on listed keys", () => {
    const next = edit(typicalConfig(), (s) => {
      s.loginIDs = s.loginIDs.filter((l) => l.type !== "phone");
    });
    expect(next.identity?.login_id?.keys?.[0]).toEqual({
      type: "email",
      create_disabled: true,
    });
  });

  it("verify off writes required false and keeps enabled", () => {
    const next = edit(typicalConfig(), (s) => {
      s.loginIDs.find((l) => l.type === "email")!.verify = false;
    });
    expect(next.verification?.claims?.email).toEqual({
      enabled: true,
      required: false,
    });
    expect(next.verification?.claims?.phone_number?.required).toBe(true);
  });

  it("writes the shared expiry to three keys in code mode", () => {
    const next = edit(typicalConfig(), (s) => {
      s.delivery.codeExpirySeconds = 300;
    });
    expect(next.verification?.code_valid_period).toBe("300s");
    expect(next.authenticator?.oob_otp?.email?.valid_periods?.code).toBe(
      "300s"
    );
    expect(next.authenticator?.oob_otp?.sms?.valid_periods?.code).toBe("300s");
  });

  it("does not write email code expiry in login link mode", () => {
    const next = edit(typicalConfig(), (s) => {
      s.delivery.emailMode = "login_link";
      s.delivery.codeExpirySeconds = 300;
    });
    expect(next.authenticator?.oob_otp?.email?.email_otp_mode).toBe(
      "login_link"
    );
    expect(
      next.authenticator?.oob_otp?.email?.valid_periods?.code
    ).toBeUndefined();
    expect(next.authenticator?.oob_otp?.sms?.valid_periods?.code).toBe("300s");
  });

  it("writes wrong tries to the four keys", () => {
    const next = edit(typicalConfig(), (s) => {
      s.delivery.revokeAfterFailedAttempts = 3;
    });
    expect(
      next.authentication?.rate_limits?.oob_otp?.email
        ?.max_failed_attempts_revoke_otp
    ).toBe(3);
    expect(
      next.authentication?.rate_limits?.oob_otp?.sms
        ?.max_failed_attempts_revoke_otp
    ).toBe(3);
    expect(
      next.verification?.rate_limits?.email?.max_failed_attempts_revoke_otp
    ).toBe(3);
    expect(
      next.verification?.rate_limits?.sms?.max_failed_attempts_revoke_otp
    ).toBe(3);
  });

  it("writes recovery methods and valid periods", () => {
    const next = edit(typicalConfig(), (s) => {
      s.recovery.emailLink = false;
      s.recovery.emailCode = true;
      s.recovery.smsCode = false;
      s.recovery.codeValidSeconds = 600;
    });
    expect(next.ui?.forgot_password?.email).toEqual([
      { channel: "email", otp_form: "code" },
    ]);
    expect(next.ui?.forgot_password?.phone).toEqual([]);
    expect(next.forgot_password?.valid_periods?.code).toBe("600s");
  });

  it("canRemoveLastLoginID needs social with a provider or LDAP", () => {
    const config = typicalConfig();
    const state = constructPageState(config);
    expect(canRemoveLastLoginID(state, config)).toBe(false);

    const social = produce(state, (s) => {
      s.socialLogIn = true;
    });
    expect(canRemoveLastLoginID(social, config)).toBe(false);
    const withGoogle = produce(config, (c) => {
      c.identity!.oauth = { providers: [{ alias: "google", type: "google" }] };
    });
    expect(canRemoveLastLoginID(social, withGoogle)).toBe(true);
    expect(canRemoveLastLoginID(state, withGoogle)).toBe(false);

    const withLDAP = produce(config, (c) => {
      c.identity!.ldap = {
        servers: [
          {
            name: "corp",
            url: "ldap://ldap.example.com",
            base_dn: "dc=example,dc=com",
            search_filter_template: "(uid={{ .Username }})",
            user_id_attribute_name: "uid",
          },
        ],
      };
    });
    expect(canRemoveLastLoginID(state, withLDAP)).toBe(true);
  });

  it("noWayToLogIn lists username when password is off", () => {
    const state = produce(constructPageState(typicalConfig()), (s) => {
      s.password = false;
    });
    expect(noWayToLogIn(state)).toEqual(["email", "username"]);
    const withEmailCode = produce(state, (s) => {
      s.code.email = true;
    });
    expect(noWayToLogIn(withEmailCode)).toEqual(["username"]);
  });

  it("leaves unmodelled identities and keys untouched", () => {
    const next = edit(typicalConfig(), (s) => {
      s.passkey = true;
      s.socialLogIn = true;
    });
    expect(next.authentication?.identities).toEqual(
      expect.arrayContaining([
        "login_id",
        "biometric",
        "anonymous",
        "passkey",
        "oauth",
      ])
    );
    expect(next.authentication?.primary_authenticators).toContain("passkey");
    expect(next.forgot_password?.valid_periods?.link).toBe("20m");
  });

  it("never writes authentication_flow", () => {
    const config = typicalConfig();
    const next = edit(config, (s) => {
      s.newAccounts = "admins";
    });
    expect(next.authentication_flow).toBeUndefined();
  });

  const NEW_ACCOUNTS: NewAccounts[] = ["page", "auto", "admins"];
  const FLAGS: Record<NewAccounts, { disabled: boolean; auto: boolean }> = {
    page: { disabled: false, auto: false },
    auto: { disabled: false, auto: true },
    admins: { disabled: true, auto: false },
  };
  function withNewAccounts(from: NewAccounts): PortalAPIAppConfig {
    const config = typicalConfig();
    config.authentication!.public_signup_disabled = FLAGS[from].disabled;
    config.ui!.signup_login_flow_enabled = FLAGS[from].auto;
    return config;
  }
  const NEW_ACCOUNTS_PAIRS = NEW_ACCOUNTS.flatMap((from) =>
    NEW_ACCOUNTS.filter((to) => to !== from).map(
      (to) => [from, to] as [NewAccounts, NewAccounts]
    )
  );

  it.each(NEW_ACCOUNTS_PAIRS)(
    "New accounts %s to %s writes both keys",
    (from, to) => {
      const start = withNewAccounts(from);
      expect(constructPageState(start).newAccounts).toBe(from);
      const next = edit(start, (s) => {
        s.newAccounts = to;
      });
      expect(next.authentication?.public_signup_disabled ?? false).toBe(
        FLAGS[to].disabled
      );
      expect(next.ui?.signup_login_flow_enabled ?? false).toBe(FLAGS[to].auto);
      expect(constructPageState(next).newAccounts).toBe(to);
    }
  );

  it("reads a config holding both flags as admins and writes page", () => {
    const start = typicalConfig();
    start.authentication!.public_signup_disabled = true;
    start.ui!.signup_login_flow_enabled = true;
    expect(constructPageState(start).newAccounts).toBe("admins");
    const next = edit(start, (s) => {
      s.newAccounts = "page";
    });
    expect(constructPageState(next).newAccounts).toBe("page");
    expect(next.ui?.signup_login_flow_enabled ?? false).toBe(false);
  });

  it("edited and edited back writes the input unchanged", () => {
    const config = typicalConfig();
    const initial = constructPageState(config);
    const edited = produce(initial, (s) => {
      s.password = false;
      s.newAccounts = "admins";
    });
    const back = produce(edited, (s) => {
      s.password = true;
      s.newAccounts = "page";
    });
    expect(constructPageConfig(config, initial, back, config)).toEqual(config);
  });

  it("writes every group from a blank page without losing the config", () => {
    const config = typicalConfig();
    const blank = constructPageState({ id: "app" });
    const next = constructPageConfig(
      { id: "app" },
      blank,
      constructPageState(config),
      config
    );
    expect(next.identity).toEqual(config.identity);
    expect(next.authentication?.primary_authenticators).toEqual(
      config.authentication?.primary_authenticators
    );
    expect(next.verification?.claims).toEqual(config.verification?.claims);
    expect(constructPageState(next)).toEqual(constructPageState(config));
  });

  it("verify off for phone writes required false", () => {
    const next = edit(typicalConfig(), (s) => {
      s.loginIDs.find((l) => l.type === "phone")!.verify = false;
    });
    expect(next.verification?.claims?.phone_number).toEqual({
      enabled: true,
      required: false,
    });
    expect(next.verification?.claims?.email?.required).toBe(true);
  });

  it("adding a login ID appends its key and writes verify", () => {
    const start = typicalConfig();
    start.identity!.login_id!.keys = [{ type: "email" }];
    start.authentication!.primary_authenticators = ["password"];
    const next = edit(start, (s) => {
      s.loginIDs.push({ type: "phone", verify: false });
      s.code.phone = true;
    });
    expect(next.identity?.login_id?.keys?.map((k) => k.type)).toEqual([
      "email",
      "phone",
    ]);
    expect(next.verification?.claims?.phone_number?.required).toBe(false);
    expect(next.authentication?.primary_authenticators).toEqual([
      "password",
      "oob_otp_sms",
    ]);
  });

  it("a permission flag change alone rewrites the keys", () => {
    const next = edit(typicalConfig(), (s) => {
      const c = s.rules.loginIDKeyConfigsControl.find(
        (c) => c.value.type === "phone"
      )!;
      c.value.update_disabled = true;
    });
    expect(next.identity?.login_id?.keys).toEqual([
      { type: "email", create_disabled: true },
      { type: "phone", update_disabled: true },
      { type: "username" },
    ]);
  });

  it("a password rule change writes the policy", () => {
    const next = edit(typicalConfig(), (s) => {
      s.rules.authenticatorPasswordConfig.policy!.min_length = 12;
    });
    expect(next.authenticator?.password?.policy?.min_length).toBe(12);
    expect(next.identity?.login_id?.keys).toEqual(
      typicalConfig().identity?.login_id?.keys
    );
  });

  it("an email rule change writes the email type config", () => {
    const next = edit(typicalConfig(), (s) => {
      s.rules.loginIDEmailConfig.block_plus_sign = true;
    });
    expect(next.identity?.login_id?.types?.email?.block_plus_sign).toBe(true);
  });

  it("a phone mode change alone leaves unrelated keys intact", () => {
    const config = typicalConfig();
    const next = edit(config, (s) => {
      s.delivery.phoneMode = "whatsapp";
    });
    expect(next.authenticator?.oob_otp?.sms?.phone_otp_mode).toBe("whatsapp");
    expect(next.identity).toEqual(config.identity);
    expect(next.authentication).toEqual(config.authentication);
    expect(next.verification?.claims).toEqual(config.verification?.claims);
    expect(next.forgot_password).toEqual(config.forgot_password);
    expect(next.ui).toEqual(config.ui);
  });

  function recoveryConfig(): PortalAPIAppConfig {
    const config = typicalConfig();
    config.ui!.forgot_password = {
      email: [
        { channel: "email", otp_form: "link" },
        { channel: "email", otp_form: "code" },
      ],
      phone: [{ channel: "whatsapp", otp_form: "code" }],
    } as never;
    return config;
  }

  it("removing email clears its recovery entries", () => {
    const next = edit(recoveryConfig(), (s) => {
      s.loginIDs = s.loginIDs.filter((l) => l.type !== "email");
    });
    expect(next.ui?.forgot_password?.email).toEqual([]);
    expect(next.ui?.forgot_password?.phone).toEqual([
      { channel: "whatsapp", otp_form: "code" },
    ]);
  });

  it("removing phone clears its SMS recovery entry", () => {
    const next = edit(recoveryConfig(), (s) => {
      s.loginIDs = s.loginIDs.filter((l) => l.type !== "phone");
    });
    expect(next.ui?.forgot_password?.phone).toEqual([]);
    expect(next.ui?.forgot_password?.email).toHaveLength(2);
  });

  it("recovery reads false for a login ID that is not listed", () => {
    const config = recoveryConfig();
    config.identity!.login_id!.keys = [{ type: "username" }];
    const state = constructPageState(config);
    expect(state.recovery.emailLink).toBe(false);
    expect(state.recovery.emailCode).toBe(false);
    expect(state.recovery.smsCode).toBe(false);
  });
});

describe("custom page model", () => {
  function editCustom(
    config: PortalAPIAppConfig,
    fn: (s: CustomPageState) => void
  ): PortalAPIAppConfig {
    const initial = constructCustomPageState(config);
    const current = produce(initial, fn);
    return constructCustomPageConfig(config, initial, current);
  }

  function customConfig(): PortalAPIAppConfig {
    const config = typicalConfig();
    config.identity!.login_id!.types = { email: { block_plus_sign: true } };
    config.authentication!.primary_authenticators = ["password"];
    config.authentication_flow = {
      login_flows: [{ name: "default", steps: [{ type: "identify" }] }],
    };
    return config;
  }

  it("round-trips an untouched config byte-equal", () => {
    const config = customConfig();
    const next = editCustom(config, () => {});
    expect(JSON.stringify(next)).toBe(JSON.stringify(config));
  });

  it("reads allowed login IDs and account settings", () => {
    const state = constructCustomPageState(customConfig());
    expect(state.allowedLoginIDs).toEqual(["email", "phone", "username"]);
    expect(state.accountSettings).toEqual({
      password: true,
      passkey: false,
      oauth: false,
    });
    expect(state.recovery).toEqual({
      linkValidSeconds: 1200,
      codeValidSeconds: 1200,
    });
  });

  it("reads no allowed login ID without login_id identity", () => {
    const config = customConfig();
    config.authentication!.identities = ["oauth"];
    expect(constructCustomPageState(config).allowedLoginIDs).toEqual([]);
  });

  it("Allowed off removes the key and leaves its other settings", () => {
    const next = editCustom(customConfig(), (s) => {
      s.allowedLoginIDs = s.allowedLoginIDs.filter((t) => t !== "email");
    });
    expect(next.identity?.login_id?.keys?.map((k) => k.type)).toEqual([
      "phone",
      "username",
    ]);
    expect(next.identity?.login_id?.types?.email).toEqual({
      block_plus_sign: true,
    });
    expect(next.authentication?.identities).toContain("login_id");
    // Nothing the flows decide is written.
    expect(next.verification).toEqual(typicalConfig().verification);
    expect(next.ui?.forgot_password).toBeUndefined();
  });

  it("Allowed on re-adds a key entry", () => {
    const config = customConfig();
    config.identity!.login_id!.keys = [{ type: "phone" }];
    const next = editCustom(config, (s) => {
      s.allowedLoginIDs = ["phone", "username"];
    });
    expect(next.identity?.login_id?.keys).toEqual([
      { type: "phone" },
      { type: "username" },
    ]);
  });

  it("a rules change with no login ID allowed keeps the keys", () => {
    const config = customConfig();
    config.authentication!.identities = ["oauth"];
    const next = editCustom(config, (s) => {
      expect(s.allowedLoginIDs).toEqual([]);
      const email = s.rules.loginIDKeyConfigsControl.find(
        (c) => c.value.type === "email"
      )!;
      email.value = { ...email.value, update_disabled: true };
    });
    expect(next.identity?.login_id?.keys).toEqual([
      { type: "email", create_disabled: true, update_disabled: true },
      { type: "phone" },
      { type: "username" },
    ]);
    expect(next.authentication?.identities).toEqual(["oauth"]);
  });

  it("a rules change with the allowed set unchanged edits keys in place", () => {
    const config = customConfig();
    config.identity!.login_id!.keys = [
      { type: "username" },
      { type: "email", create_disabled: true },
    ];
    const next = editCustom(config, (s) => {
      const username = s.rules.loginIDKeyConfigsControl.find(
        (c) => c.value.type === "username"
      )!;
      username.value = { ...username.value, delete_disabled: true };
    });
    expect(next.identity?.login_id?.keys).toEqual([
      { type: "username", delete_disabled: true },
      { type: "email", create_disabled: true },
    ]);
  });

  it("Allowed off and on again leaves the config unchanged", () => {
    const config = customConfig();
    const next = editCustom(config, (s) => {
      // Turned back on, email goes to the end of the list.
      s.allowedLoginIDs = ["phone", "username", "email"];
    });
    expect(next).toEqual(config);
  });

  it("allowedLoginIDsOf reads the keys only with login_id on", () => {
    const config = customConfig();
    expect(allowedLoginIDsOf(config)).toEqual(["email", "phone", "username"]);
    config.authentication!.identities = ["oauth"];
    expect(allowedLoginIDsOf(config)).toEqual([]);
  });

  it("login_id is in identities iff a login ID is allowed", () => {
    const off = editCustom(customConfig(), (s) => {
      s.allowedLoginIDs = [];
    });
    expect(off.authentication?.identities).not.toContain("login_id");
    expect(off.authentication?.identities).toContain("biometric");
    const on = editCustom(off, (s) => {
      s.allowedLoginIDs = ["username"];
    });
    expect(on.authentication?.identities).toContain("login_id");
    expect(on.identity?.login_id?.keys).toEqual([{ type: "username" }]);
  });

  it("Password toggles only password in primary authenticators", () => {
    const config = customConfig();
    const off = editCustom(config, (s) => {
      s.accountSettings.password = false;
    });
    expect(off.authentication?.primary_authenticators).toEqual([]);
    expect(off.authentication?.identities).toEqual(
      config.authentication?.identities
    );
    const on = editCustom(off, (s) => {
      s.accountSettings.password = true;
    });
    expect(on.authentication?.primary_authenticators).toEqual(["password"]);
  });

  it("Passkeys toggles identities and primary authenticators", () => {
    const next = editCustom(customConfig(), (s) => {
      s.accountSettings.passkey = true;
    });
    expect(next.authentication?.identities).toContain("passkey");
    expect(next.authentication?.primary_authenticators).toEqual([
      "password",
      "passkey",
    ]);
    const back = editCustom(next, (s) => {
      s.accountSettings.passkey = false;
    });
    expect(back.authentication).toEqual(customConfig().authentication);
  });

  it("Social accounts toggles only oauth in identities", () => {
    const config = customConfig();
    const next = editCustom(config, (s) => {
      s.accountSettings.oauth = true;
    });
    expect(next.authentication?.identities).toContain("oauth");
    expect(next.authentication?.primary_authenticators).toEqual(
      config.authentication?.primary_authenticators
    );
    expect(next.identity).toEqual(config.identity);
  });

  it("writes New accounts, codes, validity and rules", () => {
    const next = editCustom(customConfig(), (s) => {
      s.newAccounts = "admins";
      s.delivery.codeExpirySeconds = 600;
      s.recovery.linkValidSeconds = 300;
      s.rules.loginIDEmailConfig.case_sensitive = true;
    });
    expect(next.authentication?.public_signup_disabled).toBe(true);
    expect(next.verification?.code_valid_period).toBe("600s");
    expect(next.forgot_password?.valid_periods?.link).toBe("300s");
    expect(next.identity?.login_id?.types?.email?.case_sensitive).toBe(true);
  });

  it("never reads or writes authentication_flow", () => {
    const config = customConfig();
    const flows = JSON.stringify(config.authentication_flow);
    const next = editCustom(config, (s) => {
      s.newAccounts = "auto";
      s.allowedLoginIDs = [];
      s.accountSettings.password = false;
    });
    expect(JSON.stringify(next.authentication_flow)).toBe(flows);
    const bare = typicalConfig();
    expect(
      editCustom(bare, (s) => {
        s.allowedLoginIDs = ["email"];
      }).authentication_flow
    ).toBeUndefined();
  });

  it("loginIDsUsedByFlows walks every flow type and nested one_of", () => {
    const identify = (id: string) => ({
      type: "identify",
      one_of: [{ identification: id }],
    });
    const config: PortalAPIAppConfig = {
      id: "app",
      authentication_flow: {
        signup_flows: [{ name: "default", steps: [identify("email")] }],
        promote_flows: [{ name: "p", steps: [identify("phone")] }],
        login_flows: [
          {
            name: "deep",
            steps: [
              {
                type: "identify",
                one_of: [
                  { identification: "oauth" },
                  {
                    identification: "id_token",
                    steps: [
                      {
                        type: "identify",
                        one_of: [
                          {
                            identification: "username",
                            steps: [identify("email")],
                          },
                        ],
                      },
                    ],
                  },
                ],
              },
            ],
          },
        ],
        signup_login_flows: [{ name: "sl", steps: [identify("phone")] }],
        reauth_flows: [{ name: "r", steps: [identify("email")] }],
        account_recovery_flows: [{ name: "a", steps: [identify("username")] }],
      },
    };
    const used = loginIDsUsedByFlows(config);
    expect(used.email).toEqual([
      { type: "signup", name: "default" },
      { type: "login", name: "deep" },
      { type: "reauth", name: "r" },
    ]);
    expect(used.phone).toEqual([
      { type: "signup_login", name: "sl" },
      { type: "promote", name: "p" },
    ]);
    expect(used.username).toEqual([
      { type: "login", name: "deep" },
      { type: "account_recovery", name: "a" },
    ]);
  });

  it("loginIDsUsedByFlows is empty without flows", () => {
    expect(loginIDsUsedByFlows({ id: "app" })).toEqual({
      email: [],
      phone: [],
      username: [],
    });
  });
});

describe("form model", () => {
  function customConfig(): PortalAPIAppConfig {
    const config = typicalConfig();
    config.authentication_flow = {
      login_flows: [{ name: "default", steps: [{ type: "identify" }] }],
    };
    return config;
  }

  // Edits both shapes, so the result tells which writer ran.
  function editForm(
    config: PortalAPIAppConfig,
    flags: Partial<Pick<FormState, "switchBack" | "switchToCustom">>
  ): PortalAPIAppConfig {
    const initial = constructFormState(config);
    expect(initial.switchBack).toBe(false);
    expect(initial.switchToCustom).toBe(false);
    const current = produce(initial, (s) => {
      Object.assign(s, flags);
      s.standard.password = false;
      s.custom.recovery.linkValidSeconds = 600;
    });
    return constructFormConfig(config, initial, current, config);
  }

  it("writes the standard settings in standard mode", () => {
    const next = editForm(typicalConfig(), {});
    expect(next.authentication?.primary_authenticators).not.toContain(
      "password"
    );
    expect(next.forgot_password?.valid_periods?.link).toBe("20m");
  });

  it("writes both shapes' edits when switching to custom", () => {
    const next = editForm(typicalConfig(), { switchToCustom: true });
    expect(next.authentication?.primary_authenticators).not.toContain(
      "password"
    );
    // The Login IDs and codes edit made after Use custom auth flows.
    expect(next.forgot_password?.valid_periods?.link).toBe("600s");
  });

  it("switching writes the standard edits alone when the custom state is derived from them", () => {
    const config = typicalConfig();
    const initial = constructFormState(config);
    const standard = produce(initial.standard, (s) => {
      s.loginIDs = s.loginIDs.filter((l) => l.type !== "phone");
      s.password = false;
      s.newAccounts = "auto";
      s.rules.authenticatorPasswordConfig.policy!.min_length = 12;
    });
    const switched: FormState = {
      ...initial,
      standard,
      custom: customStateForSwitch(config, initial.standard, standard),
      switchToCustom: true,
    };
    expect(switched.custom.allowedLoginIDs).toEqual(["email", "username"]);
    expect(constructFormConfig(config, initial, switched, config)).toEqual(
      constructPageConfig(config, initial.standard, standard, config)
    );
  });

  it("switching keeps a New accounts change made after the switch", () => {
    const config = typicalConfig();
    const initial = constructFormState(config);
    const switched = produce(initial, (s) => {
      s.switchToCustom = true;
      s.custom = customStateForSwitch(config, initial.standard, s.standard);
      // New accounts edits the standard shape while the switch is pending.
      s.standard.newAccounts = "admins";
    });
    const next = constructFormConfig(config, initial, switched, config);
    expect(next.authentication?.public_signup_disabled).toBe(true);
  });

  it("writes only the custom settings in custom mode", () => {
    const config = customConfig();
    const next = editForm(config, {});
    expect(next.authentication?.primary_authenticators).toContain("password");
    expect(next.forgot_password?.valid_periods?.link).toBe("600s");
    expect(next.authentication_flow).toBe(config.authentication_flow);
  });

  it("writes the standard settings after Switch back, dropping custom edits", () => {
    const next = editForm(customConfig(), { switchBack: true });
    expect(next.authentication?.primary_authenticators).not.toContain(
      "password"
    );
    expect(next.forgot_password?.valid_periods?.link).toBe("20m");
  });
});

describe("writeFlowsForSave", () => {
  const built: StandardFlows = {
    signup: { name: "default", standard: true, steps: [] },
    promote: { name: "default", standard: true, steps: [] },
    login: { name: "default", standard: true, steps: [] },
    signupLogin: { name: "default", standard: true, steps: [] },
    reauth: { name: "default", standard: true, steps: [] },
    accountRecovery: null,
  };

  function configWith(standard: boolean): PortalAPIAppConfig {
    return {
      id: "app",
      authentication_flow: {
        login_flows: [
          { name: "default", standard, steps: [{ type: "identify" }] },
        ],
      },
    };
  }

  function save(
    config: PortalAPIAppConfig,
    flags: Partial<Pick<FormState, "switchBack" | "switchToCustom">>
  ) {
    const state = { ...constructFormState(config), ...flags };
    const build = jest.fn(async () => Promise.resolve(built));
    return { build, result: writeFlowsForSave(config, state, build) };
  }

  it("writes the marked build in standard mode", async () => {
    const { build, result } = save(configWith(true), {});
    const next = await result;
    expect(build).toHaveBeenCalledTimes(1);
    expect(next.authentication_flow?.login_flows).toEqual([built.login]);
  });

  it("writes the marked build after Switch back", async () => {
    const { result } = save(configWith(false), { switchBack: true });
    expect((await result).authentication_flow?.login_flows).toEqual([
      built.login,
    ]);
  });

  it("writes the build without the marker when switching to custom", async () => {
    const { result } = save(configWith(true), { switchToCustom: true });
    expect((await result).authentication_flow?.login_flows).toEqual([
      { name: "default", steps: [] },
    ]);
  });

  it("writes no flows in custom mode", async () => {
    const config = configWith(false);
    const { build, result } = save(config, {});
    expect(await result).toBe(config);
    expect(build).not.toHaveBeenCalled();
  });
});

describe("hasLegacyFlows", () => {
  it("is false with no flows and no groups", () => {
    expect(hasLegacyFlows(typicalConfig())).toBe(false);
  });

  it("is false with only default flows", () => {
    const config = typicalConfig();
    config.authentication_flow = {
      signup_flows: [{ name: "default", steps: [] }],
      reauth_flows: [{ name: "default", steps: [] }],
    };
    expect(hasLegacyFlows(config)).toBe(false);
  });

  it("is true with a non-default flow of any type", () => {
    const config = typicalConfig();
    config.authentication_flow = {
      reauth_flows: [
        { name: "default", steps: [] },
        { name: "strict", steps: [] },
      ],
    };
    expect(hasLegacyFlows(config)).toBe(true);
  });

  it("is true with a flow group", () => {
    const config = typicalConfig();
    config.ui = {
      authentication_flow: {
        groups: [
          { name: "default", flows: [{ type: "login", name: "default" }] },
        ],
      },
    };
    expect(hasLegacyFlows(config)).toBe(true);
  });
});

describe("form model flow edits", () => {
  // Custom mode: the default flow has no standard marker.
  function configWithFlows(standard: boolean): PortalAPIAppConfig {
    const config = typicalConfig();
    config.authentication_flow = {
      login_flows: [
        { name: "default", standard, steps: [{ type: "identify" }] },
        { name: "partner", steps: [{ type: "identify" }] },
      ],
    };
    config.ui = {
      signup_login_flow_enabled: false,
      authentication_flow: {
        groups: [
          { name: "partners", flows: [{ type: "login", name: "partner" }] },
        ],
      },
    };
    return config;
  }

  function editFlows(
    config: PortalAPIAppConfig,
    flags: Partial<Pick<FormState, "switchBack" | "switchToCustom">>
  ): PortalAPIAppConfig {
    const initial = constructFormState(config);
    expect(initial.flowEdits).toEqual([]);
    const current = produce(initial, (s) => {
      Object.assign(s, flags);
      s.flowEdits = [
        {
          kind: "flow",
          action: { kind: "delete", type: "login", name: "partner" },
        },
        { kind: "group", action: { kind: "delete", name: "partners" } },
      ];
    });
    return constructFormConfig(config, initial, current, config);
  }

  function expectApplied(next: PortalAPIAppConfig): void {
    expect(
      (next.authentication_flow?.login_flows ?? []).map((f) => f.name)
    ).toEqual(["default"]);
    expect(next.ui?.authentication_flow?.groups ?? []).toEqual([]);
  }

  it("applies them in standard mode", () => {
    expectApplied(editFlows(configWithFlows(true), {}));
  });

  it("applies them in custom mode", () => {
    expectApplied(editFlows(configWithFlows(false), {}));
  });

  it("applies them after Switch back", () => {
    expectApplied(editFlows(configWithFlows(false), { switchBack: true }));
  });

  it("applies them when switching to custom", () => {
    expectApplied(editFlows(configWithFlows(true), { switchToCustom: true }));
  });

  it.each([
    ["custom", false],
    ["standard", true],
  ])("changes nothing with no edits in %s mode", (_mode, standard) => {
    const config = configWithFlows(standard);
    const initial = constructFormState(config);
    expect(constructFormConfig(config, initial, initial, config)).toEqual(
      config
    );
  });
});

describe("minutes fields", () => {
  it("fromMinutes reads minutes as whole seconds", () => {
    expect(fromMinutes("20", 60)).toBe(1200);
    expect(fromMinutes("1.5", 60)).toBe(90);
    expect(fromMinutes("", 60)).toBeUndefined();
  });

  it("fromMinutes keeps the fallback for input it can't read", () => {
    expect(fromMinutes("-3", 60)).toBe(60);
    expect(fromMinutes("abc", undefined)).toBeUndefined();
  });

  it("toMinutes shows seconds as minutes to two places", () => {
    expect(toMinutes(1200)).toBe("20");
    expect(toMinutes(100)).toBe("1.67");
    expect(toMinutes(undefined)).toBe("");
  });
});
