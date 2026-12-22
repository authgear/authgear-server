import React, { useCallback, useContext, useMemo, useState } from "react";
import { produce } from "immer";
import {
  Button,
  Checkbox,
  DropdownMenu,
  IconButton,
  RadioGroup,
  Select,
  Switch,
  Text,
} from "@radix-ui/themes";
import {
  MinusCircledIcon,
  MixerHorizontalIcon,
  PlusCircledIcon,
} from "@radix-ui/react-icons";
import { Context, FormattedMessage } from "../../intl";
import Link from "../../Link";
import { useSystemConfig } from "../../context/SystemConfigContext";
import { SettingsSectionCard } from "../../components/v2/SettingsSectionCard/SettingsSectionCard";
import {
  RadioCardOption,
  RadioCards,
} from "../../components/v2/RadioCards/RadioCards";
import { Callout } from "../../components/v2/Callout/Callout";
import { TextField } from "../../components/v2/TextField/TextField";
import { Tooltip } from "../../components/v2/Tooltip/Tooltip";
import {
  AuthenticatorEmailOTPMode,
  AuthenticatorPhoneOTPMode,
  AuthenticatorPhoneOTPMode_includesSMS,
  AuthenticatorPhoneOTPMode_includesWhatsapp,
  AuthenticatorPhoneOTPMode_list,
  PortalAPIAppConfig,
  PortalAPIFeatureConfig,
  SecondaryAuthenticationMode,
  authenticatorEmailOTPModeList,
  loginIDKeyTypes,
} from "../../types";
import { ResourcesFormState } from "../../hook/useResourceForm";
import {
  ensureInteger,
  ensurePositiveNumber,
  parseNumber,
  tryProduce,
} from "../../util/input";
import { oauthProviderMessageIDs } from "../../graphql/portal/authflows/labels";
import { SignupLoginIDsMode } from "../../graphql/portal/standardFlows/standardFlows";
import {
  LoginIDType,
  NewAccounts,
  PageRules,
  PageState,
  canRemoveLastLoginID,
  fromMinutes,
  loginIDNameIDs,
  noWayToLogIn,
  toMinutes,
} from "./model";
import { RulesDrawer, RulesKind } from "./RulesDrawer";
import styles from "./MethodsTab.module.css";

export interface MethodsTabProps {
  appID: string;
  state: PageState;
  setState: (fn: (s: PageState) => PageState) => void;
  // The effective app config: providers, LDAP servers and the 2FA mode are
  // read from it, not edited here.
  config: PortalAPIAppConfig;
  // The rules drawers edit resource files (domain lists, blocked words).
  resourcesState: ResourcesFormState;
  setResourcesState: (
    fn: (state: ResourcesFormState) => ResourcesFormState
  ) => void;
  featureConfig: PortalAPIFeatureConfig | null;
  // Opens the Account recovery tab from the Password row.
  onGoToTab?: (tab: "recovery") => void;
}

type SetPageState = MethodsTabProps["setState"];

export const loginIDInlineIDs: Record<LoginIDType, string> = {
  email: "SignUpAndLogInScreen.loginID.email.inline",
  phone: "SignUpAndLogInScreen.loginID.phone.inline",
  username: "SignUpAndLogInScreen.loginID.username.inline",
};

const loginIDDescriptionIDs: Record<LoginIDType, string> = {
  email: "SignUpAndLogInScreen.loginID.email.description",
  phone: "SignUpAndLogInScreen.loginID.phone.description",
  username: "SignUpAndLogInScreen.loginID.username.description",
};

const newAccountsTitleIDs: Record<NewAccounts, string> = {
  page: "SignUpAndLogInScreen.newAccounts.page.title",
  auto: "SignUpAndLogInScreen.newAccounts.auto.title",
  admins: "SignUpAndLogInScreen.newAccounts.admins.title",
};

const newAccountsDescriptionIDs: Record<NewAccounts, string> = {
  page: "SignUpAndLogInScreen.newAccounts.page.description",
  auto: "SignUpAndLogInScreen.newAccounts.auto.description",
  admins: "SignUpAndLogInScreen.newAccounts.admins.description",
};

const newAccountsOrder: NewAccounts[] = ["page", "auto", "admins"];

const signupLoginIDsModeIDs: Record<SignupLoginIDsMode, string> = {
  one_of: "SignUpAndLogInScreen.signup.heading.one-of",
  all_of: "SignUpAndLogInScreen.signup.heading.all-of",
};

const emailOTPModeIDs: Record<AuthenticatorEmailOTPMode, string> = {
  code: "SignUpAndLogInScreen.codes.email.mode.code",
  login_link: "SignUpAndLogInScreen.codes.email.mode.login_link",
};

const phoneOTPModeIDs: Record<AuthenticatorPhoneOTPMode, string> = {
  whatsapp_sms: "SignUpAndLogInScreen.codes.phone.mode.whatsapp_sms",
  sms: "SignUpAndLogInScreen.codes.phone.mode.sms",
  whatsapp: "SignUpAndLogInScreen.codes.phone.mode.whatsapp",
};

const mfaModeIDs: Record<SecondaryAuthenticationMode, string> = {
  disabled: "SignUpAndLogInScreen.mfa.disabled",
  if_exists: "SignUpAndLogInScreen.mfa.if_exists",
  required: "SignUpAndLogInScreen.mfa.required",
};

function canReceiveCode(t: LoginIDType): t is "email" | "phone" {
  return t === "email" || t === "phone";
}

function parsePositiveInteger(
  value: string,
  fallback: number | undefined
): number | undefined {
  return tryProduce(fallback, () => {
    const num = parseNumber(value);
    return num == null ? undefined : ensureInteger(ensurePositiveNumber(num));
  });
}

function formatOptional(n: number | undefined): string {
  return n == null ? "" : String(n);
}

function renderBold(chunks: React.ReactNode): React.ReactElement {
  return <strong>{chunks}</strong>;
}

function useLoginIDList(): (
  ids: LoginIDType[],
  type: "conjunction" | "disjunction"
) => string {
  const { locale, renderToString } = useContext(Context);
  return useCallback(
    (ids: LoginIDType[], type: "conjunction" | "disjunction") =>
      new Intl.ListFormat(locale, { type }).format(
        ids.map((t) => renderToString(loginIDInlineIDs[t]))
      ),
    [locale, renderToString]
  );
}

// ---- New accounts ----

// Custom mode words each choice around the flows the log-in page runs.
const newAccountsFlowsDescriptionIDs: Record<NewAccounts, string> = {
  page: "SignUpAndLogInScreen.newAccounts.page.flows-description",
  auto: "SignUpAndLogInScreen.newAccounts.auto.flows-description",
  admins: "SignUpAndLogInScreen.newAccounts.admins.flows-description",
};

export function NewAccountsSection(props: {
  value: NewAccounts;
  onChange: (value: NewAccounts) => void;
  // Custom mode: describe each choice by the flows it starts.
  flowsWording?: boolean;
}): React.ReactElement {
  const { value, onChange, flowsWording = false } = props;
  const { renderToString } = useContext(Context);

  const options = useMemo<RadioCardOption<NewAccounts>[]>(
    () =>
      newAccountsOrder.map((v) => ({
        value: v,
        title: renderToString(newAccountsTitleIDs[v]),
        subtitle: renderToString(
          flowsWording
            ? newAccountsFlowsDescriptionIDs[v]
            : newAccountsDescriptionIDs[v]
        ),
      })),
    [renderToString, flowsWording]
  );

  return (
    <SettingsSectionCard
      layout="stacked"
      title={<FormattedMessage id="SignUpAndLogInScreen.newAccounts.title" />}
      description={
        <FormattedMessage
          id={
            flowsWording
              ? "SignUpAndLogInScreen.newAccounts.flows-description"
              : "SignUpAndLogInScreen.newAccounts.description"
          }
        />
      }
    >
      <RadioCards
        size="2"
        value={value}
        onValueChange={onChange}
        options={options}
        itemMinWidth={180}
        itemFillSpaces={true}
      />
    </SettingsSectionCard>
  );
}

// ---- Sign up ----

interface LoginIDRowProps {
  type: LoginIDType;
  verify: boolean;
  removable: boolean;
  onVerifyChange: (type: LoginIDType, verify: boolean) => void;
  onRemove: (type: LoginIDType) => void;
  onOpenRules: (kind: RulesKind) => void;
}

function LoginIDRow(props: LoginIDRowProps) {
  const { type, verify, removable, onVerifyChange, onRemove, onOpenRules } =
    props;
  const { renderToString } = useContext(Context);
  const name = renderToString(loginIDNameIDs[type]);

  const handleVerify = useCallback(
    (checked: boolean) => onVerifyChange(type, checked),
    [onVerifyChange, type]
  );
  const handleRemove = useCallback(() => onRemove(type), [onRemove, type]);
  const handleRules = useCallback(() => onOpenRules(type), [onOpenRules, type]);

  const removeLabel = renderToString("SignUpAndLogInScreen.signup.remove", {
    loginID: name,
  });

  return (
    <div className={styles.row}>
      <div className={styles.rowText}>
        <Text as="p" size="2" weight="medium">
          {name}
        </Text>
        <Text as="p" size="2" color="gray">
          <FormattedMessage id={loginIDDescriptionIDs[type]} />
        </Text>
      </div>
      {canReceiveCode(type) ? (
        <label className={styles.verify}>
          <Switch
            checked={verify}
            onCheckedChange={handleVerify}
            aria-label={renderToString(
              "SignUpAndLogInScreen.signup.verify.label",
              { loginID: renderToString(loginIDInlineIDs[type]) }
            )}
          />
          <Text size="2">
            <FormattedMessage id="SignUpAndLogInScreen.signup.verify" />
          </Text>
        </label>
      ) : (
        <Tooltip
          content={
            <FormattedMessage id="SignUpAndLogInScreen.signup.no-verification.tooltip" />
          }
        >
          <Text size="2" color="gray">
            <FormattedMessage id="SignUpAndLogInScreen.signup.no-verification" />
          </Text>
        </Tooltip>
      )}
      <Button variant="ghost" size="2" onClick={handleRules}>
        <MixerHorizontalIcon />
        <FormattedMessage id="SignUpAndLogInScreen.signup.rules" />
      </Button>
      <Tooltip
        content={
          removable ? (
            removeLabel
          ) : (
            <FormattedMessage id="SignUpAndLogInScreen.signup.remove.last-reason" />
          )
        }
      >
        {/* A disabled button gets no pointer events; the span keeps the
            tooltip that explains why. */}
        <span>
          <IconButton
            variant="ghost"
            color="gray"
            size="2"
            disabled={!removable}
            onClick={handleRemove}
            aria-label={removeLabel}
          >
            <MinusCircledIcon />
          </IconButton>
        </span>
      </Tooltip>
    </div>
  );
}

function SignUpSection(props: {
  state: PageState;
  setState: SetPageState;
  config: PortalAPIAppConfig;
  featureConfig: PortalAPIFeatureConfig | null;
  onOpenRules: (kind: RulesKind) => void;
}) {
  const { state, setState, config, featureConfig, onOpenRules } = props;
  const { renderToString } = useContext(Context);
  const formatLoginIDs = useLoginIDList();

  const listed = state.loginIDs.map((l) => l.type);
  const addable = loginIDKeyTypes.filter((t) => !listed.includes(t));
  const phoneUnavailable =
    featureConfig?.identity?.login_id?.types?.phone?.disabled ?? false;
  const removable = listed.length > 1 || canRemoveLastLoginID(state, config);

  const onModeChange = useCallback(
    (value: string) => {
      setState((s) => ({
        ...s,
        signupLoginIDs: value as SignupLoginIDsMode,
      }));
    },
    [setState]
  );

  const onVerifyChange = useCallback(
    (type: LoginIDType, verify: boolean) => {
      setState((s) =>
        produce(s, (s) => {
          const l = s.loginIDs.find((l) => l.type === type);
          if (l != null) {
            l.verify = verify;
          }
        })
      );
    },
    [setState]
  );

  const onRemove = useCallback(
    (type: LoginIDType) => {
      setState((s) =>
        produce(s, (s) => {
          s.loginIDs = s.loginIDs.filter((l) => l.type !== type);
          const c = s.rules.loginIDKeyConfigsControl.find(
            (c) => c.value.type === type
          );
          if (c != null) {
            c.isChecked = false;
          }
        })
      );
    },
    [setState]
  );

  const onAdd = useCallback(
    (type: LoginIDType) => {
      const claims = config.verification?.claims;
      setState((s) =>
        produce(s, (s) => {
          if (s.loginIDs.some((l) => l.type === type)) {
            return;
          }
          s.loginIDs.push({
            type,
            verify:
              type === "email"
                ? claims?.email?.required ?? true
                : type === "phone"
                ? claims?.phone_number?.required ?? true
                : false,
          });
          const c = s.rules.loginIDKeyConfigsControl.find(
            (c) => c.value.type === type
          );
          if (c != null) {
            c.isChecked = true;
          }
          // The model reads a recovery row as off while its login ID is not
          // listed, so switch on the default one again.
          if (type === "email") {
            s.recovery.emailLink = true;
          } else if (type === "phone") {
            s.recovery.smsCode = true;
          }
        })
      );
    },
    [config.verification?.claims, setState]
  );

  let heading: React.ReactNode;
  let hint: React.ReactNode = null;
  if (listed.length === 0) {
    // With no login ID and social log in off, only LDAP is left.
    heading = state.socialLogIn ? (
      <FormattedMessage id="SignUpAndLogInScreen.signup.heading.none" />
    ) : (
      <FormattedMessage id="SignUpAndLogInScreen.signup.heading.ldap" />
    );
  } else if (listed.length === 1) {
    heading = (
      <FormattedMessage id="SignUpAndLogInScreen.signup.heading.single" />
    );
    hint = (
      <FormattedMessage
        id="SignUpAndLogInScreen.signup.hint.single"
        values={{ loginID: renderToString(loginIDInlineIDs[listed[0]]) }}
      />
    );
  } else {
    heading = (
      <FormattedMessage
        id="SignUpAndLogInScreen.signup.heading.choice"
        values={{
          choice: (
            <Select.Root
              size="2"
              value={state.signupLoginIDs}
              onValueChange={onModeChange}
            >
              <Select.Trigger
                variant="soft"
                aria-label={renderToString(
                  "SignUpAndLogInScreen.signup.heading.choice.label"
                )}
              />
              <Select.Content>
                {(["one_of", "all_of"] as const).map((mode) => (
                  <Select.Item key={mode} value={mode}>
                    {renderToString(signupLoginIDsModeIDs[mode])}
                  </Select.Item>
                ))}
              </Select.Content>
            </Select.Root>
          ),
        }}
      />
    );
    hint =
      state.signupLoginIDs === "all_of" ? (
        <FormattedMessage
          id="SignUpAndLogInScreen.signup.hint.all-of"
          values={{
            loginIDs: listed
              .map((t) => renderToString(loginIDInlineIDs[t]))
              .join(
                renderToString(
                  "SignUpAndLogInScreen.signup.hint.all-of.separator"
                )
              ),
          }}
        />
      ) : (
        <FormattedMessage
          id="SignUpAndLogInScreen.signup.hint.one-of"
          values={{ loginIDs: formatLoginIDs(listed, "disjunction") }}
        />
      );
  }

  return (
    <SettingsSectionCard
      layout="stacked"
      contentClassName={styles.sectionContent}
      title={<FormattedMessage id="SignUpAndLogInScreen.signup.title" />}
    >
      <div className={styles.heading}>
        <Text as="div" size="2" weight="medium" className={styles.headingText}>
          {heading}
        </Text>
        {hint != null ? (
          <Text as="p" size="2" color="gray" className={styles.headingText}>
            {hint}
            {state.password ? (
              <>
                {" "}
                <FormattedMessage id="SignUpAndLogInScreen.signup.hint.password" />
              </>
            ) : null}
          </Text>
        ) : null}
      </div>
      {state.loginIDs.map((l) => (
        <LoginIDRow
          key={l.type}
          type={l.type}
          verify={l.verify}
          removable={removable}
          onVerifyChange={onVerifyChange}
          onRemove={onRemove}
          onOpenRules={onOpenRules}
        />
      ))}
      {addable.length > 0 ? (
        <div className={styles.addRow}>
          <DropdownMenu.Root>
            <DropdownMenu.Trigger>
              <Button variant="ghost" size="2">
                <PlusCircledIcon />
                <FormattedMessage id="SignUpAndLogInScreen.signup.add" />
              </Button>
            </DropdownMenu.Trigger>
            <DropdownMenu.Content>
              {addable.map((t) => {
                const unavailable = t === "phone" && phoneUnavailable;
                return (
                  <DropdownMenu.Item
                    key={t}
                    disabled={unavailable}
                    onSelect={() => onAdd(t)}
                  >
                    <FormattedMessage id={loginIDNameIDs[t]} />
                    {unavailable ? (
                      <Text size="1" color="gray">
                        <FormattedMessage id="SignUpAndLogInScreen.signup.add.unavailable" />
                      </Text>
                    ) : null}
                  </DropdownMenu.Item>
                );
              })}
            </DropdownMenu.Content>
          </DropdownMenu.Root>
        </div>
      ) : null}
    </SettingsSectionCard>
  );
}

// ---- Log in ----

export function MethodRow(props: {
  label: React.ReactNode;
  ariaLabel: string;
  description: React.ReactNode;
  checked: boolean;
  disabled?: boolean;
  onCheckedChange: (checked: boolean) => void;
  children?: React.ReactNode;
}): React.ReactElement {
  const {
    label,
    ariaLabel,
    description,
    checked,
    disabled,
    onCheckedChange,
    children,
  } = props;
  return (
    <div className={styles.methodRow}>
      <Switch
        checked={checked}
        disabled={disabled}
        onCheckedChange={onCheckedChange}
        aria-label={ariaLabel}
      />
      <div className={styles.methodText}>
        <Text as="p" size="2" weight="medium">
          {label}
        </Text>
        <Text as="p" size="2" color="gray">
          {description}
        </Text>
        {children}
      </div>
    </div>
  );
}

function LogInSection(props: {
  state: PageState;
  setState: SetPageState;
  onOpenRules: (kind: RulesKind) => void;
  onGoToTab?: (tab: "recovery") => void;
}) {
  const { state, setState, onOpenRules, onGoToTab } = props;
  const { renderToString } = useContext(Context);
  const formatLoginIDs = useLoginIDList();

  const listed = state.loginIDs.map((l) => l.type);
  const codeTargets = listed.filter(canReceiveCode);
  const codeOn = codeTargets.some((t) => state.code[t]);
  const stuck = noWayToLogIn(state);

  const onPasskey = useCallback(
    (checked: boolean) => setState((s) => ({ ...s, passkey: checked })),
    [setState]
  );
  const onPassword = useCallback(
    (checked: boolean) => setState((s) => ({ ...s, password: checked })),
    [setState]
  );
  const onCode = useCallback(
    (checked: boolean) => {
      setState((s) =>
        produce(s, (s) => {
          for (const l of s.loginIDs) {
            if (canReceiveCode(l.type)) {
              s.code[l.type] = checked;
            }
          }
        })
      );
    },
    [setState]
  );
  const onCodeEmail = useCallback(
    (checked: boolean | "indeterminate") => {
      setState((s) =>
        produce(s, (s) => {
          s.code.email = checked === true;
        })
      );
    },
    [setState]
  );
  const onCodePhone = useCallback(
    (checked: boolean | "indeterminate") => {
      setState((s) =>
        produce(s, (s) => {
          s.code.phone = checked === true;
        })
      );
    },
    [setState]
  );
  const onPasswordRules = useCallback(
    () => onOpenRules("password"),
    [onOpenRules]
  );
  const onRecovery = useCallback(() => onGoToTab?.("recovery"), [onGoToTab]);

  return (
    <SettingsSectionCard
      layout="stacked"
      contentClassName={styles.sectionContent}
      title={<FormattedMessage id="SignUpAndLogInScreen.login.title" />}
    >
      <MethodRow
        label={<FormattedMessage id="SignUpAndLogInScreen.login.passkey" />}
        ariaLabel={renderToString("SignUpAndLogInScreen.login.passkey")}
        description={
          <FormattedMessage id="SignUpAndLogInScreen.login.passkey.description" />
        }
        checked={state.passkey}
        onCheckedChange={onPasskey}
      />
      {listed.length > 0 ? (
        <MethodRow
          label={<FormattedMessage id="SignUpAndLogInScreen.login.password" />}
          ariaLabel={renderToString("SignUpAndLogInScreen.login.password")}
          description={
            <FormattedMessage id="SignUpAndLogInScreen.login.password.description" />
          }
          checked={state.password}
          onCheckedChange={onPassword}
        >
          {state.password ? (
            <div className={styles.methodInner}>
              <Button variant="ghost" size="2" onClick={onPasswordRules}>
                <MixerHorizontalIcon />
                <FormattedMessage id="SignUpAndLogInScreen.login.password.rules" />
              </Button>
              {onGoToTab != null ? (
                <Button
                  type="button"
                  variant="ghost"
                  size="2"
                  onClick={onRecovery}
                >
                  <FormattedMessage id="SignUpAndLogInScreen.login.password.recovery" />
                </Button>
              ) : null}
            </div>
          ) : null}
        </MethodRow>
      ) : null}
      {codeTargets.length > 0 ? (
        <MethodRow
          label={<FormattedMessage id="SignUpAndLogInScreen.login.code" />}
          ariaLabel={renderToString("SignUpAndLogInScreen.login.code")}
          description={
            <FormattedMessage
              id="SignUpAndLogInScreen.login.code.description"
              values={{
                targets: formatLoginIDs(codeTargets, "disjunction"),
              }}
            />
          }
          checked={codeOn}
          onCheckedChange={onCode}
        >
          {codeOn && codeTargets.length > 1 ? (
            <div className={styles.methodInner}>
              <Text size="2" weight="medium">
                <FormattedMessage id="SignUpAndLogInScreen.login.code.send-to" />
              </Text>
              <label className={styles.checkboxRow}>
                <Checkbox
                  checked={state.code.email}
                  onCheckedChange={onCodeEmail}
                />
                <Text size="2">
                  <FormattedMessage id="login-id-key.email" />
                </Text>
              </label>
              <label className={styles.checkboxRow}>
                <Checkbox
                  checked={state.code.phone}
                  onCheckedChange={onCodePhone}
                />
                <Text size="2">
                  <FormattedMessage id="login-id-key.phone" />
                </Text>
              </label>
            </div>
          ) : null}
        </MethodRow>
      ) : null}
      {stuck.length > 0 ? (
        <Callout
          type="warning"
          showCloseButton={false}
          text={
            <FormattedMessage
              id="SignUpAndLogInScreen.login.no-way"
              values={{ loginIDs: formatLoginIDs(stuck, "disjunction") }}
            />
          }
        />
      ) : null}
    </SettingsSectionCard>
  );
}

// ---- Verification codes ----

type Delivery = PageState["delivery"];
type SetDelivery = (fn: (d: Delivery) => Delivery) => void;

function useDeliveryNumber(
  setDelivery: SetDelivery,
  key: keyof Pick<
    Delivery,
    | "emailResendSeconds"
    | "phoneResendSeconds"
    | "emailDailyLimit"
    | "phoneDailyLimit"
    | "revokeAfterFailedAttempts"
  >
): React.ChangeEventHandler<HTMLInputElement> {
  return useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      const value = e.currentTarget.value;
      setDelivery((d) =>
        produce(d, (d) => {
          d[key] = parsePositiveInteger(value, d[key]);
        })
      );
    },
    [setDelivery, key]
  );
}

// Delivery settings apply in every flow; custom mode shows them on Login IDs
// and codes.
export function VerificationCodesSection(props: {
  delivery: Delivery;
  setDelivery: SetDelivery;
  // Which channels to show.
  hasEmail: boolean;
  hasPhone: boolean;
  // Replaces the standard description of where codes are used.
  descriptionID?: string;
  // Extra settings at the end of the card.
  children?: React.ReactNode;
}): React.ReactElement | null {
  const {
    delivery,
    setDelivery,
    hasEmail,
    hasPhone,
    descriptionID = "SignUpAndLogInScreen.codes.description",
    children,
  } = props;
  const { renderToString } = useContext(Context);
  const { isAuthgearOnce } = useSystemConfig();

  const onEmailMode = useCallback(
    (value: string) => {
      setDelivery((d) => ({
        ...d,
        emailMode: value as AuthenticatorEmailOTPMode,
      }));
    },
    [setDelivery]
  );
  const onPhoneMode = useCallback(
    (value: string) => {
      setDelivery((d) => ({
        ...d,
        phoneMode: value as AuthenticatorPhoneOTPMode,
      }));
    },
    [setDelivery]
  );
  const onEmailResend = useDeliveryNumber(setDelivery, "emailResendSeconds");
  const onPhoneResend = useDeliveryNumber(setDelivery, "phoneResendSeconds");
  const onEmailDaily = useDeliveryNumber(setDelivery, "emailDailyLimit");
  const onPhoneDaily = useDeliveryNumber(setDelivery, "phoneDailyLimit");
  const onRevoke = useDeliveryNumber(setDelivery, "revokeAfterFailedAttempts");
  // Shown in minutes, kept in seconds.
  const onExpiry = useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      const value = e.currentTarget.value;
      setDelivery((d) =>
        produce(d, (d) => {
          d.codeExpirySeconds = fromMinutes(value, d.codeExpirySeconds);
        })
      );
    },
    [setDelivery]
  );

  if (!hasEmail && !hasPhone) {
    return null;
  }

  const secondsSuffix = renderToString("SignUpAndLogInScreen.codes.seconds");

  return (
    <SettingsSectionCard
      layout="stacked"
      contentClassName={styles.sectionContent}
      title={<FormattedMessage id="SignUpAndLogInScreen.codes.title" />}
    >
      <div className={styles.heading}>
        <Text as="p" size="2" weight="medium" className={styles.headingText}>
          <FormattedMessage id="SignUpAndLogInScreen.codes.heading" />
        </Text>
        <Text as="p" size="2" color="gray" className={styles.headingText}>
          <FormattedMessage id={descriptionID} />
        </Text>
      </div>
      {hasEmail ? (
        <div className={styles.channel}>
          <div className={styles.channelHead}>
            <Text as="p" size="2" weight="medium">
              <FormattedMessage id="login-id-key.email" />
            </Text>
            <RadioGroup.Root
              value={delivery.emailMode}
              onValueChange={onEmailMode}
              orientation="horizontal"
              aria-label={renderToString(
                "SignUpAndLogInScreen.codes.email.mode.label"
              )}
            >
              <div className={styles.channelHead}>
                {authenticatorEmailOTPModeList.map((mode) => (
                  <RadioGroup.Item key={mode} value={mode}>
                    {renderToString(emailOTPModeIDs[mode])}
                  </RadioGroup.Item>
                ))}
              </div>
            </RadioGroup.Root>
          </div>
          <div className={styles.numbers}>
            <TextField
              size="2"
              type="text"
              label={
                <FormattedMessage id="SignUpAndLogInScreen.codes.resend" />
              }
              suffix={secondsSuffix}
              value={formatOptional(delivery.emailResendSeconds)}
              onChange={onEmailResend}
              parentJSONPointer="/authentication/rate_limits/oob_otp/email"
              fieldName="trigger_cooldown"
            />
            <TextField
              size="2"
              type="text"
              label={
                <FormattedMessage id="SignUpAndLogInScreen.codes.email.daily" />
              }
              value={delivery.emailDailyLimit?.toFixed(0) ?? ""}
              onChange={onEmailDaily}
              parentJSONPointer="/verification/rate_limits/email/trigger_per_user"
              fieldName="burst"
            />
          </div>
        </div>
      ) : null}
      {hasPhone ? (
        <div className={styles.channel}>
          <div className={styles.channelHead}>
            <Text as="p" size="2" weight="medium">
              <FormattedMessage id="login-id-key.phone" />
            </Text>
            <Select.Root
              size="2"
              value={delivery.phoneMode}
              onValueChange={onPhoneMode}
            >
              <Select.Trigger
                variant="surface"
                aria-label={renderToString(
                  "SignUpAndLogInScreen.codes.phone.mode.label"
                )}
              />
              <Select.Content>
                {AuthenticatorPhoneOTPMode_list.map((mode) => {
                  const unavailable =
                    isAuthgearOnce &&
                    AuthenticatorPhoneOTPMode_includesWhatsapp(mode);
                  return (
                    <Select.Item key={mode} value={mode} disabled={unavailable}>
                      {renderToString(phoneOTPModeIDs[mode])}
                    </Select.Item>
                  );
                })}
              </Select.Content>
            </Select.Root>
            {isAuthgearOnce ? (
              <Text size="1" color="gray">
                <FormattedMessage id="AuthenticatorPhoneOTPMode.whatsapp.unavailable--authgearonce" />
              </Text>
            ) : null}
          </div>
          <div className={styles.numbers}>
            <TextField
              size="2"
              type="text"
              label={
                <FormattedMessage id="SignUpAndLogInScreen.codes.resend" />
              }
              suffix={secondsSuffix}
              value={formatOptional(delivery.phoneResendSeconds)}
              onChange={onPhoneResend}
              parentJSONPointer="/authentication/rate_limits/oob_otp/sms"
              fieldName="trigger_cooldown"
            />
            {/* The limit counts SMS only, so it is hidden for WhatsApp alone. */}
            {AuthenticatorPhoneOTPMode_includesSMS(delivery.phoneMode) ? (
              <TextField
                size="2"
                type="text"
                label={
                  <FormattedMessage id="SignUpAndLogInScreen.codes.phone.daily" />
                }
                value={delivery.phoneDailyLimit?.toFixed(0) ?? ""}
                onChange={onPhoneDaily}
                parentJSONPointer="/messaging/rate_limits/sms_per_target"
                fieldName="burst"
              />
            ) : null}
          </div>
        </div>
      ) : null}
      <div className={styles.channel}>
        <div className={styles.numbers}>
          <TextField
            size="2"
            type="text"
            label={<FormattedMessage id="SignUpAndLogInScreen.codes.expiry" />}
            suffix={renderToString("SignUpAndLogInScreen.codes.minutes")}
            value={toMinutes(delivery.codeExpirySeconds)}
            onChange={onExpiry}
            parentJSONPointer="/verification"
            fieldName="code_valid_period"
          />
          <TextField
            size="2"
            type="text"
            label={<FormattedMessage id="SignUpAndLogInScreen.codes.lock" />}
            suffix={renderToString("SignUpAndLogInScreen.codes.wrong-tries")}
            value={formatOptional(delivery.revokeAfterFailedAttempts)}
            onChange={onRevoke}
            parentJSONPointer="/authentication/rate_limits/oob_otp/email"
            fieldName="max_failed_attempts_revoke_otp"
          />
        </div>
        <Text as="p" size="2" color="gray" className={styles.headingText}>
          <FormattedMessage id="SignUpAndLogInScreen.codes.hint" />
          {hasEmail && delivery.emailMode === "login_link" ? (
            <>
              {" "}
              <FormattedMessage id="SignUpAndLogInScreen.codes.hint.login-link" />
            </>
          ) : null}
        </Text>
      </div>
      {children}
    </SettingsSectionCard>
  );
}

// ---- Social log in ----

function SocialSection(props: {
  appID: string;
  state: PageState;
  setState: SetPageState;
  config: PortalAPIAppConfig;
}) {
  const { appID, state, setState, config } = props;
  const { renderToString } = useContext(Context);
  const providers = config.identity?.oauth?.providers ?? [];

  // With no login ID, social log in is how people sign up; keep it on unless
  // something else (LDAP) still lets them.
  const mustStayOn =
    state.socialLogIn &&
    state.loginIDs.length === 0 &&
    !canRemoveLastLoginID({ ...state, socialLogIn: false }, config);
  const cannotTurnOn = !state.socialLogIn && providers.length === 0;

  const onChange = useCallback(
    (checked: boolean) => setState((s) => ({ ...s, socialLogIn: checked })),
    [setState]
  );

  return (
    <SettingsSectionCard
      layout="stacked"
      contentClassName={styles.sectionContent}
      title={<FormattedMessage id="SignUpAndLogInScreen.social.title" />}
      description={
        <FormattedMessage id="SignUpAndLogInScreen.social.description" />
      }
    >
      {providers.length > 0 ? (
        <div className={styles.providers}>
          {providers.map((p) => (
            <div
              key={`${p.type}/${p.alias}/${p.app_type ?? ""}`}
              className={styles.provider}
            >
              <Text as="p" size="2" weight="medium">
                {renderToString(oauthProviderMessageIDs[p.type])}
              </Text>
              {p.alias !== p.type ? (
                <Text as="p" size="1" color="gray">
                  {p.alias}
                </Text>
              ) : null}
            </div>
          ))}
        </div>
      ) : (
        <Text as="p" size="2" color="gray">
          <FormattedMessage id="SignUpAndLogInScreen.social.none" />
        </Text>
      )}
      <MethodRow
        label={<FormattedMessage id="SignUpAndLogInScreen.social.offer" />}
        ariaLabel={renderToString("SignUpAndLogInScreen.social.offer")}
        description={
          mustStayOn ? (
            <FormattedMessage id="SignUpAndLogInScreen.social.offer.keep-on" />
          ) : (
            <FormattedMessage id="SignUpAndLogInScreen.social.offer.description" />
          )
        }
        checked={state.socialLogIn}
        disabled={mustStayOn || cannotTurnOn}
        onCheckedChange={onChange}
      />
      <Text as="p" size="2">
        <FormattedMessage
          id="SignUpAndLogInScreen.social.link"
          values={{
            // eslint-disable-next-line react/no-unstable-nested-components
            link: (chunks: React.ReactNode) => (
              <Link
                to={`/project/${appID}/configuration/authentication/external-oauth`}
              >
                {chunks}
              </Link>
            ),
          }}
        />
      </Text>
    </SettingsSectionCard>
  );
}

// ---- 2-step verification ----

function MFASection(props: { appID: string; config: PortalAPIAppConfig }) {
  const { appID, config } = props;
  const mode = config.authentication?.secondary_authentication_mode;

  return (
    <SettingsSectionCard
      layout="stacked"
      title={<FormattedMessage id="SignUpAndLogInScreen.mfa.title" />}
    >
      <div className={styles.note}>
        <Text as="p" size="2" className={styles.noteText}>
          {mode != null ? (
            <>
              <FormattedMessage
                id={mfaModeIDs[mode]}
                values={{ b: renderBold }}
              />{" "}
            </>
          ) : null}
          <FormattedMessage id="SignUpAndLogInScreen.mfa.set-on" />{" "}
          <FormattedMessage id="SignUpAndLogInScreen.mfa.synced" />
        </Text>
        <Link to={`/project/${appID}/configuration/authentication/2fa`}>
          <FormattedMessage id="SignUpAndLogInScreen.mfa.open" />
        </Link>
      </div>
    </SettingsSectionCard>
  );
}

// ---- The tab ----

export function MethodsTab(props: MethodsTabProps): React.ReactElement {
  const {
    appID,
    state,
    setState,
    config,
    resourcesState,
    setResourcesState,
    featureConfig,
    onGoToTab,
  } = props;

  const [rulesKind, setRulesKind] = useState<RulesKind | null>(null);
  const onDismissRules = useCallback(() => setRulesKind(null), []);

  const onNewAccountsChange = useCallback(
    (newAccounts: NewAccounts) => setState((s) => ({ ...s, newAccounts })),
    [setState]
  );

  const setRules = useCallback(
    (fn: (rules: PageRules) => PageRules) => {
      setState((s) => {
        const rules = fn(s.rules);
        return rules === s.rules ? s : { ...s, rules };
      });
    },
    [setState]
  );
  const setDelivery = useCallback(
    (fn: (d: Delivery) => Delivery) => {
      setState((s) => {
        const delivery = fn(s.delivery);
        return delivery === s.delivery ? s : { ...s, delivery };
      });
    },
    [setState]
  );
  const listed = state.loginIDs.map((l) => l.type);

  return (
    <div className={styles.tab}>
      <NewAccountsSection
        value={state.newAccounts}
        onChange={onNewAccountsChange}
      />
      <SignUpSection
        state={state}
        setState={setState}
        config={config}
        featureConfig={featureConfig}
        onOpenRules={setRulesKind}
      />
      <LogInSection
        state={state}
        setState={setState}
        onOpenRules={setRulesKind}
        onGoToTab={onGoToTab}
      />
      <VerificationCodesSection
        delivery={state.delivery}
        setDelivery={setDelivery}
        hasEmail={listed.includes("email")}
        hasPhone={listed.includes("phone")}
      />
      <SocialSection
        appID={appID}
        state={state}
        setState={setState}
        config={config}
      />
      <MFASection appID={appID} config={config} />
      <RulesDrawer
        appID={appID}
        kind={rulesKind}
        onDismiss={onDismissRules}
        rules={state.rules}
        setRules={setRules}
        resourcesState={resourcesState}
        setResourcesState={setResourcesState}
        featureConfig={featureConfig}
      />
    </div>
  );
}
