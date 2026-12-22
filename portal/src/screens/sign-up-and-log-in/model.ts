import { produce } from "immer";
import {
  AccountRecoveryChannel,
  AccountRecoveryCodeChannel,
  AccountRecoveryCodeForm,
  AuthenticatorPasswordConfig,
  AuthenticatorPhoneOTPMode,
  IdentityType,
  LoginIDKeyConfig,
  LoginIDKeyType,
  AuthenticationFlowConfig,
  AuthenticationFlowStepConfig,
  PortalAPIAppConfig,
  PrimaryAuthenticatorType,
  RateLimitConfig,
  loginIDKeyTypes,
} from "../../types";
import { clearEmptyObject } from "../../util/misc";
import { formatDuration, parseDuration } from "../../util/duration";
import {
  ensurePositiveNumber,
  parseNumber,
  tryProduce,
} from "../../util/input";
import {
  ControlList,
  PhoneRulesFormState,
} from "../../graphql/portal/loginIDRules/shared";
import {
  DEFAULT_FLOW_NAME,
  FlowType,
  flowListKey,
  flowTypes,
} from "../../graphql/portal/authflows/model";
import {
  ListEdit,
  applyListEdits,
} from "../../graphql/portal/authflows/list/edits";
import {
  SignupLoginIDsMode,
  StandardFlows,
  StandardOptions,
  isStandardMode,
  readStandardOptions,
  writeCustomFlows,
  writeStandardFlows,
} from "../../graphql/portal/standardFlows/standardFlows";

export type LoginIDType = LoginIDKeyType;

export const loginIDNameIDs: Record<LoginIDType, string> = {
  email: "login-id-key.email",
  phone: "login-id-key.phone",
  username: "login-id-key.username",
};

// Periods are shown in minutes and kept in seconds.
export function toMinutes(seconds: number | undefined): string {
  return seconds == null ? "" : String(Math.round((seconds / 60) * 100) / 100);
}

// A minutes field's input as seconds; empty clears it, and input that is not
// a positive number keeps fallback.
export function fromMinutes(
  value: string,
  fallback: number | undefined
): number | undefined {
  return tryProduce(fallback, () => {
    const num = parseNumber(value);
    return num == null ? undefined : Math.round(ensurePositiveNumber(num) * 60);
  });
}
export type NewAccounts = "page" | "auto" | "admins";

// What the rules drawers read and write. A screen adds `resources` to
// satisfy PhoneRulesFormState.
export type PageRules = Omit<PhoneRulesFormState, "resources"> & {
  authenticatorPasswordConfig: AuthenticatorPasswordConfig;
};

export interface PageState {
  newAccounts: NewAccounts;
  // Listed order.
  loginIDs: { type: LoginIDType; verify: boolean }[];
  signupLoginIDs: SignupLoginIDsMode;
  passkey: boolean;
  password: boolean;
  code: { email: boolean; phone: boolean };
  socialLogIn: boolean;
  delivery: {
    emailMode: "code" | "login_link";
    phoneMode: AuthenticatorPhoneOTPMode;
    emailResendSeconds?: number;
    phoneResendSeconds?: number;
    emailDailyLimit?: number;
    phoneDailyLimit?: number;
    codeExpirySeconds?: number;
    revokeAfterFailedAttempts?: number;
  };
  recovery: {
    emailLink: boolean;
    emailCode: boolean;
    smsCode: boolean;
    linkValidSeconds?: number;
    codeValidSeconds?: number;
  };
  formFields: { pointer: string; required: boolean }[];
  rules: PageRules;
}

const DEFAULT_EMAIL_OTP_MODE = "code";
const DEFAULT_PHONE_OTP_MODE: AuthenticatorPhoneOTPMode = "whatsapp_sms";

function parseOptionalDuration(s: string | undefined): number | undefined {
  if (s == null || s === "") {
    return undefined;
  }
  return parseDuration(s);
}

function getRateLimitDailyLimit(
  config: RateLimitConfig | undefined
): number | undefined {
  if (config?.enabled) {
    const { burst, period } = config;
    const secondsPerDay = 24 * 60 * 60;
    const days = period ? parseDuration(period) / secondsPerDay : 1;
    return (burst ?? 1) / days;
  }
  return undefined;
}

function getConsistentValue<T>(...values: T[]): T | undefined {
  const first = values[0];
  return values.every((v) => v === first) ? first : undefined;
}

function setEnable<T extends string>(
  arr: T[],
  value: T,
  enabled: boolean
): T[] {
  const has = arr.includes(value);
  if (enabled) {
    return has ? arr : [...arr, value];
  }
  return has ? arr.filter((v) => v !== value) : arr;
}

// State objects are frozen by immer, but clearEmptyObject mutates the config.
function clone<T>(v: T): T {
  return JSON.parse(JSON.stringify(v)) as T;
}

function same(a: unknown, b: unknown): boolean {
  return JSON.stringify(a) === JSON.stringify(b);
}

function newAccountsOf(config: PortalAPIAppConfig): NewAccounts {
  if (config.authentication?.public_signup_disabled) {
    return "admins";
  }
  return config.ui?.signup_login_flow_enabled ? "auto" : "page";
}

function readRules(config: PortalAPIAppConfig): PageRules {
  const keys = config.identity?.login_id?.keys ?? [];
  const control: ControlList<LoginIDKeyConfig> = [];
  for (const k of keys) {
    if (
      loginIDKeyTypes.includes(k.type) &&
      !control.some((c) => c.value.type === k.type)
    ) {
      control.push({ isChecked: true, isDisabled: false, value: k });
    }
  }
  for (const type of loginIDKeyTypes) {
    if (!control.some((c) => c.value.type === type)) {
      control.push({ isChecked: false, isDisabled: false, value: { type } });
    }
  }
  const email = config.identity?.login_id?.types?.email;
  const username = config.identity?.login_id?.types?.username;
  const password = config.authenticator?.password;
  return {
    loginIDKeyConfigsControl: control,
    loginIDEmailConfig: {
      block_plus_sign: email?.block_plus_sign ?? false,
      case_sensitive: email?.case_sensitive ?? false,
      ignore_dot_sign: email?.ignore_dot_sign ?? false,
      domain_blocklist_enabled: email?.domain_blocklist_enabled ?? false,
      domain_allowlist_enabled: email?.domain_allowlist_enabled ?? false,
      block_free_email_provider_domains:
        email?.block_free_email_provider_domains ?? false,
      block_disposable_email_domains:
        email?.block_disposable_email_domains ?? false,
    },
    loginIDUsernameConfig: {
      block_reserved_usernames: username?.block_reserved_usernames ?? true,
      exclude_keywords_enabled: username?.exclude_keywords_enabled ?? false,
      ascii_only: username?.ascii_only ?? true,
      case_sensitive: username?.case_sensitive ?? false,
    },
    phoneInputConfig: {
      allowlist: config.ui?.phone_input?.allowlist ?? [],
      pinned_list: config.ui?.phone_input?.pinned_list ?? [],
      preselect_by_ip_disabled:
        config.ui?.phone_input?.preselect_by_ip_disabled ?? false,
      validation: config.ui?.phone_input?.validation ?? {},
    },
    authenticatorPasswordConfig: {
      force_change: password?.force_change,
      policy: {
        min_length: password?.policy?.min_length ?? 8,
        uppercase_required: password?.policy?.uppercase_required ?? false,
        lowercase_required: password?.policy?.lowercase_required ?? false,
        alphabet_required: password?.policy?.alphabet_required ?? false,
        digit_required: password?.policy?.digit_required ?? false,
        symbol_required: password?.policy?.symbol_required ?? false,
        minimum_guessable_level:
          password?.policy?.minimum_guessable_level ?? (0 as const),
        excluded_keywords: password?.policy?.excluded_keywords ?? [],
        history_size: password?.policy?.history_size ?? 0,
        history_days: password?.policy?.history_days ?? 0,
      },
      expiry: {
        force_change: {
          enabled: password?.expiry?.force_change?.enabled,
          duration_since_last_update:
            password?.expiry?.force_change?.duration_since_last_update,
        },
      },
    },
  };
}

function readDelivery(config: PortalAPIAppConfig): PageState["delivery"] {
  const emailMode =
    config.authenticator?.oob_otp?.email?.email_otp_mode ??
    DEFAULT_EMAIL_OTP_MODE;
  const expiryCandidates = [
    parseOptionalDuration(
      config.authenticator?.oob_otp?.sms?.valid_periods?.code
    ),
    parseOptionalDuration(config.verification?.code_valid_period),
  ];
  if (emailMode !== "login_link") {
    expiryCandidates.push(
      parseOptionalDuration(
        config.authenticator?.oob_otp?.email?.valid_periods?.code
      )
    );
  }
  const authRL = config.authentication?.rate_limits?.oob_otp;
  const verRL = config.verification?.rate_limits;
  const revoke = getConsistentValue(
    authRL?.sms?.max_failed_attempts_revoke_otp,
    verRL?.sms?.max_failed_attempts_revoke_otp,
    authRL?.email?.max_failed_attempts_revoke_otp,
    verRL?.email?.max_failed_attempts_revoke_otp
  );
  return {
    emailMode,
    phoneMode:
      config.authenticator?.oob_otp?.sms?.phone_otp_mode ??
      DEFAULT_PHONE_OTP_MODE,
    emailResendSeconds: getConsistentValue(
      parseOptionalDuration(authRL?.email?.trigger_cooldown),
      parseOptionalDuration(verRL?.email?.trigger_cooldown)
    ),
    phoneResendSeconds: getConsistentValue(
      parseOptionalDuration(authRL?.sms?.trigger_cooldown),
      parseOptionalDuration(verRL?.sms?.trigger_cooldown)
    ),
    emailDailyLimit: getRateLimitDailyLimit(verRL?.email?.trigger_per_user),
    phoneDailyLimit: getRateLimitDailyLimit(
      config.messaging?.rate_limits?.sms_per_target
    ),
    codeExpirySeconds: getConsistentValue(...expiryCandidates),
    revokeAfterFailedAttempts: (revoke ?? 0) === 0 ? undefined : revoke,
  };
}

function readRecovery(
  config: PortalAPIAppConfig,
  listed: LoginIDType[]
): PageState["recovery"] {
  // The server defaults: email by link, phone by SMS code.
  const email = config.ui?.forgot_password?.email ?? [
    {
      channel: AccountRecoveryCodeChannel.Email,
      otp_form: AccountRecoveryCodeForm.Link,
    },
  ];
  const phone = config.ui?.forgot_password?.phone ?? [
    {
      channel: AccountRecoveryCodeChannel.SMS,
      otp_form: AccountRecoveryCodeForm.Code,
    },
  ];
  return {
    // A method counts only while its login ID is listed.
    emailLink:
      listed.includes("email") &&
      email.some((c) => c.otp_form === AccountRecoveryCodeForm.Link),
    emailCode:
      listed.includes("email") &&
      email.some((c) => c.otp_form === AccountRecoveryCodeForm.Code),
    smsCode: listed.includes("phone") && phone.length > 0,
    linkValidSeconds: parseOptionalDuration(
      config.forgot_password?.valid_periods?.link
    ),
    codeValidSeconds: parseOptionalDuration(
      config.forgot_password?.valid_periods?.code
    ),
  };
}

export function constructPageState(config: PortalAPIAppConfig): PageState {
  const identities = config.authentication?.identities ?? [];
  const primary = config.authentication?.primary_authenticators ?? [];
  const options = readStandardOptions(config);
  const rules = readRules(config);
  const claims = config.verification?.claims;
  const loginIDs = identities.includes("login_id")
    ? rules.loginIDKeyConfigsControl
        .filter((c) => c.isChecked)
        .map((c) => ({
          type: c.value.type,
          verify:
            c.value.type === "email"
              ? claims?.email?.required ?? true
              : c.value.type === "phone"
              ? claims?.phone_number?.required ?? true
              : false,
        }))
    : [];
  return {
    newAccounts: newAccountsOf(config),
    loginIDs,
    signupLoginIDs: options.signupLoginIDs,
    passkey: primary.includes("passkey"),
    password: primary.includes("password"),
    code: {
      email: primary.includes("oob_otp_email"),
      phone: primary.includes("oob_otp_sms"),
    },
    socialLogIn: identities.includes("oauth"),
    delivery: readDelivery(config),
    recovery: readRecovery(
      config,
      loginIDs.map((l) => l.type)
    ),
    formFields: options.formFields,
    rules,
  };
}

export function pageOptions(state: PageState): StandardOptions {
  return {
    signupLoginIDs: state.signupLoginIDs,
    formFields: state.formFields,
  };
}

function writeDelivery(
  config: PortalAPIAppConfig,
  d: PageState["delivery"]
): void {
  config.authentication ??= {};
  config.authentication.rate_limits ??= {};
  config.authentication.rate_limits.oob_otp ??= {};
  const authRL = config.authentication.rate_limits.oob_otp;
  authRL.email ??= {};
  authRL.sms ??= {};
  config.verification ??= {};
  config.verification.rate_limits ??= {};
  const verRL = config.verification.rate_limits;
  verRL.email ??= {};
  verRL.sms ??= {};
  config.messaging ??= {};
  config.messaging.rate_limits ??= {};
  config.authenticator ??= {};
  config.authenticator.oob_otp ??= {};
  const oob = config.authenticator.oob_otp;
  oob.email ??= {};
  oob.sms ??= {};

  oob.email.email_otp_mode = d.emailMode;
  oob.sms.phone_otp_mode = d.phoneMode;

  const seconds = (n: number | undefined) =>
    n == null ? undefined : formatDuration(n, "s");

  // One expiry for every code. Login-link mode leaves the email code alone.
  const expiry = seconds(d.codeExpirySeconds);
  oob.sms.valid_periods ??= {};
  oob.sms.valid_periods.code = expiry;
  config.verification.code_valid_period = expiry;
  if (d.emailMode !== "login_link") {
    oob.email.valid_periods ??= {};
    oob.email.valid_periods.code = expiry;
  }

  authRL.email.trigger_cooldown = seconds(d.emailResendSeconds);
  verRL.email.trigger_cooldown = seconds(d.emailResendSeconds);
  authRL.sms.trigger_cooldown = seconds(d.phoneResendSeconds);
  verRL.sms.trigger_cooldown = seconds(d.phoneResendSeconds);

  // One wrong-tries limit, written to every key.
  authRL.email.max_failed_attempts_revoke_otp = d.revokeAfterFailedAttempts;
  authRL.sms.max_failed_attempts_revoke_otp = d.revokeAfterFailedAttempts;
  verRL.email.max_failed_attempts_revoke_otp = d.revokeAfterFailedAttempts;
  verRL.sms.max_failed_attempts_revoke_otp = d.revokeAfterFailedAttempts;

  verRL.email.trigger_per_user =
    d.emailDailyLimit == null
      ? { enabled: false }
      : { enabled: true, period: "24h", burst: d.emailDailyLimit };
  config.messaging.rate_limits.sms_per_target =
    d.phoneDailyLimit == null
      ? { enabled: false }
      : { enabled: true, period: "24h", burst: d.phoneDailyLimit };
}

function writeRecoveryValidity(
  config: PortalAPIAppConfig,
  r: Pick<PageState["recovery"], "linkValidSeconds" | "codeValidSeconds">
): void {
  config.forgot_password ??= {};
  if (r.linkValidSeconds != null) {
    config.forgot_password.valid_periods ??= {};
    config.forgot_password.valid_periods.link = formatDuration(
      r.linkValidSeconds,
      "s"
    );
  }
  if (r.codeValidSeconds != null) {
    config.forgot_password.valid_periods ??= {};
    config.forgot_password.valid_periods.code = formatDuration(
      r.codeValidSeconds,
      "s"
    );
  }
}

function writeRecovery(
  config: PortalAPIAppConfig,
  r: PageState["recovery"],
  listed: LoginIDType[]
): void {
  const hasEmail = listed.includes("email");
  const hasPhone = listed.includes("phone");
  config.ui ??= {};
  config.ui.forgot_password ??= {};
  const email: AccountRecoveryChannel[] = [];
  if (hasEmail && r.emailLink) {
    email.push({
      channel: AccountRecoveryCodeChannel.Email,
      otp_form: AccountRecoveryCodeForm.Link,
    });
  }
  if (hasEmail && r.emailCode) {
    email.push({
      channel: AccountRecoveryCodeChannel.Email,
      otp_form: AccountRecoveryCodeForm.Code,
    });
  }
  config.ui.forgot_password.email = email;

  const existingPhone = config.ui.forgot_password.phone ?? [];
  if (!hasPhone || !r.smsCode) {
    config.ui.forgot_password.phone = [];
  } else if (existingPhone.length === 0) {
    config.ui.forgot_password.phone = [
      {
        channel: AccountRecoveryCodeChannel.SMS,
        otp_form: AccountRecoveryCodeForm.Code,
      },
    ];
  }

  writeRecoveryValidity(config, r);
}

function writeLoginIDKeys(
  config: PortalAPIAppConfig,
  types: LoginIDType[],
  rules: PageRules
): void {
  config.identity ??= {};
  config.identity.login_id ??= {};
  config.identity.login_id.keys = types.map((type) =>
    clone(
      rules.loginIDKeyConfigsControl.find((c) => c.value.type === type)
        ?.value ?? { type }
    )
  );
}

// Each type's first key entry takes its rules' value; order and other
// entries stay.
function editLoginIDKeysInPlace(
  config: PortalAPIAppConfig,
  rules: PageRules
): void {
  const keys = config.identity?.login_id?.keys;
  if (keys == null) {
    return;
  }
  const seen = new Set<LoginIDType>();
  config.identity!.login_id!.keys = keys.map((k) => {
    const control = rules.loginIDKeyConfigsControl.find(
      (c) => c.value.type === k.type
    );
    if (control == null || seen.has(k.type)) {
      return k;
    }
    seen.add(k.type);
    return clone(control.value);
  });
}

function rulesOf(r: PageRules) {
  return [
    r.loginIDEmailConfig,
    r.loginIDUsernameConfig,
    r.phoneInputConfig,
    r.authenticatorPasswordConfig,
  ];
}

function writeRules(config: PortalAPIAppConfig, rules: PageRules): void {
  config.identity ??= {};
  config.identity.login_id ??= {};
  config.identity.login_id.types ??= {};
  config.identity.login_id.types.email = clone(rules.loginIDEmailConfig);
  config.identity.login_id.types.username = clone(rules.loginIDUsernameConfig);
  config.ui ??= {};
  config.ui.phone_input = clone(rules.phoneInputConfig);
  // Only force_change, policy and expiry; the state may carry deprecated
  // fields from SetDefaults.
  const pw = clone(rules.authenticatorPasswordConfig);
  config.authenticator ??= {};
  config.authenticator.password = {
    force_change: pw.force_change,
    policy: pw.policy,
    expiry: pw.expiry,
  };
}

// Settings only, never flows. A group of settings is written only when the
// page changed it, so a config the page did not touch is left as it is.
export function constructPageConfig(
  config: PortalAPIAppConfig,
  initial: PageState,
  current: PageState,
  _effectiveConfig: PortalAPIAppConfig
): PortalAPIAppConfig {
  return produce(config, (config) => {
    if (initial.newAccounts !== current.newAccounts) {
      config.authentication ??= {};
      config.authentication.public_signup_disabled =
        current.newAccounts === "admins";
      config.ui ??= {};
      config.ui.signup_login_flow_enabled = current.newAccounts === "auto";
    }

    const loginIDsChanged = !same(
      initial.loginIDs.map((l) => l.type),
      current.loginIDs.map((l) => l.type)
    );
    if (
      loginIDsChanged ||
      !same(
        initial.rules.loginIDKeyConfigsControl,
        current.rules.loginIDKeyConfigsControl
      )
    ) {
      writeLoginIDKeys(
        config,
        current.loginIDs.map((l) => l.type),
        current.rules
      );
    }

    if (!same(initial.loginIDs, current.loginIDs)) {
      config.verification ??= {};
      config.verification.claims ??= {};
      for (const l of current.loginIDs) {
        if (l.type === "email") {
          config.verification.claims.email = {
            ...config.verification.claims.email,
            enabled: true,
            required: l.verify,
          };
        } else if (l.type === "phone") {
          config.verification.claims.phone_number = {
            ...config.verification.claims.phone_number,
            enabled: true,
            required: l.verify,
          };
        }
      }
    }

    const hasLoginID = (t: LoginIDType) =>
      current.loginIDs.some((l) => l.type === t);
    const methods = (s: PageState) => [
      s.loginIDs.map((l) => l.type),
      s.passkey,
      s.password,
      s.code,
      s.socialLogIn,
    ];
    if (!same(methods(initial), methods(current))) {
      config.authentication ??= {};
      let identities: IdentityType[] = config.authentication.identities ?? [];
      identities = setEnable(
        identities,
        "login_id",
        current.loginIDs.length > 0
      );
      identities = setEnable(identities, "oauth", current.socialLogIn);
      identities = setEnable(identities, "passkey", current.passkey);
      config.authentication.identities = identities;

      let primary: PrimaryAuthenticatorType[] =
        config.authentication.primary_authenticators ?? [];
      primary = setEnable(primary, "passkey", current.passkey);
      primary = setEnable(primary, "password", current.password);
      primary = setEnable(
        primary,
        "oob_otp_email",
        current.code.email && hasLoginID("email")
      );
      primary = setEnable(
        primary,
        "oob_otp_sms",
        current.code.phone && hasLoginID("phone")
      );
      config.authentication.primary_authenticators = primary;
    }

    if (!same(initial.delivery, current.delivery)) {
      writeDelivery(config, current.delivery);
    }
    if (loginIDsChanged || !same(initial.recovery, current.recovery)) {
      writeRecovery(
        config,
        current.recovery,
        current.loginIDs.map((l) => l.type)
      );
    }

    if (!same(rulesOf(initial.rules), rulesOf(current.rules))) {
      writeRules(config, current.rules);
    }

    clearEmptyObject(config);
  });
}

// Custom mode: the settings that hold whatever the flows say. What a flow
// decides (login methods, verify claims, recovery methods, form fields) is
// never read or written here.
export type CustomPageState = Pick<
  PageState,
  "newAccounts" | "delivery" | "rules"
> & {
  allowedLoginIDs: LoginIDType[];
  accountSettings: { password: boolean; passkey: boolean; oauth: boolean };
  recovery: Pick<
    PageState["recovery"],
    "linkValidSeconds" | "codeValidSeconds"
  >;
};

// The login IDs a flow may ask for: those in identity.login_id.keys, while
// login_id is an identity. Standard mode lists the same ones on Methods.
export function allowedLoginIDsOf(config: PortalAPIAppConfig): LoginIDType[] {
  if (!(config.authentication?.identities ?? []).includes("login_id")) {
    return [];
  }
  return readRules(config)
    .loginIDKeyConfigsControl.filter((c) => c.isChecked)
    .map((c) => c.value.type);
}

export function constructCustomPageState(
  config: PortalAPIAppConfig
): CustomPageState {
  const identities = config.authentication?.identities ?? [];
  const primary = config.authentication?.primary_authenticators ?? [];
  const rules = readRules(config);
  return {
    newAccounts: newAccountsOf(config),
    allowedLoginIDs: allowedLoginIDsOf(config),
    accountSettings: {
      password: primary.includes("password"),
      passkey: primary.includes("passkey") && identities.includes("passkey"),
      oauth: identities.includes("oauth"),
    },
    delivery: readDelivery(config),
    recovery: {
      linkValidSeconds: parseOptionalDuration(
        config.forgot_password?.valid_periods?.link
      ),
      codeValidSeconds: parseOptionalDuration(
        config.forgot_password?.valid_periods?.code
      ),
    },
    rules,
  };
}

// Never touches authentication_flow. A group is written only when the page
// changed it.
export function constructCustomPageConfig(
  config: PortalAPIAppConfig,
  initial: CustomPageState,
  current: CustomPageState
): PortalAPIAppConfig {
  return produce(config, (config) => {
    if (initial.newAccounts !== current.newAccounts) {
      config.authentication ??= {};
      config.authentication.public_signup_disabled =
        current.newAccounts === "admins";
      config.ui ??= {};
      config.ui.signup_login_flow_enabled = current.newAccounts === "auto";
    }

    // As a set: turning a login ID off and on again only moves it.
    const allowedChanged = !same(
      [...initial.allowedLoginIDs].sort(),
      [...current.allowedLoginIDs].sort()
    );
    if (allowedChanged) {
      writeLoginIDKeys(config, current.allowedLoginIDs, current.rules);
    } else if (
      !same(
        initial.rules.loginIDKeyConfigsControl,
        current.rules.loginIDKeyConfigsControl
      )
    ) {
      // Rebuilding from the allowed set would drop keys kept while login_id
      // is off.
      editLoginIDKeysInPlace(config, current.rules);
    }
    if (allowedChanged) {
      config.authentication ??= {};
      config.authentication.identities = setEnable(
        config.authentication.identities ?? [],
        "login_id",
        current.allowedLoginIDs.length > 0
      );
    }

    const before = initial.accountSettings;
    const after = current.accountSettings;
    if (!same(before, after)) {
      config.authentication ??= {};
      let identities: IdentityType[] = config.authentication.identities ?? [];
      let primary: PrimaryAuthenticatorType[] =
        config.authentication.primary_authenticators ?? [];
      if (before.password !== after.password) {
        primary = setEnable(primary, "password", after.password);
      }
      if (before.passkey !== after.passkey) {
        identities = setEnable(identities, "passkey", after.passkey);
        primary = setEnable(primary, "passkey", after.passkey);
      }
      if (before.oauth !== after.oauth) {
        identities = setEnable(identities, "oauth", after.oauth);
      }
      config.authentication.identities = identities;
      config.authentication.primary_authenticators = primary;
    }

    if (!same(initial.delivery, current.delivery)) {
      writeDelivery(config, current.delivery);
    }
    if (!same(initial.recovery, current.recovery)) {
      writeRecoveryValidity(config, current.recovery);
    }
    if (!same(rulesOf(initial.rules), rulesOf(current.rules))) {
      writeRules(config, current.rules);
    }

    clearEmptyObject(config);
  });
}

// The page's form: the settings of both modes, and a pending switch.
export interface FormState {
  standard: PageState;
  custom: CustomPageState;
  // Set by Switch back: Save writes the standard flows over the custom ones.
  switchBack: boolean;
  // Set by Use custom auth flows: Save writes the flows without the marker.
  switchToCustom: boolean;
  // Edits made in the flow list, in order. Saved in either mode.
  flowEdits: ListEdit[];
}

export function constructFormState(config: PortalAPIAppConfig): FormState {
  return {
    standard: constructPageState(config),
    custom: constructCustomPageState(config),
    switchBack: false,
    switchToCustom: false,
    flowEdits: [],
  };
}

// The custom state Use custom auth flows starts from: the saved config with
// the standard edits made before the switch, so Login IDs and codes shows
// what Save will write.
export function customStateForSwitch(
  effectiveConfig: PortalAPIAppConfig,
  initial: PageState,
  current: PageState
): CustomPageState {
  return constructCustomPageState(
    constructPageConfig(effectiveConfig, initial, current, effectiveConfig)
  );
}

// Settings of the mode Save leaves the project in; then the flow list's
// edits. Use custom auth flows saves the standard edits made before it with
// the Login IDs and codes edits on top; Switch back drops the custom edits,
// which describe the mode being left. config still holds the written flows,
// so it tells the mode.
export function constructFormConfig(
  config: PortalAPIAppConfig,
  initial: FormState,
  current: FormState,
  effectiveConfig: PortalAPIAppConfig
): PortalAPIAppConfig {
  let settings: PortalAPIAppConfig;
  if (current.switchToCustom) {
    const standard = constructPageConfig(
      config,
      initial.standard,
      current.standard,
      effectiveConfig
    );
    // New accounts edits the standard shape while the switch is pending.
    settings = constructCustomPageConfig(standard, initial.custom, {
      ...current.custom,
      newAccounts: initial.custom.newAccounts,
    });
  } else if (!isStandardMode(config) && !current.switchBack) {
    settings = constructCustomPageConfig(
      config,
      initial.custom,
      current.custom
    );
  } else {
    settings = constructPageConfig(
      config,
      initial.standard,
      current.standard,
      effectiveConfig
    );
  }
  // The list edits flows not named default, and Save's flows are the
  // defaults, so the two commute.
  return applyListEdits(settings, current.flowEdits);
}

// What Save writes for flows, on the config constructFormConfig built: the
// server build with the marker in standard mode and after Switch back,
// without it after Use custom auth flows, nothing in custom mode. Built from
// that config, so the flows ask only for login IDs it allows.
export async function writeFlowsForSave(
  config: PortalAPIAppConfig,
  state: FormState,
  build: (
    config: PortalAPIAppConfig,
    options: StandardOptions
  ) => Promise<StandardFlows>
): Promise<PortalAPIAppConfig> {
  if (state.switchToCustom) {
    return writeCustomFlows(
      config,
      await build(config, pageOptions(state.standard))
    );
  }
  if (!isStandardMode(config) && !state.switchBack) {
    return config;
  }
  return writeStandardFlows(
    config,
    await build(config, pageOptions(state.standard))
  );
}

// Flows other than default, or flow groups: what standard mode keeps a Flows
// tab for.
export function hasLegacyFlows(config: PortalAPIAppConfig): boolean {
  if ((config.ui?.authentication_flow?.groups ?? []).length > 0) {
    return true;
  }
  return flowTypes.some((type) =>
    (config.authentication_flow?.[flowListKey(type)] ?? []).some(
      (f) => f.name !== DEFAULT_FLOW_NAME
    )
  );
}

// A flow that uses a login ID, from any flow list.
export interface FlowUse {
  type: FlowType;
  name: string;
}

function identifiedLoginIDs(
  steps: AuthenticationFlowStepConfig[] | undefined,
  found: Set<LoginIDType>
): void {
  for (const step of steps ?? []) {
    for (const option of step.one_of ?? []) {
      if (step.type === "identify") {
        const id = option.identification;
        const type = loginIDKeyTypes.find((t) => t === id);
        if (type != null) {
          found.add(type);
        }
      }
      identifiedLoginIDs(option.steps, found);
    }
  }
}

// The login IDs a flow's identify steps ask for, nested ones included.
export function loginIDsUsedByFlow(
  flow: AuthenticationFlowConfig
): LoginIDType[] {
  const found = new Set<LoginIDType>();
  identifiedLoginIDs(flow.steps, found);
  return [...found];
}

export function loginIDsUsedByFlows(
  config: PortalAPIAppConfig
): Record<LoginIDType, FlowUse[]> {
  const used = { email: [], phone: [], username: [] } as Record<
    LoginIDType,
    FlowUse[]
  >;
  for (const type of flowTypes) {
    const flows = config.authentication_flow?.[flowListKey(type)] ?? [];
    for (const flow of flows) {
      for (const t of loginIDsUsedByFlow(flow)) {
        used[t].push({ type, name: flow.name });
      }
    }
  }
  return used;
}

// Removing the last login ID needs another way to sign up: social log in
// with a provider configured, or an LDAP server.
export function canRemoveLastLoginID(
  state: PageState,
  config: PortalAPIAppConfig
): boolean {
  const providers = config.identity?.oauth?.providers ?? [];
  if (state.socialLogIn && providers.length > 0) {
    return true;
  }
  return (config.identity?.ldap?.servers ?? []).length > 0;
}

// Listed login IDs with no password and no one-time code to log in with.
export function noWayToLogIn(state: PageState): LoginIDType[] {
  return state.loginIDs
    .map((l) => l.type)
    .filter((t) => {
      if (state.password) {
        return false;
      }
      if (t === "email") {
        return !state.code.email;
      }
      if (t === "phone") {
        return !state.code.phone;
      }
      return true;
    });
}
