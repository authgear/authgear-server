import React, { useCallback, useContext } from "react";
import { produce } from "immer";
import { Button, Switch, Text } from "@radix-ui/themes";
import { Context, FormattedMessage } from "../../intl";
import { SettingsSectionCard } from "../../components/v2/SettingsSectionCard/SettingsSectionCard";
import { Callout } from "../../components/v2/Callout/Callout";
import { TextField } from "../../components/v2/TextField/TextField";
import { PortalAPIAppConfig } from "../../types";
import { parseDuration } from "../../util/duration";
import { LoginIDType, PageState, fromMinutes, toMinutes } from "./model";
import styles from "./AccountRecoveryTab.module.css";

export interface AccountRecoveryTabProps {
  appID: string;
  state: PageState;
  setState: (fn: (s: PageState) => PageState) => void;
  // The effective app config: the server's default validity periods are read
  // from it.
  config: PortalAPIAppConfig;
  // Opens the Methods tab, where Password is turned on.
  onGoToTab?: (tab: "methods") => void;
}

type SetPageState = AccountRecoveryTabProps["setState"];

type RecoveryMethod = "emailLink" | "emailCode" | "smsCode";
type Validity = "link" | "code";

interface MethodSpec {
  method: RecoveryMethod;
  loginID: LoginIDType;
  validity: Validity;
}

const methods: MethodSpec[] = [
  { method: "emailLink", loginID: "email", validity: "link" },
  { method: "emailCode", loginID: "email", validity: "code" },
  { method: "smsCode", loginID: "phone", validity: "code" },
];

const methodTitleIDs: Record<RecoveryMethod, string> = {
  emailLink: "SignUpAndLogInScreen.recovery.email-link",
  emailCode: "SignUpAndLogInScreen.recovery.email-code",
  smsCode: "SignUpAndLogInScreen.recovery.sms-code",
};

const methodDescriptionIDs: Record<RecoveryMethod, string> = {
  emailLink: "SignUpAndLogInScreen.recovery.email-link.description",
  emailCode: "SignUpAndLogInScreen.recovery.email-code.description",
  smsCode: "SignUpAndLogInScreen.recovery.sms-code.description",
};

const validityLabelIDs: Record<Validity, string> = {
  link: "SignUpAndLogInScreen.recovery.link-valid",
  code: "SignUpAndLogInScreen.recovery.code-valid",
};

const validityKeys: Record<Validity, "linkValidSeconds" | "codeValidSeconds"> =
  {
    link: "linkValidSeconds",
    code: "codeValidSeconds",
  };

function defaultMinutes(
  config: PortalAPIAppConfig,
  validity: Validity
): string | undefined {
  const period = config.forgot_password?.valid_periods?.[validity];
  return period == null || period === ""
    ? undefined
    : toMinutes(parseDuration(period));
}

function MethodRow(props: {
  spec: MethodSpec;
  state: PageState;
  setState: SetPageState;
  config: PortalAPIAppConfig;
  // Both code methods are on, and they share one validity period.
  codeShared: boolean;
}) {
  const { spec, state, setState, config, codeShared } = props;
  const { method, validity } = spec;
  const { renderToString } = useContext(Context);
  const checked = state.recovery[method];
  const key = validityKeys[validity];

  const onCheckedChange = useCallback(
    (checked: boolean) => {
      setState((s) =>
        produce(s, (s) => {
          s.recovery[method] = checked;
        })
      );
    },
    [setState, method]
  );

  const onValidityChange = useCallback(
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

  return (
    <div className={styles.row}>
      <Switch
        checked={checked}
        onCheckedChange={onCheckedChange}
        aria-label={renderToString(methodTitleIDs[method])}
      />
      <div className={styles.rowText}>
        <Text as="p" size="2" weight="medium">
          <FormattedMessage id={methodTitleIDs[method]} />
        </Text>
        <Text as="p" size="2" color="gray">
          <FormattedMessage id={methodDescriptionIDs[method]} />
        </Text>
        {checked ? (
          <div className={styles.validity}>
            <TextField
              size="2"
              type="text"
              label={<FormattedMessage id={validityLabelIDs[validity]} />}
              suffix={renderToString("SignUpAndLogInScreen.codes.minutes")}
              placeholder={defaultMinutes(config, validity)}
              value={toMinutes(state.recovery[key])}
              onChange={onValidityChange}
              hint={
                validity === "code" && codeShared ? (
                  <FormattedMessage id="SignUpAndLogInScreen.recovery.code-valid.shared" />
                ) : undefined
              }
              parentJSONPointer="/forgot_password/valid_periods"
              fieldName={validity}
            />
          </div>
        ) : null}
      </div>
    </div>
  );
}

export function AccountRecoveryTab(
  props: AccountRecoveryTabProps
): React.ReactElement {
  const { state, setState, config, onGoToTab } = props;
  const onMethods = useCallback(() => onGoToTab?.("methods"), [onGoToTab]);

  const listed = state.loginIDs.map((l) => l.type);
  const shown = methods.filter((m) => listed.includes(m.loginID));
  const anyOn = shown.some((m) => state.recovery[m.method]);
  const codeShared =
    shown.filter((m) => m.validity === "code" && state.recovery[m.method])
      .length > 1;

  const offered = state.password && shown.length > 0;
  let content: React.ReactNode;
  if (!state.password) {
    content = (
      <>
        <Text as="p" size="2" color="gray" className={styles.empty}>
          <FormattedMessage id="SignUpAndLogInScreen.recovery.no-password" />
        </Text>
        {onGoToTab != null ? (
          <Button
            type="button"
            variant="ghost"
            size="2"
            className={styles.goToMethods}
            onClick={onMethods}
          >
            <FormattedMessage id="SignUpAndLogInScreen.recovery.turn-on-password" />
          </Button>
        ) : null}
      </>
    );
  } else if (shown.length === 0) {
    content = (
      <Text as="p" size="2" color="gray" className={styles.empty}>
        <FormattedMessage id="SignUpAndLogInScreen.recovery.no-channel" />
      </Text>
    );
  } else {
    content = (
      <>
        <div className={styles.heading}>
          <Text as="p" size="2" weight="medium">
            <FormattedMessage id="SignUpAndLogInScreen.recovery.heading" />
          </Text>
          <Text as="p" size="2" color="gray">
            <FormattedMessage id="SignUpAndLogInScreen.recovery.hint" />
          </Text>
        </div>
        {shown.map((spec) => (
          <MethodRow
            key={spec.method}
            spec={spec}
            state={state}
            setState={setState}
            config={config}
            codeShared={codeShared}
          />
        ))}
        {anyOn ? null : (
          <Callout
            type="warning"
            showCloseButton={false}
            text={
              <FormattedMessage id="SignUpAndLogInScreen.recovery.none-on" />
            }
          />
        )}
      </>
    );
  }

  return (
    <div className={styles.tab}>
      <SettingsSectionCard
        layout="stacked"
        contentClassName={styles.sectionContent}
        title={
          offered ? (
            <FormattedMessage id="SignUpAndLogInScreen.recovery.title.forgot-password" />
          ) : (
            <FormattedMessage id="SignUpAndLogInScreen.recovery.title" />
          )
        }
      >
        {content}
      </SettingsSectionCard>
    </div>
  );
}
