import React, { useCallback, useContext, useMemo, useState } from "react";
import { DropdownMenu, IconButton, Text } from "@radix-ui/themes";
import { DotsHorizontalIcon } from "@radix-ui/react-icons";
import { useNavigate } from "react-router-dom";
import Link from "../../../../Link";
import { Context, FormattedMessage } from "../../../../intl";
import { CardTable } from "../../../../components/v2/CardTable/CardTable";
import { ConfirmationDialog } from "../../../../components/v2/ConfirmationDialog/ConfirmationDialog";
import { Tooltip } from "../../../../components/v2/Tooltip/Tooltip";
import {
  AuthenticationFlowsConfig,
  PortalAPIAppConfig,
} from "../../../../types";
import { FlowType, flowPath, resolveFlow } from "../model";
import { flowDisplayName } from "../labels";
import { FlowRow, rowsOf } from "./rows";
import {
  FlowAction,
  deleteBlockers,
  duplicateFlow,
  nameError,
} from "./actions";
import { FlowNameDialog } from "./FlowNameDialog";
import { flowUses, onlyAllowedBy, renameNotice } from "./usage";
import styles from "./FlowList.module.css";

type Pending = {
  kind: "rename" | "duplicate" | "delete";
  row: FlowRow;
} | null;

export interface FlowListProps {
  appID: string;
  // authgear.yaml as written, with the caller's pending edits applied.
  config: PortalAPIAppConfig | null;
  // The default flow each type runs when authgear.yaml has none.
  generated: AuthenticationFlowsConfig;
  // The types listed, in this order, named by titleIDs. One table lists the
  // flows not named default, with their type and the flow groups that use
  // them.
  types: readonly FlowType[];
  titleIDs: Record<FlowType, string>;
  // Offers what adds a flow: Duplicate.
  canCreate: boolean;
  // Shown in place of an empty table.
  emptyText?: React.ReactNode;
  // A rename, duplicate or delete the user confirmed.
  onRun: (action: FlowAction) => void;
  // What is wrong with a flow, shown under its name.
  warningsOf?: (type: FlowType, name: string) => string[];
}

export function FlowList({
  appID,
  config,
  generated,
  types,
  titleIDs,
  canCreate,
  emptyText,
  onRun,
  warningsOf,
}: FlowListProps): React.ReactElement {
  const { renderToString } = useContext(Context);
  const navigate = useNavigate();
  const flows = config?.authentication_flow;
  // The table lists only the flows not named default.
  const otherRows = useMemo(
    () =>
      types.flatMap((type) =>
        rowsOf(flows, generated, type).filter((r) => !r.isDefault)
      ),
    [types, flows, generated]
  );
  const [pending, setPending] = useState<Pending>(null);
  const close = useCallback(() => setPending(null), []);
  const run = useCallback(
    (action: FlowAction) => {
      setPending(null);
      onRun(action);
    },
    [onRun]
  );

  // What names the flow: hand-offs from signup_login flows, flow groups,
  // and applications that allow it. Deleting it would leave them pointing
  // at nothing, which the server refuses.
  const usesOf = (row: FlowRow) => {
    const uses = config != null ? flowUses(config, row.type, row.name) : [];
    return {
      handoffs: deleteBlockers(flows, row.type, row.name),
      groups: uses.filter((u) => u.kind === "group").map((u) => u.name),
      apps: uses.filter((u) => u.kind === "application").map((u) => u.name),
    };
  };
  // A hand-off has no safe stand-in, so it blocks deleting; groups and
  // applications are cleaned up by the delete itself, except an application
  // that allows nothing else: emptied, its allowlist would allow every flow.
  const deleteBlockedReason = (row: FlowRow): string | null => {
    const { handoffs } = usesOf(row);
    if (handoffs.length > 0) {
      return renderToString("AuthFlowsScreen.list.delete.blocked", {
        names: handoffs.join(", "),
      });
    }
    const onlyApps =
      config != null ? onlyAllowedBy(config, row.type, row.name) : [];
    return onlyApps.length > 0
      ? renderToString("AuthFlowsScreen.list.delete.blocked.only-allowed", {
          names: onlyApps.join(", "),
        })
      : null;
  };
  // What deleting changes elsewhere, for the confirmation.
  const deleteEffects = (row: FlowRow): string => {
    const { groups, apps } = usesOf(row);
    return [
      groups.length > 0
        ? renderToString("AuthFlowsScreen.list.delete.effect.groups", {
            names: groups.join(", "),
          })
        : null,
      apps.length > 0
        ? renderToString("AuthFlowsScreen.list.delete.effect.applications", {
            names: apps.join(", "),
          })
        : null,
    ]
      .filter((t): t is string => t != null)
      .join(" ");
  };
  const duplicate = (row: FlowRow, newName: string, displayName: string) => {
    // A generated row duplicates the generated flow.
    const flow = resolveFlow(flows, generated, row.type, row.name)?.flow;
    if (flow != null) {
      run({
        kind: "add",
        type: row.type,
        flow: duplicateFlow(flow, newName, displayName),
      });
    }
  };
  const rowLabel = (row: FlowRow) =>
    flowDisplayName(row.name, renderToString, row.displayName);
  const rowMenu = (row: FlowRow) => (
    <RowMenu
      row={row}
      canDuplicate={canCreate}
      deleteBlockedReason={deleteBlockedReason(row)}
      onOpen={() => {
        navigate(flowPath(appID, row.type, row.name));
      }}
      onAction={(kind) => setPending({ kind, row })}
    />
  );

  return (
    <>
      {otherRows.length > 0 ? (
        <CardTable>
          <CardTable.Header>
            <CardTable.HeaderCell className={styles.colName}>
              {renderToString("SignUpAndLogInScreen.flows.column.flow")}
            </CardTable.HeaderCell>
            <CardTable.HeaderCell className={styles.colType}>
              {renderToString("SignUpAndLogInScreen.flows.column.type")}
            </CardTable.HeaderCell>
            <CardTable.HeaderCell className={styles.colUsedBy}>
              {renderToString("SignUpAndLogInScreen.flows.column.used-by")}
            </CardTable.HeaderCell>
            <CardTable.HeaderCell className={styles.colActions} />
          </CardTable.Header>
          {otherRows.map((row) => {
            const { groups } = usesOf(row);
            return (
              <CardTable.Row key={`${row.type}/${row.name}`}>
                <CardTable.Cell className={styles.colName}>
                  <Link to={flowPath(appID, row.type, row.name)}>
                    {rowLabel(row)}
                  </Link>
                  {/* The name the config and API use, when the label
                        differs. */}
                  {rowLabel(row) !== row.name ? (
                    <Text size="1" color="gray">
                      <code>{row.name}</code>
                    </Text>
                  ) : null}
                  {(warningsOf?.(row.type, row.name) ?? []).map((w) => (
                    <Text key={w} size="1" color="amber">
                      {w}
                    </Text>
                  ))}
                </CardTable.Cell>
                <CardTable.Cell className={styles.colType}>
                  <Text size="2">{renderToString(titleIDs[row.type])}</Text>
                </CardTable.Cell>
                <CardTable.Cell className={styles.colUsedBy}>
                  <Text size="2" color="gray">
                    {groups.length > 0
                      ? groups.join(", ")
                      : renderToString(
                          "SignUpAndLogInScreen.flows.used-by.none"
                        )}
                  </Text>
                </CardTable.Cell>
                <CardTable.Cell className={styles.colActions}>
                  {rowMenu(row)}
                </CardTable.Cell>
              </CardTable.Row>
            );
          })}
        </CardTable>
      ) : (
        <Text as="p" size="2" color="gray">
          {emptyText}
        </Text>
      )}
      {pending?.kind === "rename" || pending?.kind === "duplicate" ? (
        <FlowNameDialog
          open={true}
          title={renderToString(
            pending.kind === "rename"
              ? "AuthFlowsScreen.list.rename.title"
              : "AuthFlowsScreen.list.duplicate.title",
            { name: rowLabel(pending.row) }
          )}
          confirmText={renderToString(
            pending.kind === "rename"
              ? "AuthFlowsScreen.list.rename"
              : "AuthFlowsScreen.list.duplicate"
          )}
          initialName={
            pending.kind === "rename"
              ? pending.row.name
              : `${pending.row.name}_copy`
          }
          initialDisplayName={
            pending.kind === "rename"
              ? pending.row.displayName ?? ""
              : renderToString("AuthFlowsScreen.list.duplicate.display-name", {
                  name: rowLabel(pending.row),
                })
          }
          // Renaming may keep the name and change only the display name.
          validate={(n) =>
            pending.kind === "rename" && n === pending.row.name
              ? null
              : nameError(flows, pending.row.type, n)
          }
          notice={
            pending.kind === "rename"
              ? renameNotice(
                  renderToString,
                  config,
                  pending.row.type,
                  pending.row.name
                )
              : null
          }
          onSubmit={(newName, displayName) => {
            const { row } = pending;
            if (pending.kind === "rename") {
              run({
                kind: "rename",
                type: row.type,
                name: row.name,
                newName,
                displayName,
              });
            } else {
              duplicate(row, newName, displayName);
            }
          }}
          onCancel={close}
        />
      ) : null}
      <ConfirmationDialog
        open={pending?.kind === "delete"}
        onOpenChange={(o) => {
          if (!o) {
            close();
          }
        }}
        title={
          <FormattedMessage
            id="AuthFlowsScreen.list.delete.title"
            values={{
              name: pending != null ? rowLabel(pending.row) : "",
            }}
          />
        }
        description={
          <>
            <FormattedMessage id="AuthFlowsScreen.list.delete.description" />
            {pending != null ? ` ${deleteEffects(pending.row)}` : null}
          </>
        }
        confirmText={<FormattedMessage id="AuthFlowsScreen.list.delete" />}
        cancelText={<FormattedMessage id="AuthFlowsScreen.edit.cancel" />}
        onConfirm={() => {
          if (pending != null) {
            run({
              kind: "delete",
              type: pending.row.type,
              name: pending.row.name,
            });
          }
        }}
        onCancel={close}
      />
    </>
  );
}

// The menu of a flow not named default: those are always written.
function RowMenu({
  row,
  canDuplicate,
  deleteBlockedReason,
  onOpen,
  onAction,
}: {
  row: FlowRow;
  // Duplicating adds a flow, which standard mode does not offer.
  canDuplicate: boolean;
  // Why the flow cannot be deleted, as rendered text; null when it can.
  deleteBlockedReason: string | null;
  onOpen: () => void;
  onAction: (kind: "rename" | "duplicate" | "delete") => void;
}): React.ReactElement {
  const { renderToString } = useContext(Context);
  const blocked = deleteBlockedReason != null;
  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger>
        <IconButton
          variant="ghost"
          color="gray"
          aria-label={renderToString("AuthFlowsScreen.list.actions", {
            name: row.name,
          })}
        >
          <DotsHorizontalIcon />
        </IconButton>
      </DropdownMenu.Trigger>
      <DropdownMenu.Content size="1">
        <DropdownMenu.Item onSelect={onOpen}>
          {renderToString("AuthFlowsScreen.list.open")}
        </DropdownMenu.Item>
        <DropdownMenu.Item onSelect={() => onAction("rename")}>
          {renderToString("AuthFlowsScreen.list.rename")}
        </DropdownMenu.Item>
        {canDuplicate ? (
          <DropdownMenu.Item onSelect={() => onAction("duplicate")}>
            {renderToString("AuthFlowsScreen.list.duplicate")}
          </DropdownMenu.Item>
        ) : null}
        <DropdownMenu.Separator />
        <Tooltip content={deleteBlockedReason} disabled={!blocked}>
          <span>
            <DropdownMenu.Item
              color="red"
              disabled={blocked}
              onSelect={() => onAction("delete")}
            >
              {renderToString("AuthFlowsScreen.list.delete")}
            </DropdownMenu.Item>
          </span>
        </Tooltip>
      </DropdownMenu.Content>
    </DropdownMenu.Root>
  );
}
