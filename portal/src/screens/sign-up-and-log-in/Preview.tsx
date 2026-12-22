import React, { useCallback, useContext, useMemo } from "react";
import yaml from "js-yaml";
import { SegmentedControl, Text } from "@radix-ui/themes";
import { Context, FormattedMessage } from "../../intl";
import {
  AuthenticationFlowsConfig,
  AuthenticatorEmailOTPMode,
  AuthenticatorPhoneOTPMode,
  PortalAPIAppConfig,
} from "../../types";
import { oauthProviderMessageIDs } from "../../graphql/portal/authflows/labels";
import { formFieldLabel } from "../../graphql/portal/authflows/sketches";
import { StandardFlows } from "../../graphql/portal/standardFlows/standardFlows";
import { LoginIDType, PageState, loginIDNameIDs } from "./model";
import styles from "./Preview.module.css";

export interface PreviewProps {
  state: PageState;
  // The server-built flows Save writes; null while loading or unavailable.
  writtenFlows: StandardFlows | null;
  // The effective app config: social providers and attribute labels.
  config: PortalAPIAppConfig;
  // Controlled view, so the screen's menu can open the written flows.
  view: PreviewView;
  onViewChange: (view: PreviewView) => void;
}

export type PreviewView = "login" | "signup" | "yaml";
type View = PreviewView;

const viewIDs: Record<View, string> = {
  login: "SignUpAndLogInScreen.preview.view.login",
  signup: "SignUpAndLogInScreen.preview.view.signup",
  yaml: "SignUpAndLogInScreen.preview.view.yaml",
};

const views: View[] = ["login", "signup", "yaml"];

const loginIDInlineIDs: Record<LoginIDType, string> = {
  email: "SignUpAndLogInScreen.loginID.email.inline",
  phone: "SignUpAndLogInScreen.loginID.phone.inline",
  username: "SignUpAndLogInScreen.loginID.username.inline",
};

const emailSentIDs: Record<AuthenticatorEmailOTPMode, string> = {
  code: "SignUpAndLogInScreen.preview.sent.email.code",
  login_link: "SignUpAndLogInScreen.preview.sent.email.login_link",
};

const phoneSentIDs: Record<AuthenticatorPhoneOTPMode, string> = {
  whatsapp_sms: "SignUpAndLogInScreen.preview.sent.phone.whatsapp_sms",
  sms: "SignUpAndLogInScreen.preview.sent.phone.sms",
  whatsapp: "SignUpAndLogInScreen.preview.sent.phone.whatsapp",
};

interface SignupPage {
  title: string;
  detail: string;
}

function useListFormat(): (
  items: string[],
  type: "conjunction" | "disjunction"
) => string {
  const { locale } = useContext(Context);
  return useCallback(
    (items: string[], type: "conjunction" | "disjunction") =>
      new Intl.ListFormat(locale, { type }).format(items),
    [locale]
  );
}

function renderAccent(chunks: React.ReactNode): React.ReactElement {
  return <strong className={styles.accent}>{chunks}</strong>;
}

function LoginScreen(props: { state: PageState; config: PortalAPIAppConfig }) {
  const { state, config } = props;
  const { renderToString } = useContext(Context);
  const formatList = useListFormat();
  const listed = state.loginIDs.map((l) => l.type);
  const providers = state.socialLogIn
    ? config.identity?.oauth?.providers ?? []
    : [];

  return (
    <div className={styles.screen}>
      <Text as="p" size="3" weight="bold" className={styles.screenTitle}>
        <FormattedMessage id="SignUpAndLogInScreen.preview.login.title" />
      </Text>
      {listed.length > 0 ? (
        <>
          <Text as="div" size="2" className={styles.input}>
            {formatList(
              listed.map((t) => renderToString(loginIDNameIDs[t])),
              "disjunction"
            )}
          </Text>
          <Text as="div" size="2" className={styles.primary}>
            <FormattedMessage id="SignUpAndLogInScreen.preview.continue" />
          </Text>
        </>
      ) : null}
      {state.passkey ? (
        <Text as="div" size="2" className={styles.alt}>
          <FormattedMessage id="SignUpAndLogInScreen.preview.login.passkey" />
        </Text>
      ) : null}
      {providers.length > 0 && (listed.length > 0 || state.passkey) ? (
        <Text as="p" size="1" color="gray" className={styles.center}>
          <FormattedMessage id="SignUpAndLogInScreen.preview.login.or" />
        </Text>
      ) : null}
      {providers.map((p) => (
        <Text
          key={`${p.type}/${p.alias}/${p.app_type ?? ""}`}
          as="div"
          size="2"
          className={styles.alt}
        >
          <FormattedMessage
            id="SignUpAndLogInScreen.preview.login.provider"
            values={{
              provider: renderToString(oauthProviderMessageIDs[p.type]),
            }}
          />
        </Text>
      ))}
      {state.newAccounts === "page" ? (
        <Text as="p" size="1" color="gray" className={styles.center}>
          <FormattedMessage
            id="SignUpAndLogInScreen.preview.login.footer.page"
            values={{ b: renderAccent }}
          />
        </Text>
      ) : state.newAccounts === "auto" ? (
        <Text as="p" size="1" color="gray" className={styles.center}>
          <FormattedMessage id="SignUpAndLogInScreen.preview.login.footer.auto" />
        </Text>
      ) : null}
    </div>
  );
}

function useSignupPages(
  state: PageState,
  config: PortalAPIAppConfig
): SignupPage[] {
  const { renderToString } = useContext(Context);
  const formatList = useListFormat();

  return useMemo(() => {
    const ids = state.loginIDs.map((l) => l.type);
    const inline = (t: LoginIDType) => renderToString(loginIDInlineIDs[t]);
    const verifies = (t: LoginIDType) =>
      (t === "email" || t === "phone") &&
      (state.loginIDs.find((l) => l.type === t)?.verify ?? false);
    const sentAs = (t: LoginIDType) =>
      t === "email"
        ? renderToString(emailSentIDs[state.delivery.emailMode])
        : renderToString(phoneSentIDs[state.delivery.phoneMode]);

    const pages: SignupPage[] = [];
    if (ids.length === 0) {
      pages.push({
        title: renderToString("SignUpAndLogInScreen.preview.signup.social"),
        detail: renderToString(
          "SignUpAndLogInScreen.preview.signup.social.detail"
        ),
      });
    } else if (state.signupLoginIDs === "one_of" || ids.length === 1) {
      pages.push({
        title: renderToString("SignUpAndLogInScreen.preview.signup.enter", {
          loginIDs: formatList(ids.map(inline), "disjunction"),
        }),
        detail: renderToString(
          ids.length > 1
            ? "SignUpAndLogInScreen.preview.signup.enter.pick-one"
            : "SignUpAndLogInScreen.preview.signup.enter.first"
        ),
      });
      const verified = ids.filter(verifies);
      if (verified.length > 0) {
        const values = {
          loginIDs: formatList(verified.map(inline), "disjunction"),
          methods: formatList(verified.map(sentAs), "disjunction"),
          only: formatList(verified.map(inline), "conjunction"),
        };
        pages.push({
          title: renderToString(
            "SignUpAndLogInScreen.preview.signup.verify",
            values
          ),
          detail: renderToString(
            verified.length < ids.length
              ? "SignUpAndLogInScreen.preview.signup.verify.detail.only-for"
              : "SignUpAndLogInScreen.preview.signup.verify.detail",
            values
          ),
        });
      }
    } else {
      ids.forEach((t, i) => {
        pages.push({
          title: renderToString("SignUpAndLogInScreen.preview.signup.enter", {
            loginIDs: inline(t),
          }),
          detail: renderToString(
            i === 0
              ? "SignUpAndLogInScreen.preview.signup.enter.first"
              : "SignUpAndLogInScreen.preview.signup.enter.after"
          ),
        });
        if (verifies(t)) {
          pages.push({
            title: renderToString(
              "SignUpAndLogInScreen.preview.signup.verify",
              { loginIDs: inline(t) }
            ),
            detail: renderToString(
              "SignUpAndLogInScreen.preview.signup.verify.detail",
              { methods: sentAs(t) }
            ),
          });
        }
      });
    }

    if (state.password && ids.length > 0) {
      pages.push({
        title: renderToString("SignUpAndLogInScreen.preview.signup.password"),
        detail: renderToString(
          "SignUpAndLogInScreen.preview.signup.password.detail"
        ),
      });
    }

    if (state.formFields.length > 0) {
      const customAttributes =
        config.user_profile?.custom_attributes?.attributes ?? [];
      pages.push({
        title: renderToString("SignUpAndLogInScreen.preview.signup.profile"),
        detail: formatList(
          state.formFields.map((f) => {
            const field = formFieldLabel(
              f.pointer,
              customAttributes,
              renderToString
            );
            return f.required
              ? field
              : renderToString(
                  "SignUpAndLogInScreen.preview.signup.profile.optional",
                  { field }
                );
          }),
          "conjunction"
        ),
      });
    }

    if (state.passkey) {
      pages.push({
        title: renderToString("SignUpAndLogInScreen.preview.signup.passkey"),
        detail: renderToString(
          "SignUpAndLogInScreen.preview.signup.passkey.detail"
        ),
      });
    }
    return pages;
  }, [state, config, renderToString, formatList]);
}

function SignupSteps(props: { state: PageState; config: PortalAPIAppConfig }) {
  const { state, config } = props;
  const pages = useSignupPages(state, config);

  if (state.newAccounts === "admins") {
    return (
      <div className={styles.screen}>
        <Text as="p" size="3" weight="bold" className={styles.screenTitle}>
          <FormattedMessage id="SignUpAndLogInScreen.preview.signup.off" />
        </Text>
        <Text as="p" size="1" color="gray" className={styles.center}>
          <FormattedMessage id="SignUpAndLogInScreen.preview.signup.off.description" />
        </Text>
      </div>
    );
  }

  return (
    <ol className={styles.steps}>
      {pages.map((page, i) => (
        <li key={i} className={styles.step}>
          <span className={styles.stepNumber}>{i + 1}</span>
          <div className={styles.stepText}>
            <Text as="p" size="2" weight="bold">
              {page.title}
            </Text>
            <Text as="p" size="1" color="gray">
              {page.detail}
            </Text>
          </div>
        </li>
      ))}
    </ol>
  );
}

function flowsYAML(flows: StandardFlows): string {
  const config: AuthenticationFlowsConfig = {
    signup_flows: [flows.signup],
    promote_flows: [flows.promote],
    login_flows: [flows.login],
    signup_login_flows: [flows.signupLogin],
    reauth_flows: [flows.reauth],
  };
  if (flows.accountRecovery != null) {
    config.account_recovery_flows = [flows.accountRecovery];
  }
  return yaml.dump({ authentication_flow: config });
}

function WrittenFlows(props: { writtenFlows: StandardFlows | null }) {
  const { writtenFlows } = props;
  const text = useMemo(
    () => (writtenFlows == null ? null : flowsYAML(writtenFlows)),
    [writtenFlows]
  );

  if (text == null) {
    return (
      <Text as="p" size="2" color="gray" className={styles.waiting}>
        <FormattedMessage id="SignUpAndLogInScreen.preview.yaml.waiting" />
      </Text>
    );
  }
  return (
    <>
      <pre className={styles.yaml}>{text}</pre>
      <Text as="p" size="1" color="gray" className={styles.yamlHint}>
        <FormattedMessage id="SignUpAndLogInScreen.preview.yaml.hint" />
      </Text>
    </>
  );
}

export function Preview(props: PreviewProps): React.ReactElement {
  const { state, writtenFlows, config, view, onViewChange } = props;
  const { renderToString } = useContext(Context);
  const onValueChange = useCallback(
    (value: string) => {
      onViewChange(value as View);
    },
    [onViewChange]
  );

  return (
    <section className={styles.preview}>
      <div className={styles.head}>
        <Text as="p" size="2" weight="bold">
          <FormattedMessage id="SignUpAndLogInScreen.preview.title" />
        </Text>
        <SegmentedControl.Root
          size="1"
          value={view}
          onValueChange={onValueChange}
          aria-label={renderToString("SignUpAndLogInScreen.preview.view.label")}
        >
          {views.map((v) => (
            <SegmentedControl.Item key={v} value={v}>
              <FormattedMessage id={viewIDs[v]} />
            </SegmentedControl.Item>
          ))}
        </SegmentedControl.Root>
      </div>
      {view === "yaml" ? (
        <WrittenFlows writtenFlows={writtenFlows} />
      ) : (
        <div className={styles.stage}>
          {view === "login" ? (
            <LoginScreen state={state} config={config} />
          ) : (
            <SignupSteps state={state} config={config} />
          )}
        </div>
      )}
    </section>
  );
}
