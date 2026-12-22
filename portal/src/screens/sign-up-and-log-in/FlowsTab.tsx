import React, { useCallback, useContext, useMemo, useState } from "react";
import { Button, DropdownMenu, Heading, Text } from "@radix-ui/themes";
import { ChevronDownIcon } from "@radix-ui/react-icons";
import { Context, FormattedMessage } from "../../intl";
import Link from "../../Link";
import { Badge } from "../../components/v2/Badge/Badge";
import { CardTable } from "../../components/v2/CardTable/CardTable";
import { Callout } from "../../components/v2/Callout/Callout";
import { Tooltip } from "../../components/v2/Tooltip/Tooltip";
import { AuthenticationFlowsConfig, PortalAPIAppConfig } from "../../types";
import {
  DEFAULT_FLOW_NAME,
  FlowType,
  flowListKey,
  flowPath,
  flowTypes,
} from "../../graphql/portal/authflows/model";
import { FlowAction } from "../../graphql/portal/authflows/list/actions";
import {
  CREATABLE_TYPES,
  CreatableType,
} from "../../graphql/portal/authflows/list/rows";
import { GroupAction } from "../../graphql/portal/authflows/list/groups";
import { FlowList } from "../../graphql/portal/authflows/list/FlowList";
import { FlowGroupsSection } from "../../graphql/portal/authflows/list/FlowGroupsSection";
import { NewFlowDialog } from "../../graphql/portal/authflows/list/NewFlowDialog";
import {
  StandardFlows,
  builtFlowOf,
  flowStatus,
  writtenDefault,
} from "../../graphql/portal/standardFlows/standardFlows";
import { LoginIDType, NewAccounts, loginIDsUsedByFlow } from "./model";
import { NewAccountsSection, loginIDInlineIDs } from "./MethodsTab";
import listStyles from "../../graphql/portal/authflows/list/FlowList.module.css";
import styles from "./FlowsTab.module.css";

type Status = "standard" | "edited";

// The spec's order: what people meet first leads.
const defaultFlowTypes: FlowType[] = [
  "signup",
  "login",
  "signup_login",
  "account_recovery",
  "reauth",
  "promote",
];

// Names each type in Default flows, Other flows and Flow groups.
export const typeTitleIDs: Record<FlowType, string> = {
  signup: "SignUpAndLogInScreen.flows.type.signup",
  login: "SignUpAndLogInScreen.flows.type.login",
  signup_login: "SignUpAndLogInScreen.flows.type.signup_login",
  account_recovery: "SignUpAndLogInScreen.flows.type.account_recovery",
  reauth: "SignUpAndLogInScreen.flows.type.reauth",
  promote: "SignUpAndLogInScreen.flows.type.promote",
};

const usedForIDs: Record<FlowType, string> = {
  signup: "SignUpAndLogInScreen.flows.default.used-for.signup",
  login: "SignUpAndLogInScreen.flows.default.used-for.login",
  signup_login: "SignUpAndLogInScreen.flows.default.used-for.signup_login",
  account_recovery:
    "SignUpAndLogInScreen.flows.default.used-for.account_recovery",
  reauth: "SignUpAndLogInScreen.flows.default.used-for.reauth",
  promote: "SignUpAndLogInScreen.flows.default.used-for.promote",
};

const statusIDs: Record<Status, string> = {
  standard: "SignUpAndLogInScreen.flows.status.standard",
  edited: "SignUpAndLogInScreen.flows.status.edited",
};

// The flow types each New accounts choice blocks, or that the log-in page
// does not start with it.
const blockedTypes: Record<NewAccounts, FlowType[]> = {
  page: [],
  auto: [],
  admins: ["signup", "signup_login", "promote"],
};
const notStartedTypes: Record<NewAccounts, FlowType[]> = {
  page: ["signup_login"],
  auto: ["login"],
  admins: [],
};

export interface FlowsTabProps {
  appID: string;
  // Custom mode shows New accounts, Default flows and what adds flows.
  custom: boolean;
  // authgear.yaml as written, with the list's pending edits applied.
  config: PortalAPIAppConfig;
  effectiveConfig: PortalAPIAppConfig;
  newAccounts: NewAccounts;
  onNewAccountsChange: (value: NewAccounts) => void;
  // The server build for the page's options; null while it loads or after
  // it failed, when no status is shown.
  built: StandardFlows | null;
  // Use custom auth flows is pending: Save writes every default as built.
  allStandard: boolean;
  // The page has unsaved changes. New flow opens the flow editor, which
  // would leave them behind.
  unsaved: boolean;
  // The login IDs a flow may use: allowed in Login IDs and codes, or listed
  // on Methods in standard mode.
  allowedLoginIDs: LoginIDType[];
  onRunFlow: (action: FlowAction) => void;
  onRunGroup: (action: GroupAction) => void;
}

type WarningsOf = (type: FlowType, name: string) => string[];

// A flow that uses a login ID it may not: the server rejects it on save.
function useLoginIDWarnings(
  config: PortalAPIAppConfig,
  allowedLoginIDs: LoginIDType[],
  custom: boolean
): WarningsOf {
  const { renderToString } = useContext(Context);
  return useCallback(
    (type: FlowType, name: string) => {
      const flow = config.authentication_flow?.[flowListKey(type)]?.find(
        (f) => f.name === name
      );
      if (flow == null) {
        return [];
      }
      return loginIDsUsedByFlow(flow)
        .filter((t) => !allowedLoginIDs.includes(t))
        .map((t) =>
          renderToString(
            custom
              ? "SignUpAndLogInScreen.flows.not-allowed.custom"
              : "SignUpAndLogInScreen.flows.not-allowed.standard",
            { loginID: renderToString(loginIDInlineIDs[t]) }
          )
        );
    },
    [config, allowedLoginIDs, custom, renderToString]
  );
}

// A section's heading and hint, with an action on the right.
function SectionHeader(props: {
  titleID: string;
  hintID: string;
  action?: React.ReactNode;
}): React.ReactElement {
  const { titleID, hintID, action } = props;
  return (
    <div className={styles.sectionHeader}>
      <div className={styles.sectionHeaderText}>
        <Heading as="h2" size="4" className={styles.heading}>
          <FormattedMessage id={titleID} />
        </Heading>
        <Text as="p" size="2" color="gray" className={styles.hint}>
          <FormattedMessage id={hintID} />
        </Text>
      </div>
      {action}
    </div>
  );
}

export function FlowsTab(props: FlowsTabProps): React.ReactElement {
  const {
    appID,
    custom,
    config,
    effectiveConfig,
    newAccounts,
    onNewAccountsChange,
    built,
    allStandard,
    unsaved,
    allowedLoginIDs,
    onRunFlow,
    onRunGroup,
  } = props;
  const { renderToString } = useContext(Context);
  const [creating, setCreating] = useState<CreatableType | null>(null);
  const warningsOf = useLoginIDWarnings(config, allowedLoginIDs, custom);

  // What New flow's "start from current" copies: the default each type runs
  // now, the written one, else the build. A copy is custom, so no marker.
  const copyFrom = useMemo<AuthenticationFlowsConfig>(() => {
    const out: AuthenticationFlowsConfig = {};
    for (const type of flowTypes) {
      const flow =
        writtenDefault(config, type) ??
        (built != null ? builtFlowOf(built, type) : null);
      if (flow != null) {
        const { standard: _, ...copy } = flow;
        out[flowListKey(type)] = [copy];
      }
    }
    return out;
  }, [config, built]);

  const newFlowMenu = (
    <Tooltip
      content={renderToString("SignUpAndLogInScreen.flows.new.save-first")}
      disabled={!unsaved}
    >
      <span>
        <DropdownMenu.Root>
          <DropdownMenu.Trigger>
            <Button type="button" size="2" variant="soft" disabled={unsaved}>
              <FormattedMessage id="AuthFlowsScreen.new.button" />
              <ChevronDownIcon />
            </Button>
          </DropdownMenu.Trigger>
          <DropdownMenu.Content size="2" align="end">
            {CREATABLE_TYPES.map((type) => (
              // A type has nothing to start from until its default is known.
              <DropdownMenu.Item
                key={type}
                disabled={copyFrom[flowListKey(type)] == null}
                onSelect={() => setCreating(type)}
              >
                {renderToString(typeTitleIDs[type])}
              </DropdownMenu.Item>
            ))}
          </DropdownMenu.Content>
        </DropdownMenu.Root>
      </span>
    </Tooltip>
  );

  return (
    <div className={styles.tab}>
      {creating != null ? (
        <NewFlowDialog
          appID={appID}
          type={creating}
          open={true}
          onOpenChange={(o) => {
            if (!o) {
              setCreating(null);
            }
          }}
          flows={config.authentication_flow}
          generated={copyFrom}
          config={effectiveConfig}
        />
      ) : null}
      {custom ? (
        <>
          <NewAccountsSection
            value={newAccounts}
            onChange={onNewAccountsChange}
            flowsWording={true}
          />
          <DefaultFlowsSection
            appID={appID}
            config={config}
            newAccounts={newAccounts}
            built={built}
            allStandard={allStandard}
            warningsOf={warningsOf}
          />
        </>
      ) : (
        <Callout
          type="info"
          showCloseButton={false}
          text={
            <FormattedMessage
              id="SignUpAndLogInScreen.flows.legacy.notice"
              values={{
                // eslint-disable-next-line react/no-unstable-nested-components
                b: (chunks: React.ReactNode) => <strong>{chunks}</strong>,
              }}
            />
          }
        />
      )}
      <section className={styles.section}>
        <SectionHeader
          titleID="SignUpAndLogInScreen.flows.other.title"
          hintID="SignUpAndLogInScreen.flows.other.hint"
          action={custom ? newFlowMenu : null}
        />
        <FlowList
          appID={appID}
          config={config}
          generated={copyFrom}
          types={flowTypes}
          titleIDs={typeTitleIDs}
          canCreate={custom}
          emptyText={
            <FormattedMessage id="SignUpAndLogInScreen.flows.other.empty" />
          }
          onRun={onRunFlow}
          warningsOf={warningsOf}
        />
      </section>
      <section className={styles.section}>
        <SectionHeader
          titleID="SignUpAndLogInScreen.flows.groups.title"
          hintID="SignUpAndLogInScreen.flows.groups.hint"
        />
        <FlowGroupsSection
          appID={appID}
          config={config}
          // The hint above says what groups are.
          description={null}
          typeTitleIDs={typeTitleIDs}
          canCreate={custom}
          onRun={onRunGroup}
        />
      </section>
    </div>
  );
}

function DefaultFlowsSection(props: {
  appID: string;
  config: PortalAPIAppConfig;
  newAccounts: NewAccounts;
  built: StandardFlows | null;
  allStandard: boolean;
  warningsOf: WarningsOf;
}): React.ReactElement {
  const { appID, config, newAccounts, built, allStandard, warningsOf } = props;
  const { renderToString } = useContext(Context);

  // An unwritten type runs the generated flow, which is standard.
  const statusOf = (type: FlowType): Status | null => {
    const written = writtenDefault(config, type);
    if (allStandard || written == null) {
      return "standard";
    }
    return built != null ? flowStatus(written, builtFlowOf(built, type)) : null;
  };

  return (
    <section className={styles.section}>
      <SectionHeader
        titleID="SignUpAndLogInScreen.flows.default.title"
        hintID="SignUpAndLogInScreen.flows.default.hint"
      />
      <CardTable>
        <CardTable.Header>
          <CardTable.HeaderCell className={styles.colFlow}>
            {renderToString("SignUpAndLogInScreen.flows.column.flow")}
          </CardTable.HeaderCell>
          <CardTable.HeaderCell className={listStyles.colName}>
            {renderToString("SignUpAndLogInScreen.flows.column.used-for")}
          </CardTable.HeaderCell>
          <CardTable.HeaderCell className={styles.colStatus}>
            {renderToString("SignUpAndLogInScreen.flows.column.status")}
          </CardTable.HeaderCell>
        </CardTable.Header>
        {defaultFlowTypes.map((type) => {
          const status = statusOf(type);
          return (
            <CardTable.Row key={type}>
              <CardTable.Cell className={styles.colFlow}>
                <Link to={flowPath(appID, type, DEFAULT_FLOW_NAME)}>
                  {renderToString(typeTitleIDs[type])}
                </Link>
                {/* A pending switch rebuilds every default from the allowed
                    login IDs. */}
                {allStandard
                  ? null
                  : warningsOf(type, DEFAULT_FLOW_NAME).map((w) => (
                      <Text key={w} size="1" color="amber">
                        {w}
                      </Text>
                    ))}
              </CardTable.Cell>
              <CardTable.Cell className={listStyles.colName}>
                <Text size="2" color="gray">
                  {renderToString(usedForIDs[type])}
                </Text>
                {blockedTypes[newAccounts].includes(type) ? (
                  <Badge
                    size="1"
                    variant="warning"
                    text={renderToString(
                      "SignUpAndLogInScreen.flows.default.blocked"
                    )}
                  />
                ) : null}
                {notStartedTypes[newAccounts].includes(type) ? (
                  <Badge
                    size="1"
                    variant="neutral"
                    text={renderToString(
                      "SignUpAndLogInScreen.flows.default.not-started"
                    )}
                  />
                ) : null}
              </CardTable.Cell>
              <CardTable.Cell className={styles.colStatus}>
                {status != null ? (
                  <Badge
                    size="1"
                    variant={status === "edited" ? "info" : "neutral"}
                    text={renderToString(statusIDs[status])}
                  />
                ) : null}
              </CardTable.Cell>
            </CardTable.Row>
          );
        })}
      </CardTable>
    </section>
  );
}
