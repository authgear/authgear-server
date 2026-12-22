import React, {
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";
import { useParams } from "react-router-dom";
import {
  Button,
  DropdownMenu,
  Heading,
  IconButton,
  Text,
} from "@radix-ui/themes";
import { DotsHorizontalIcon } from "@radix-ui/react-icons";
import { Context, FormattedMessage } from "../../intl";
import ShowLoading from "../../ShowLoading";
import ShowError from "../../ShowError";
import ScreenContent from "../../ScreenContent";
import FormContainer from "../../FormContainer";
import {
  FormModel,
  useFormContainerBaseContext,
} from "../../FormContainerBase";
import { Callout } from "../../components/v2/Callout/Callout";
import { PrimaryButton } from "../../components/v2/Button/PrimaryButton/PrimaryButton";
import {
  OverflowTabOption,
  OverflowTabs,
} from "../../components/v2/OverflowTabs/OverflowTabs";
import { PortalAPIAppConfig } from "../../types";
import { useAppConfigForm } from "../../hook/useAppConfigForm";
import { usePivotNavigation } from "../../hook/usePivot";
import Link from "../../Link";
import {
  ResourceFormModel,
  ResourcesFormState,
  useResourceForm,
} from "../../hook/useResourceForm";
import { useAppFeatureConfigQuery } from "../../graphql/portal/query/appFeatureConfigQuery";
import { loginIDRuleSpecifiers } from "../../graphql/portal/loginIDRules/shared";
import {
  DEFAULT_FLOW_NAME,
  flowListPath,
  SIGN_UP_AND_LOG_IN_TAB_PARAM,
  SignUpAndLogInTab,
  flowTypes,
} from "../../graphql/portal/authflows/model";
import { FlowAction } from "../../graphql/portal/authflows/list/actions";
import { GroupAction } from "../../graphql/portal/authflows/list/groups";
import { applyListEdits } from "../../graphql/portal/authflows/list/edits";
import { removeStoredDraft } from "../../graphql/portal/authflows/edit/draftStorage";
import {
  StandardFlows,
  StandardOptions,
  hasStandardUpdate,
  isStandardMode,
  readStandardOptions,
  useStandardFlows,
  writtenDefault,
} from "../../graphql/portal/standardFlows/standardFlows";
import {
  CustomPageState,
  FormState,
  NewAccounts,
  PageState,
  constructFormConfig,
  constructFormState,
  constructPageConfig,
  customStateForSwitch,
  hasLegacyFlows,
  pageOptions,
  writeFlowsForSave,
} from "./model";
import { MethodsTab } from "./MethodsTab";
import { AccountRecoveryTab } from "./AccountRecoveryTab";
import { CollectProfileTab } from "./CollectProfileTab";
import { FlowsTab } from "./FlowsTab";
import { LoginIDsAndCodesTab } from "./LoginIDsAndCodesTab";
import { Preview, PreviewView } from "./Preview";
import styles from "./SignUpAndLogInScreen.module.css";

type Tab = SignUpAndLogInTab;

const tabIDs: Record<Tab, string> = {
  methods: "SignUpAndLogInScreen.tab.methods",
  recovery: "SignUpAndLogInScreen.tab.recovery",
  profile: "SignUpAndLogInScreen.tab.profile",
  flows: "SignUpAndLogInScreen.tab.flows",
  "login-ids": "SignUpAndLogInScreen.tab.login-ids",
};

const standardTabs: Tab[] = ["methods", "recovery", "profile"];
// Standard mode keeps flows from before custom mode existed in a tab.
const standardTabsWithFlows: Tab[] = [...standardTabs, "flows"];
const customTabs: Tab[] = ["flows", "login-ids"];

// Waits for typing to settle before asking the server to build the flows.
const BUILD_DELAY_MS = 400;

type Build = (
  config: PortalAPIAppConfig,
  options: StandardOptions
) => Promise<StandardFlows>;

interface BuildInput {
  config: PortalAPIAppConfig;
  options: StandardOptions;
}

interface BuiltFlows {
  flows: StandardFlows | null;
  error: unknown;
  retry: () => void;
}

// The server-built flows for input, rebuilt when input changes. flows is null
// while the build for the current input is pending, and after a failed one.
function useBuiltFlows(
  build: Build,
  input: BuildInput | null,
  delayMs: number
): BuiltFlows {
  // Compared by value: the draft config is a new object on every edit.
  const key = useMemo(
    () => (input == null ? null : JSON.stringify(input)),
    [input]
  );
  const [attempt, setAttempt] = useState(0);
  // Tagged with its input, so a build for an older input is never shown.
  const [result, setResult] = useState<{
    key: string;
    flows: StandardFlows | null;
    error: unknown;
  } | null>(null);

  useEffect(() => {
    if (key == null) {
      return undefined;
    }
    let cancelled = false;
    const timer = setTimeout(() => {
      const { config, options } = JSON.parse(key) as BuildInput;
      build(config, options).then(
        (flows) => {
          if (!cancelled) {
            setResult({ key, flows, error: null });
          }
        },
        (error: unknown) => {
          if (!cancelled) {
            setResult({ key, flows: null, error });
          }
        }
      );
    }, delayMs);
    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [build, key, delayMs, attempt]);

  const retry = useCallback(() => setAttempt((a) => a + 1), []);

  const current = key != null && result?.key === key ? result : null;
  return {
    flows: current?.flows ?? null,
    error: current?.error ?? null,
    retry,
  };
}

function hasWrittenDefaultFlows(config: PortalAPIAppConfig): boolean {
  return flowTypes.some((type) => writtenDefault(config, type) != null);
}

// Flow groups that name a flow other than default, and the applications
// sent to such a flow by their allowlist.
function routedToOtherFlows(config: PortalAPIAppConfig): {
  apps: string[];
  groups: string[];
} {
  const groups = (config.ui?.authentication_flow?.groups ?? [])
    .filter((g) => (g.flows ?? []).some((f) => f.name !== DEFAULT_FLOW_NAME))
    .map((g) => g.name);
  const apps = (config.oauth?.clients ?? [])
    .filter((client) => {
      const allowlist = client.x_authentication_flow_allowlist;
      return (
        (allowlist?.flows ?? []).some((f) => f.name !== DEFAULT_FLOW_NAME) ||
        (allowlist?.groups ?? []).some((g) => groups.includes(g.name))
      );
    })
    .map((client) => client.name ?? client.client_id);
  return { apps, groups };
}

interface ContentProps {
  appID: string;
  state: FormState;
  setState: (fn: (s: FormState) => FormState) => void;
  initialState: FormState;
  rawConfig: PortalAPIAppConfig;
  effectiveConfig: PortalAPIAppConfig;
  resourceForm: ResourceFormModel<ResourcesFormState>;
  featureConfig: ReturnType<typeof useAppFeatureConfigQuery>;
  build: Build;
  // Saves only the rebuilt standard flows, keeping pending edits.
  saveUpdate: () => Promise<void>;
}

function SignUpAndLogInContent(props: ContentProps): React.ReactElement {
  const {
    appID,
    state,
    setState,
    initialState,
    rawConfig,
    effectiveConfig,
    resourceForm,
    featureConfig,
    build,
    saveUpdate,
  } = props;
  const { renderToString, locale } = useContext(Context);
  const { canSave, isUpdating, onSave, getIsDirty } =
    useFormContainerBaseContext();

  const standardState = state.standard;
  const initialStandardState = initialState.standard;
  const setStandardState = useCallback(
    (fn: (s: PageState) => PageState) =>
      setState((s) => ({ ...s, standard: fn(s.standard) })),
    [setState]
  );
  const setCustomState = useCallback(
    (fn: (s: CustomPageState) => CustomPageState) =>
      setState((s) => ({ ...s, custom: fn(s.custom) })),
    [setState]
  );

  const [previewView, setPreviewView] = useState<PreviewView>("login");
  const [confirmingSwitchBack, setConfirmingSwitchBack] = useState(false);

  const custom = !isStandardMode(rawConfig);
  // A pending switch shows the mode Save leaves the project in.
  const showingCustom = (custom && !state.switchBack) || state.switchToCustom;

  // Read from the saved config, so the tab stays while its flows are removed.
  const legacyFlows = useMemo(() => hasLegacyFlows(rawConfig), [rawConfig]);
  const visibleTabs = showingCustom
    ? customTabs
    : legacyFlows
    ? standardTabsWithFlows
    : standardTabs;
  // In the URL, so the editor's back link lands on the Flows tab. A switch,
  // or discarding one, changes the tabs: an unavailable one falls back to the
  // first.
  const { selectedKey: tab, onChangeKey: setTab } = usePivotNavigation<Tab>(
    visibleTabs,
    undefined,
    SIGN_UP_AND_LOG_IN_TAB_PARAM
  );

  // What Save writes, built live while the page's settings describe it.
  const draftInput = useMemo<BuildInput | null>(
    () =>
      showingCustom
        ? null
        : {
            config: constructPageConfig(
              rawConfig,
              initialStandardState,
              standardState,
              effectiveConfig
            ),
            options: pageOptions(standardState),
          },
    [
      showingCustom,
      rawConfig,
      initialStandardState,
      standardState,
      effectiveConfig,
    ]
  );
  const written = useBuiltFlows(build, draftInput, BUILD_DELAY_MS);

  // The written default flows against a build of the same settings now: in
  // standard mode it tells an update, in custom mode each flow's status.
  const updateInput = useMemo<BuildInput | null>(
    () =>
      hasWrittenDefaultFlows(rawConfig)
        ? { config: rawConfig, options: readStandardOptions(rawConfig) }
        : null,
    [rawConfig]
  );
  const current = useBuiltFlows(build, updateInput, 0);
  const hasUpdate =
    !custom &&
    current.flows != null &&
    hasStandardUpdate(rawConfig, current.flows);

  // The flow list shows its pending edits; Save writes them.
  const listConfig = useMemo(
    () => applyListEdits(rawConfig, state.flowEdits),
    [rawConfig, state.flowEdits]
  );
  const onRunFlow = useCallback(
    (action: FlowAction) =>
      setState((s) => ({
        ...s,
        flowEdits: [...s.flowEdits, { kind: "flow", action }],
      })),
    [setState]
  );
  const onRunGroup = useCallback(
    (action: GroupAction) =>
      setState((s) => ({
        ...s,
        flowEdits: [...s.flowEdits, { kind: "group", action }],
      })),
    [setState]
  );

  // New accounts edits the settings Save writes: the custom ones, except
  // while Use custom auth flows is pending, which saves the standard ones.
  const savesCustom = custom && !state.switchBack;
  const newAccounts = savesCustom
    ? state.custom.newAccounts
    : state.standard.newAccounts;
  const onNewAccountsChange = useCallback(
    (value: NewAccounts) =>
      setState((s) =>
        savesCustom
          ? { ...s, custom: { ...s.custom, newAccounts: value } }
          : { ...s, standard: { ...s.standard, newAccounts: value } }
      ),
    [setState, savesCustom]
  );

  const buildError = written.error ?? current.error;
  const retryBuild = useCallback(() => {
    if (written.error != null) {
      written.retry();
    }
    if (current.error != null) {
      current.retry();
    }
  }, [written, current]);

  const routed = useMemo(() => routedToOtherFlows(rawConfig), [rawConfig]);
  const formatList = useCallback(
    (items: string[]) =>
      new Intl.ListFormat(locale, { type: "conjunction" }).format(items),
    [locale]
  );

  const tabOptions = useMemo<OverflowTabOption[]>(
    () =>
      visibleTabs.map((t) => ({ value: t, label: renderToString(tabIDs[t]) })),
    [visibleTabs, renderToString]
  );
  // Where the routed flows can be seen, when the page has them in a tab.
  const seeFlows = useMemo(
    () =>
      visibleTabs.includes("flows") ? (
        <>
          {" "}
          <FormattedMessage
            id="SignUpAndLogInScreen.routed.see-flows"
            values={{
              // eslint-disable-next-line react/no-unstable-nested-components
              flows: (chunks: React.ReactNode) => (
                <Link to={flowListPath(appID)}>{chunks}</Link>
              ),
            }}
          />
        </>
      ) : null,
    [visibleTabs, appID]
  );
  const onTabChange = useCallback(
    (value: string) => {
      setTab(value as Tab);
    },
    [setTab]
  );
  const onGoToTab = useCallback((t: Tab) => setTab(t), [setTab]);

  const onUseCustom = useCallback(() => {
    // Login IDs and codes starts from the standard edits made so far.
    setState((s) => ({
      ...s,
      switchToCustom: true,
      custom: customStateForSwitch(
        effectiveConfig,
        initialStandardState,
        s.standard
      ),
    }));
    setTab("flows");
  }, [setState, setTab, effectiveConfig, initialStandardState]);
  const onAskSwitchBack = useCallback(() => {
    setConfirmingSwitchBack(true);
  }, []);
  const onKeepCustom = useCallback(() => {
    setConfirmingSwitchBack(false);
    setState((s) => (s.switchBack ? { ...s, switchBack: false } : s));
  }, [setState]);
  const onConfirmSwitchBack = useCallback(() => {
    setConfirmingSwitchBack(false);
    setState((s) => ({ ...s, switchBack: true }));
  }, [setState]);
  const onViewWrittenFlows = useCallback(() => {
    setPreviewView("yaml");
  }, []);
  const onSaveUpdate = useCallback(() => {
    // A failure lands in the form's error bar.
    saveUpdate().catch(() => {});
  }, [saveUpdate]);

  return (
    <ScreenContent>
      <header className={styles.header}>
        <div className={styles.headerText}>
          <Heading as="h1" size="5" weight="bold" className={styles.title}>
            <FormattedMessage id="SignUpAndLogInScreen.title" />
          </Heading>
          <Text as="p" size="2" color="gray" className={styles.description}>
            <FormattedMessage id="SignUpAndLogInScreen.description" />
          </Text>
        </div>
        <div className={styles.headerActions}>
          <DropdownMenu.Root>
            <DropdownMenu.Trigger>
              <IconButton
                type="button"
                variant="soft"
                color="gray"
                aria-label={renderToString("SignUpAndLogInScreen.menu.label")}
              >
                <DotsHorizontalIcon />
              </IconButton>
            </DropdownMenu.Trigger>
            <DropdownMenu.Content size="2" align="end">
              {custom ? (
                <DropdownMenu.Item
                  disabled={state.switchBack}
                  onSelect={onAskSwitchBack}
                >
                  {renderToString("SignUpAndLogInScreen.menu.switch-back")}
                </DropdownMenu.Item>
              ) : (
                <DropdownMenu.Item
                  disabled={state.switchToCustom}
                  onSelect={onUseCustom}
                >
                  {renderToString("SignUpAndLogInScreen.menu.use-custom")}
                </DropdownMenu.Item>
              )}
              {showingCustom ? null : (
                <DropdownMenu.Item onSelect={onViewWrittenFlows}>
                  {renderToString("SignUpAndLogInScreen.menu.view-written")}
                </DropdownMenu.Item>
              )}
            </DropdownMenu.Content>
          </DropdownMenu.Root>
          <PrimaryButton
            size="2"
            disabled={!canSave}
            loading={isUpdating}
            // onSave's argument is ignoreConflict; don't pass the event.
            onClick={() => onSave()}
            text={<FormattedMessage id="save" />}
          />
        </div>
      </header>

      <div className={styles.notices}>
        {custom && !state.switchBack && confirmingSwitchBack ? (
          <Callout
            type="warning"
            showCloseButton={false}
            text={
              <span className={styles.notice}>
                <span className={styles.noticeText}>
                  <strong className={styles.noticeTitle}>
                    <FormattedMessage id="SignUpAndLogInScreen.switch-back.confirm.title" />
                  </strong>
                  <FormattedMessage id="SignUpAndLogInScreen.switch-back.confirm.description" />
                </span>
                <span className={styles.noticeActions}>
                  <Button
                    type="button"
                    size="1"
                    variant="soft"
                    color="gray"
                    onClick={onKeepCustom}
                  >
                    <FormattedMessage id="SignUpAndLogInScreen.switch-back.keep" />
                  </Button>
                  <Button type="button" size="1" onClick={onConfirmSwitchBack}>
                    <FormattedMessage id="SignUpAndLogInScreen.switch-back.confirm.switch" />
                  </Button>
                </span>
              </span>
            }
          />
        ) : null}
        {custom && state.switchBack ? (
          <Callout
            type="warning"
            showCloseButton={false}
            text={
              <span className={styles.notice}>
                <span className={styles.noticeText}>
                  <FormattedMessage id="SignUpAndLogInScreen.switch-back.pending" />
                </span>
                <span className={styles.noticeActions}>
                  <Button
                    type="button"
                    size="1"
                    variant="soft"
                    color="gray"
                    onClick={onKeepCustom}
                  >
                    <FormattedMessage id="SignUpAndLogInScreen.switch-back.keep" />
                  </Button>
                </span>
              </span>
            }
          />
        ) : null}
        {hasUpdate && !state.switchToCustom ? (
          <Callout
            type="info"
            showCloseButton={false}
            text={
              <span className={styles.notice}>
                <span className={styles.noticeText}>
                  <FormattedMessage id="SignUpAndLogInScreen.update.notice" />
                </span>
                <span className={styles.noticeActions}>
                  <Button
                    type="button"
                    size="1"
                    variant="soft"
                    disabled={isUpdating}
                    onClick={onSaveUpdate}
                  >
                    <FormattedMessage id="SignUpAndLogInScreen.update.save" />
                  </Button>
                </span>
              </span>
            }
          />
        ) : null}
        {!custom && !state.switchToCustom && routed.apps.length > 0 ? (
          <Callout
            type="info"
            showCloseButton={false}
            text={
              <>
                <FormattedMessage
                  id="SignUpAndLogInScreen.routed.apps"
                  values={{ apps: formatList(routed.apps) }}
                />
                {seeFlows}
              </>
            }
          />
        ) : null}
        {!custom && !state.switchToCustom && routed.groups.length > 0 ? (
          <Callout
            type="info"
            showCloseButton={false}
            text={
              <>
                <FormattedMessage
                  id="SignUpAndLogInScreen.routed.groups"
                  values={{ groups: formatList(routed.groups) }}
                />
                {seeFlows}
              </>
            }
          />
        ) : null}
        {buildError != null ? (
          <ShowError error={buildError} onRetry={retryBuild} />
        ) : null}
      </div>

      <div className={styles.body}>
        <OverflowTabs
          value={tab}
          onValueChange={onTabChange}
          tabs={tabOptions}
        />
        {tab === "flows" ? (
          <FlowsTab
            appID={appID}
            custom={showingCustom}
            config={listConfig}
            effectiveConfig={effectiveConfig}
            newAccounts={newAccounts}
            onNewAccountsChange={onNewAccountsChange}
            built={current.flows}
            allStandard={state.switchToCustom}
            unsaved={getIsDirty()}
            allowedLoginIDs={
              showingCustom
                ? state.custom.allowedLoginIDs
                : state.standard.loginIDs.map((l) => l.type)
            }
            onRunFlow={onRunFlow}
            onRunGroup={onRunGroup}
          />
        ) : showingCustom ? (
          <LoginIDsAndCodesTab
            appID={appID}
            state={state.custom}
            setState={setCustomState}
            flowsConfig={listConfig}
            allStandard={state.switchToCustom}
            resourcesState={resourceForm.state}
            setResourcesState={resourceForm.setState}
            featureConfig={featureConfig.effectiveFeatureConfig}
          />
        ) : (
          <div className={styles.columns}>
            <div className={styles.main}>
              {tab === "methods" ? (
                <MethodsTab
                  appID={appID}
                  state={standardState}
                  setState={setStandardState}
                  config={effectiveConfig}
                  resourcesState={resourceForm.state}
                  setResourcesState={resourceForm.setState}
                  featureConfig={featureConfig.effectiveFeatureConfig}
                  onGoToTab={onGoToTab}
                />
              ) : null}
              {tab === "recovery" ? (
                <AccountRecoveryTab
                  appID={appID}
                  state={standardState}
                  setState={setStandardState}
                  config={effectiveConfig}
                  onGoToTab={onGoToTab}
                />
              ) : null}
              {tab === "profile" ? (
                <CollectProfileTab
                  appID={appID}
                  state={standardState}
                  setState={setStandardState}
                  config={effectiveConfig}
                />
              ) : null}
            </div>
            <aside className={styles.side}>
              <Preview
                state={standardState}
                writtenFlows={written.flows}
                config={effectiveConfig}
                view={previewView}
                onViewChange={setPreviewView}
              />
            </aside>
          </div>
        )}
      </div>
    </ScreenContent>
  );
}

const SignUpAndLogInScreen: React.VFC = function SignUpAndLogInScreen() {
  const { appID } = useParams() as { appID: string };
  const { build } = useStandardFlows(appID);

  // Save also writes the server-built flows the mode calls for.
  const transformConfig = useCallback(
    async (config: PortalAPIAppConfig, s: FormState) =>
      writeFlowsForSave(config, s, build),
    [build]
  );

  const configForm = useAppConfigForm({
    appID,
    constructFormState,
    constructConfig: constructFormConfig,
    transformConfig,
  });
  const resourceForm = useResourceForm(appID, loginIDRuleSpecifiers);
  const featureConfig = useAppFeatureConfigQuery(appID);

  const configIsDirty = configForm.getIsDirty;
  const resourcesIsDirty = resourceForm.getIsDirty;
  // A switch changes no setting, but Save then writes the flows.
  const switching =
    configForm.state.switchBack || configForm.state.switchToCustom;
  const getIsDirty = useCallback(
    () => configIsDirty() || resourcesIsDirty() || switching,
    [configIsDirty, resourcesIsDirty, switching]
  );

  const { saveWith, saveOnly } = configForm;
  const saveResources = resourceForm.save;
  const { flowEdits } = configForm.state;
  const save = useCallback(
    async (ignoreConflict: boolean = false) => {
      // saveWith saves even when no setting changed, as a switch needs.
      if (configIsDirty() || switching) {
        await saveWith((s) => s, ignoreConflict);
        // A draft kept in this browser for a deleted flow is not offered
        // back if the name is used again.
        for (const edit of flowEdits) {
          if (edit.kind === "flow" && edit.action.kind === "delete") {
            removeStoredDraft(appID, edit.action.type, edit.action.name);
          }
        }
      }
      await saveResources(ignoreConflict);
    },
    [configIsDirty, switching, saveWith, saveResources, flowEdits, appID]
  );
  const saveUpdate = useCallback(async () => saveOnly((s) => s), [saveOnly]);

  const resetConfig = configForm.reset;
  const resetResources = resourceForm.reset;
  const reset = useCallback(() => {
    resetConfig();
    resetResources();
  }, [resetConfig, resetResources]);

  const reloadConfig = configForm.reload;
  const reloadResources = resourceForm.reload;
  const refetchFeatureConfig = featureConfig.refetch;
  const reload = useCallback(() => {
    reloadConfig();
    reloadResources();
    refetchFeatureConfig().finally(() => {});
  }, [reloadConfig, reloadResources, refetchFeatureConfig]);

  const form: FormModel = {
    isUpdating: configForm.isUpdating || resourceForm.isUpdating,
    updateError: configForm.updateError ?? resourceForm.updateError,
    getIsDirty,
    reset,
    save,
  };

  // The rules drawers edit the resources, so the tabs wait for both forms.
  if (
    configForm.isLoading ||
    resourceForm.isLoading ||
    featureConfig.isLoading
  ) {
    return <ShowLoading />;
  }
  const loadError =
    configForm.loadError ?? resourceForm.loadError ?? featureConfig.loadError;
  if (loadError != null) {
    return <ShowError error={loadError} onRetry={reload} />;
  }
  if (configForm.rawConfig == null) {
    return <ShowLoading />;
  }

  return (
    <FormContainer form={form}>
      <SignUpAndLogInContent
        appID={appID}
        state={configForm.state}
        setState={configForm.setState}
        initialState={configForm.initialState}
        rawConfig={configForm.rawConfig}
        effectiveConfig={configForm.effectiveConfig}
        resourceForm={resourceForm}
        featureConfig={featureConfig}
        build={build}
        saveUpdate={saveUpdate}
      />
    </FormContainer>
  );
};

export default SignUpAndLogInScreen;
