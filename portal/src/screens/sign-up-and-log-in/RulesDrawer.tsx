import React, { useCallback, useContext, useMemo } from "react";
import { Button, Dialog, Text } from "@radix-ui/themes";
import { Context, FormattedMessage } from "../../intl";
import {
  AuthenticatorPasswordConfig,
  PortalAPIFeatureConfig,
} from "../../types";
import { ResourcesFormState } from "../../hook/useResourceForm";
import { EmailRules } from "../../graphql/portal/loginIDRules/EmailRules";
import { PhoneRules } from "../../graphql/portal/loginIDRules/PhoneRules";
import { UsernameRules } from "../../graphql/portal/loginIDRules/UsernameRules";
import PasswordSettings, {
  ResetPasswordWithEmailMethod,
  ResetPasswordWithPhoneMethod,
  State as PasswordSettingsState,
} from "../../graphql/portal/PasswordSettings";
import { LoginIDType, PageRules } from "./model";
import styles from "./MethodsTab.module.css";

export type RulesKind = LoginIDType | "password";

const titleIDs: Record<RulesKind, string> = {
  email: "SignUpAndLogInScreen.rules.email.title",
  phone: "SignUpAndLogInScreen.rules.phone.title",
  username: "SignUpAndLogInScreen.rules.username.title",
  password: "SignUpAndLogInScreen.rules.password.title",
};

type RulesState = PageRules & ResourcesFormState;

export interface RulesDrawerProps {
  appID: string;
  kind: RulesKind | null;
  onDismiss: () => void;
  rules: PageRules;
  setRules: (fn: (rules: PageRules) => PageRules) => void;
  resourcesState: ResourcesFormState;
  setResourcesState: (
    fn: (state: ResourcesFormState) => ResourcesFormState
  ) => void;
  featureConfig: PortalAPIFeatureConfig | null;
  // Set when the login ID has no key entry to save its per-key settings to.
  keySettingsDisabledReason?: React.ReactNode;
}

function sameRules(a: PageRules, b: PageRules): boolean {
  return (Object.keys(a) as (keyof PageRules)[]).every((k) => a[k] === b[k]);
}

function RulesBody(
  props: RulesDrawerProps & { kind: RulesKind }
): React.ReactElement {
  const {
    appID,
    kind,
    rules,
    setRules,
    resourcesState,
    setResourcesState,
    featureConfig,
    keySettingsDisabledReason,
  } = props;

  const rulesState: RulesState = {
    ...rules,
    resources: resourcesState.resources,
  };

  // The rule bodies edit one state holding both the config rules and the
  // resource files; split each change back to its owner.
  const setRulesState = useCallback(
    (fn: (state: RulesState) => RulesState) => {
      const next = fn({ ...rules, resources: resourcesState.resources });
      const { resources, ...nextRules } = next;
      if (resources !== resourcesState.resources) {
        setResourcesState((s) => ({ ...s, resources }));
      }
      if (!sameRules(nextRules, rules)) {
        setRules(() => nextRules);
      }
    },
    [rules, resourcesState.resources, setResourcesState, setRules]
  );

  const passwordState = useMemo<PasswordSettingsState>(
    () => ({
      // Reset is hidden; these only satisfy the props.
      forgotPasswordLinkValidPeriodSeconds: undefined,
      forgotPasswordCodeValidPeriodSeconds: undefined,
      resetPasswordWithEmailBy: ResetPasswordWithEmailMethod.Link,
      resetPasswordWithPhoneBy: ResetPasswordWithPhoneMethod.SMS,
      authenticatorPasswordConfig: rules.authenticatorPasswordConfig,
      passwordPolicyFeatureConfig:
        featureConfig?.authenticator?.password?.policy,
    }),
    [rules.authenticatorPasswordConfig, featureConfig]
  );
  const setPasswordState = useCallback(
    (fn: (state: PasswordSettingsState) => PasswordSettingsState) => {
      setRules((r) => {
        const next: AuthenticatorPasswordConfig = fn({
          ...passwordState,
          authenticatorPasswordConfig: r.authenticatorPasswordConfig,
        }).authenticatorPasswordConfig;
        return next === r.authenticatorPasswordConfig
          ? r
          : { ...r, authenticatorPasswordConfig: next };
      });
    },
    [passwordState, setRules]
  );

  switch (kind) {
    case "email":
      return (
        <EmailRules
          keySettingsDisabledReason={keySettingsDisabledReason}
          resources={rulesState.resources}
          loginIDKeyConfigsControl={rulesState.loginIDKeyConfigsControl}
          loginIDEmailConfig={rulesState.loginIDEmailConfig}
          setState={setRulesState}
        />
      );
    case "phone":
      return (
        <PhoneRules
          keySettingsDisabledReason={keySettingsDisabledReason}
          appID={appID}
          loginIDKeyConfigsControl={rulesState.loginIDKeyConfigsControl}
          phoneInputConfig={rulesState.phoneInputConfig}
          phoneInputFeatureConfig={featureConfig?.ui?.phone_input}
          setState={setRulesState}
        />
      );
    case "username":
      return (
        <UsernameRules
          keySettingsDisabledReason={keySettingsDisabledReason}
          resources={rulesState.resources}
          loginIDKeyConfigsControl={rulesState.loginIDKeyConfigsControl}
          loginIDUsernameConfig={rulesState.loginIDUsernameConfig}
          setState={setRulesState}
        />
      );
    case "password":
      return (
        <PasswordSettings
          {...passwordState}
          isLoginIDEmailEnabled={false}
          isLoginIDPhoneEnabled={false}
          hideReset={true}
          setState={setPasswordState}
        />
      );
  }
}

export function RulesDrawer(props: RulesDrawerProps): React.ReactElement {
  const { kind, onDismiss } = props;
  const { renderToString } = useContext(Context);

  const onOpenChange = useCallback(
    (open: boolean) => {
      if (!open) {
        onDismiss();
      }
    },
    [onDismiss]
  );

  return (
    <Dialog.Root open={kind != null} onOpenChange={onOpenChange}>
      <Dialog.Content
        className={styles.drawer}
        aria-describedby={undefined}
        maxWidth="720px"
      >
        {kind != null ? (
          <>
            <div className={styles.drawerHeader}>
              <Dialog.Title size="4" mb="0">
                {renderToString(titleIDs[kind])}
              </Dialog.Title>
              <Button variant="soft" color="gray" onClick={onDismiss}>
                <FormattedMessage id="SignUpAndLogInScreen.rules.done" />
              </Button>
            </div>
            <div className={styles.drawerBody}>
              <RulesBody {...props} kind={kind} />
              <Text as="p" size="2" color="gray">
                <FormattedMessage id="SignUpAndLogInScreen.rules.hint" />
              </Text>
            </div>
          </>
        ) : null}
      </Dialog.Content>
    </Dialog.Root>
  );
}
