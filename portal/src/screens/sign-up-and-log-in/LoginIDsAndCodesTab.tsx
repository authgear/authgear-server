import React, { useCallback, useContext, useMemo, useState } from "react";
import { produce } from "immer";
import { Button, Switch, Text } from "@radix-ui/themes";
import { MixerHorizontalIcon } from "@radix-ui/react-icons";
import { Context, FormattedMessage } from "../../intl";
import { SettingsSectionCard } from "../../components/v2/SettingsSectionCard/SettingsSectionCard";
import { Callout } from "../../components/v2/Callout/Callout";
import { TextField } from "../../components/v2/TextField/TextField";
import {
  PortalAPIAppConfig,
  PortalAPIFeatureConfig,
  loginIDKeyTypes,
} from "../../types";
import { ResourcesFormState } from "../../hook/useResourceForm";
import {
  DEFAULT_FLOW_NAME,
  flowListKey,
} from "../../graphql/portal/authflows/model";
import { flowDisplayName } from "../../graphql/portal/authflows/labels";
import {
  CustomPageState,
  FlowUse,
  LoginIDType,
  PageRules,
  fromMinutes,
  loginIDNameIDs,
  loginIDsUsedByFlows,
  toMinutes,
} from "./model";
import {
  MethodRow,
  VerificationCodesSection,
  loginIDInlineIDs,
} from "./MethodsTab";
import { typeTitleIDs } from "./FlowsTab";
import { RulesDrawer, RulesKind } from "./RulesDrawer";
import methodsStyles from "./MethodsTab.module.css";
import styles from "./LoginIDsAndCodesTab.module.css";

type SetCustomState = (fn: (s: CustomPageState) => CustomPageState) => void;
type Delivery = CustomPageState["delivery"];
type Recovery = CustomPageState["recovery"];

export interface LoginIDsAndCodesTabProps {
  appID: string;
  state: CustomPageState;
  setState: SetCustomState;
  // authgear.yaml as written, with the flow list's pending edits: the flows
  // whose login IDs are listed.
  flowsConfig: PortalAPIAppConfig;
  // Use custom auth flows is pending: Save rebuilds every default flow from
  // the allowed login IDs.
  allStandard: boolean;
  // The rules drawers edit resource files (domain lists, blocked words).
  resourcesState: ResourcesFormState;
  setResourcesState: (
    fn: (state: ResourcesFormState) => ResourcesFormState
  ) => void;
  featureConfig: PortalAPIFeatureConfig | null;
}

// A section card's eyebrow above its title.
function SectionTitle(props: {
  eyebrowID: string;
  titleID: string;
}): React.ReactElement {
  const { eyebrowID, titleID } = props;
  return (
    <>
      <span className={styles.eyebrow}>
        <FormattedMessage id={eyebrowID} />
      </span>
      <span className={styles.titleText}>
        <FormattedMessage id={titleID} />
      </span>
    </>
  );
}

// ---- Login IDs ----

function LoginIDRow(props: {
  type: LoginIDType;
  allowed: boolean;
  usedIn: string[];
  // The flows in usedIn that a disallowed login ID breaks.
  brokenIn: string[];
  onAllowedChange: (type: LoginIDType, allowed: boolean) => void;
  onOpenRules: (kind: RulesKind) => void;
}): React.ReactElement {
  const { type, allowed, usedIn, brokenIn, onAllowedChange, onOpenRules } =
    props;
  const { renderToString, locale } = useContext(Context);
  const listFormat = new Intl.ListFormat(locale, { type: "conjunction" });
  const flows = listFormat.format(usedIn);

  const handleAllowed = useCallback(
    (checked: boolean) => onAllowedChange(type, checked),
    [onAllowedChange, type]
  );
  const handleRules = useCallback(() => onOpenRules(type), [onOpenRules, type]);

  return (
    <div className={styles.loginID}>
      <div className={methodsStyles.row}>
        <div className={methodsStyles.rowText}>
          <Text as="p" size="2" weight="medium">
            <FormattedMessage id={loginIDNameIDs[type]} />
          </Text>
          <Text as="p" size="2" color="gray">
            {usedIn.length > 0 ? (
              <FormattedMessage
                id="SignUpAndLogInScreen.loginIDs.used-in"
                values={{ flows }}
              />
            ) : (
              <FormattedMessage id="SignUpAndLogInScreen.loginIDs.not-used" />
            )}
          </Text>
        </div>
        <label className={methodsStyles.verify}>
          <Switch
            checked={allowed}
            onCheckedChange={handleAllowed}
            aria-label={renderToString(
              "SignUpAndLogInScreen.loginIDs.allowed.label",
              { loginID: renderToString(loginIDInlineIDs[type]) }
            )}
          />
          <Text size="2">
            <FormattedMessage
              id={
                allowed
                  ? "SignUpAndLogInScreen.loginIDs.allowed"
                  : "SignUpAndLogInScreen.loginIDs.not-allowed"
              }
            />
          </Text>
        </label>
        <Button variant="ghost" size="2" onClick={handleRules}>
          <MixerHorizontalIcon />
          <FormattedMessage id="SignUpAndLogInScreen.signup.rules" />
        </Button>
      </div>
      {!allowed && brokenIn.length > 0 ? (
        <Callout
          type="warning"
          size="1"
          showCloseButton={false}
          text={
            <FormattedMessage
              id="SignUpAndLogInScreen.loginIDs.warning"
              values={{
                flows: listFormat.format(brokenIn),
                count: brokenIn.length,
                loginID: renderToString(loginIDInlineIDs[type]),
              }}
            />
          }
        />
      ) : null}
    </div>
  );
}

function LoginIDsSection(props: {
  state: CustomPageState;
  setState: SetCustomState;
  flowsConfig: PortalAPIAppConfig;
  allStandard: boolean;
  onOpenRules: (kind: RulesKind) => void;
}): React.ReactElement {
  const { state, setState, flowsConfig, allStandard, onOpenRules } = props;
  const { renderToString } = useContext(Context);

  // Each login ID's flows, by the name the Flows tab shows.
  const usedIn = useMemo(() => {
    const label = (use: FlowUse) => {
      if (use.name === DEFAULT_FLOW_NAME) {
        return renderToString(typeTitleIDs[use.type]);
      }
      const flow = flowsConfig.authentication_flow?.[
        flowListKey(use.type)
      ]?.find((f) => f.name === use.name);
      return flowDisplayName(use.name, renderToString, flow?.display_name);
    };
    const used = loginIDsUsedByFlows(flowsConfig);
    const of = (keep: (use: FlowUse) => boolean) =>
      Object.fromEntries(
        loginIDKeyTypes.map((t) => [t, used[t].filter(keep).map(label)])
      ) as Record<LoginIDType, string[]>;
    return {
      all: of(() => true),
      // A pending switch rebuilds the defaults, so only other flows break.
      broken: of((use) => !allStandard || use.name !== DEFAULT_FLOW_NAME),
    };
  }, [flowsConfig, allStandard, renderToString]);

  const onAllowedChange = useCallback(
    (type: LoginIDType, allowed: boolean) => {
      setState((s) => ({
        ...s,
        allowedLoginIDs: allowed
          ? [...s.allowedLoginIDs.filter((t) => t !== type), type]
          : s.allowedLoginIDs.filter((t) => t !== type),
      }));
    },
    [setState]
  );

  return (
    <SettingsSectionCard
      layout="stacked"
      contentClassName={methodsStyles.sectionContent}
      title={
        <SectionTitle
          eyebrowID="SignUpAndLogInScreen.loginIDs.eyebrow"
          titleID="SignUpAndLogInScreen.loginIDs.title"
        />
      }
      description={<FormattedMessage id="SignUpAndLogInScreen.loginIDs.hint" />}
    >
      {loginIDKeyTypes.map((type) => (
        <LoginIDRow
          key={type}
          type={type}
          allowed={state.allowedLoginIDs.includes(type)}
          usedIn={usedIn.all[type]}
          brokenIn={usedIn.broken[type]}
          onAllowedChange={onAllowedChange}
          onOpenRules={onOpenRules}
        />
      ))}
    </SettingsSectionCard>
  );
}

// ---- Verification codes ----

function useRecoveryMinutes(
  setState: SetCustomState,
  key: keyof Recovery
): React.ChangeEventHandler<HTMLInputElement> {
  return useCallback(
    (e: React.ChangeEvent<HTMLInputElement>) => {
      const value = e.currentTarget.value;
      setState((s) =>
        produce(s, (s) => {
          s.recovery[key] = fromMinutes(value, s.recovery[key]);
        })
      );
    },
    [setState, key]
  );
}

function CodesSection(props: {
  state: CustomPageState;
  setState: SetCustomState;
}): React.ReactElement {
  const { state, setState } = props;
  const { renderToString } = useContext(Context);
  const setDelivery = useCallback(
    (fn: (d: Delivery) => Delivery) => {
      setState((s) => {
        const delivery = fn(s.delivery);
        return delivery === s.delivery ? s : { ...s, delivery };
      });
    },
    [setState]
  );
  const onLinkValid = useRecoveryMinutes(setState, "linkValidSeconds");
  const onCodeValid = useRecoveryMinutes(setState, "codeValidSeconds");
  const hasEmail = state.allowedLoginIDs.includes("email");
  const hasPhone = state.allowedLoginIDs.includes("phone");
  const minutes = renderToString("SignUpAndLogInScreen.codes.minutes");

  return (
    <VerificationCodesSection
      delivery={state.delivery}
      setDelivery={setDelivery}
      hasEmail={hasEmail}
      hasPhone={hasPhone}
      descriptionID="SignUpAndLogInScreen.codes.custom-description"
    >
      <div className={methodsStyles.channel}>
        <div className={methodsStyles.numbers}>
          {/* Recovery links go by email only. */}
          {hasEmail ? (
            <TextField
              size="2"
              type="text"
              label={
                <FormattedMessage id="SignUpAndLogInScreen.codes.recovery.link-valid" />
              }
              suffix={minutes}
              value={toMinutes(state.recovery.linkValidSeconds)}
              onChange={onLinkValid}
              parentJSONPointer="/forgot_password/valid_periods"
              fieldName="link"
            />
          ) : null}
          <TextField
            size="2"
            type="text"
            label={
              <FormattedMessage id="SignUpAndLogInScreen.codes.recovery.code-valid" />
            }
            suffix={minutes}
            value={toMinutes(state.recovery.codeValidSeconds)}
            onChange={onCodeValid}
            parentJSONPointer="/forgot_password/valid_periods"
            fieldName="code"
          />
        </div>
      </div>
    </VerificationCodesSection>
  );
}

// ---- Account settings ----

function AccountSettingsSection(props: {
  state: CustomPageState;
  setState: SetCustomState;
  onOpenRules: (kind: RulesKind) => void;
}): React.ReactElement {
  const { state, setState, onOpenRules } = props;
  const { renderToString } = useContext(Context);
  const { accountSettings } = state;

  const set = useCallback(
    (key: keyof CustomPageState["accountSettings"], checked: boolean) =>
      setState((s) => ({
        ...s,
        accountSettings: { ...s.accountSettings, [key]: checked },
      })),
    [setState]
  );
  const onPassword = useCallback(
    (checked: boolean) => set("password", checked),
    [set]
  );
  const onPasskey = useCallback(
    (checked: boolean) => set("passkey", checked),
    [set]
  );
  const onOAuth = useCallback(
    (checked: boolean) => set("oauth", checked),
    [set]
  );
  const onPasswordRules = useCallback(
    () => onOpenRules("password"),
    [onOpenRules]
  );

  return (
    <SettingsSectionCard
      layout="stacked"
      contentClassName={methodsStyles.sectionContent}
      title={
        <SectionTitle
          eyebrowID="SignUpAndLogInScreen.account.eyebrow"
          titleID="SignUpAndLogInScreen.account.title"
        />
      }
      description={<FormattedMessage id="SignUpAndLogInScreen.account.hint" />}
    >
      <MethodRow
        label={<FormattedMessage id="SignUpAndLogInScreen.account.password" />}
        ariaLabel={renderToString("SignUpAndLogInScreen.account.password")}
        description={
          <FormattedMessage id="SignUpAndLogInScreen.account.password.description" />
        }
        checked={accountSettings.password}
        onCheckedChange={onPassword}
      >
        {accountSettings.password ? (
          <div className={methodsStyles.methodInner}>
            <Button variant="ghost" size="2" onClick={onPasswordRules}>
              <MixerHorizontalIcon />
              <FormattedMessage id="SignUpAndLogInScreen.login.password.rules" />
            </Button>
          </div>
        ) : null}
      </MethodRow>
      <MethodRow
        label={<FormattedMessage id="SignUpAndLogInScreen.account.passkey" />}
        ariaLabel={renderToString("SignUpAndLogInScreen.account.passkey")}
        description={
          <FormattedMessage id="SignUpAndLogInScreen.account.passkey.description" />
        }
        checked={accountSettings.passkey}
        onCheckedChange={onPasskey}
      />
      <MethodRow
        label={<FormattedMessage id="SignUpAndLogInScreen.account.oauth" />}
        ariaLabel={renderToString("SignUpAndLogInScreen.account.oauth")}
        description={
          <FormattedMessage id="SignUpAndLogInScreen.account.oauth.description" />
        }
        checked={accountSettings.oauth}
        onCheckedChange={onOAuth}
      />
      <Text as="p" size="2" color="gray" className={styles.footer}>
        <FormattedMessage id="SignUpAndLogInScreen.account.footer" />
      </Text>
    </SettingsSectionCard>
  );
}

// ---- The tab ----

export function LoginIDsAndCodesTab(
  props: LoginIDsAndCodesTabProps
): React.ReactElement {
  const {
    appID,
    state,
    setState,
    flowsConfig,
    allStandard,
    resourcesState,
    setResourcesState,
    featureConfig,
  } = props;

  const [rulesKind, setRulesKind] = useState<RulesKind | null>(null);
  const onDismissRules = useCallback(() => setRulesKind(null), []);
  const setRules = useCallback(
    (fn: (rules: PageRules) => PageRules) => {
      setState((s) => {
        const rules = fn(s.rules);
        return rules === s.rules ? s : { ...s, rules };
      });
    },
    [setState]
  );

  // A login ID that is not allowed has no key entry, so its per-key
  // settings would not be saved.
  const keySettingsDisabled =
    rulesKind != null &&
    rulesKind !== "password" &&
    !state.allowedLoginIDs.includes(rulesKind);

  return (
    <div className={methodsStyles.tab}>
      <LoginIDsSection
        state={state}
        setState={setState}
        flowsConfig={flowsConfig}
        allStandard={allStandard}
        onOpenRules={setRulesKind}
      />
      <CodesSection state={state} setState={setState} />
      <AccountSettingsSection
        state={state}
        setState={setState}
        onOpenRules={setRulesKind}
      />
      <RulesDrawer
        appID={appID}
        kind={rulesKind}
        onDismiss={onDismissRules}
        rules={state.rules}
        setRules={setRules}
        resourcesState={resourcesState}
        setResourcesState={setResourcesState}
        featureConfig={featureConfig}
        keySettingsDisabledReason={
          keySettingsDisabled ? (
            <FormattedMessage id="SignUpAndLogInScreen.loginIDs.rules.not-allowed" />
          ) : undefined
        }
      />
    </div>
  );
}
