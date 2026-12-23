import React, { useContext, useMemo, useCallback } from "react";
import cn from "classnames";
import {
  CaretSortIcon,
  CaretUpIcon,
  CaretDownIcon,
  ChevronRightIcon,
} from "@radix-ui/react-icons";
import { Text } from "@radix-ui/themes";
import { Context, FormattedMessage } from "../../intl";
import Link from "../../Link";
import PaginationWidget from "../../PaginationWidget";
import { CardTable } from "../../components/v2/CardTable/CardTable";
import {
  AuditLogListFragment,
  AuditLogEdgesNodeFragment,
} from "./query/auditLogListQuery.generated";
import { SortDirection } from "./globalTypes.generated";
import { formatDatetime } from "../../util/formatDatetime";
import { extractRawID } from "../../util/graphql";
import { useDebounced } from "../../hook/useDebounced";
import {
  AuditLogActor,
  AuditLogActorLabel,
  getActorFromAuditLogData,
} from "../../components/audit-log/AuditLogActorLabel";

import styles from "./AuditLogList.module.css";
import { useNavigate, useParams } from "react-router-dom";

const PLACEHOLDER = "-";
const SHIMMER_ROW_COUNT = 5;

export interface AuditLogListProps {
  className?: string;
  // Whether to show who performed the activity, apart from the user it was about.
  showActor: boolean;
  loading: boolean;
  auditLogs: AuditLogListFragment | null;
  searchParams: string;
  offset: number;
  pageSize: number;
  totalCount?: number;
  onChangeOffset?: (offset: number) => void;
  onToggleSortDirection?: () => void;
  sortDirection?: SortDirection;
}

interface AuditLogListItem {
  id: string;
  activityType: string;
  createdAt: string;
  userID: string | null;
  userPrimary: string;
  userSecondary: string | null;
  userDeleted: boolean;
  actor: AuditLogActor | null;
}

function getUserDisplayFromAuditLog(node: AuditLogEdgesNodeFragment): {
  primary: string;
  secondary: string | null;
  deleted: boolean;
} {
  const user = node.user;
  if (user != null) {
    const name = user.formattedName?.trim() || null;
    const rawID = extractRawID(user.id);
    const primary = name ?? user.endUserAccountID ?? rawID;
    return {
      primary,
      secondary: primary === rawID ? null : rawID,
      deleted: false,
    };
  }

  // No linked user record; fall back to the raw id from the event payload.
  const rawUserID = node.data?.payload?.user?.id;
  if (rawUserID != null) {
    return {
      primary: rawUserID,
      secondary: null,
      deleted: true,
    };
  }

  return { primary: PLACEHOLDER, secondary: null, deleted: false };
}

function UserCellContent(props: {
  primary: string;
  secondary: string | null;
  deleted: boolean;
}): React.ReactElement {
  const { primary, secondary, deleted } = props;
  return (
    <div className={styles.userCell}>
      <div className={styles.userPrimaryLine}>
        <Text
          size="2"
          className={cn(styles.cellText, !deleted && styles.userPrimary)}
          title={primary}
        >
          {primary}
        </Text>
        {deleted ? (
          <Text size="2" color="gray" className={styles.userDeleted}>
            <FormattedMessage id="AuditLogEntryScreen.field.user-id.deleted" />
          </Text>
        ) : null}
      </div>
      {secondary != null ? (
        <Text
          size="1"
          color="gray"
          className={cn(styles.cellText, styles.userSecondary)}
        >
          {secondary}
        </Text>
      ) : null}
    </div>
  );
}

const AuditLogList: React.VFC<AuditLogListProps> = function AuditLogList(
  props
) {
  const {
    className,
    showActor,
    loading: rawLoading,
    offset,
    pageSize,
    totalCount,
    onChangeOffset,
    onToggleSortDirection,
    sortDirection,
  } = props;
  const edges = props.auditLogs?.edges;
  const searchParams = props.searchParams;

  const { appID } = useParams() as { appID: string };
  const navigate = useNavigate();

  const [loading] = useDebounced(rawLoading, 500);

  const { renderToString, locale } = useContext(Context);

  const items: AuditLogListItem[] = useMemo(() => {
    const items: AuditLogListItem[] = [];
    if (edges != null) {
      for (const edge of edges) {
        const node = edge?.node;
        if (node != null) {
          const userID = node.user?.id ?? null;
          const userDisplay = getUserDisplayFromAuditLog(node);
          items.push({
            id: node.id,
            userID,
            userPrimary: userDisplay.primary,
            userSecondary: userDisplay.secondary,
            userDeleted: userDisplay.deleted,
            actor: getActorFromAuditLogData(node.data),
            createdAt: formatDatetime(locale, node.createdAt)!,
            activityType: renderToString(
              "AuditLogActivityType." + node.activityType
            ),
          });
        }
      }
    }
    return items;
  }, [edges, locale, renderToString]);

  const onClickSortHeader = useCallback(
    (e: React.MouseEvent) => {
      e.preventDefault();
      onToggleSortDirection?.();
      onChangeOffset?.(0);
    },
    [onToggleSortDirection, onChangeOffset]
  );

  const isEmpty = !loading && items.length === 0;

  const SortIcon =
    sortDirection === SortDirection.Asc
      ? CaretUpIcon
      : sortDirection === SortDirection.Desc
      ? CaretDownIcon
      : CaretSortIcon;

  return (
    <div className={cn(styles.root, className)}>
      <CardTable
        className={cn(styles.tableFrame, showActor && styles.tableWithActor)}
        layout="list"
        stickyHeader={true}
        stickyFirstColumn={true}
        compact={true}
        scrollResetKey={offset}
      >
        <CardTable.Header>
          {showActor ? (
            <CardTable.HeaderCell className={styles.headerCellActor}>
              <FormattedMessage id="AuditLogList.column.actor" />
            </CardTable.HeaderCell>
          ) : (
            <CardTable.HeaderCell className={styles.headerCellUser}>
              <FormattedMessage id="AuditLogList.column.user-id" />
            </CardTable.HeaderCell>
          )}
          <CardTable.HeaderCell className={styles.headerCellActivityType}>
            <FormattedMessage id="AuditLogList.column.activity-type" />
          </CardTable.HeaderCell>
          {showActor ? (
            <CardTable.HeaderCell className={styles.headerCellUser}>
              <FormattedMessage id="AuditLogList.column.target-user" />
            </CardTable.HeaderCell>
          ) : null}
          <CardTable.HeaderCell className={styles.headerCellCreatedAt}>
            <button
              className={styles.sortButton}
              onClick={onClickSortHeader}
              type="button"
            >
              <FormattedMessage id="AuditLogList.column.created-at" />
              <SortIcon className={styles.sortIcon} />
            </button>
          </CardTable.HeaderCell>
          <CardTable.HeaderCell
            className={styles.headerCellChevron}
            aria-hidden={true}
          />
        </CardTable.Header>

        {/* Shimmer rows while loading */}
        {loading
          ? Array.from({ length: SHIMMER_ROW_COUNT }).map((_, i) => (
              <CardTable.Row key={i} className={styles.shimmerRow}>
                <div
                  className={cn(
                    styles.shimmerCell,
                    showActor ? styles.shimmerActor : styles.shimmerUser
                  )}
                />
                <div
                  className={cn(styles.shimmerCell, styles.shimmerActivityType)}
                />
                {showActor ? (
                  <div className={cn(styles.shimmerCell, styles.shimmerUser)} />
                ) : null}
                <div
                  className={cn(styles.shimmerCell, styles.shimmerCreatedAt)}
                />
                <div
                  className={cn(styles.shimmerCell, styles.shimmerChevron)}
                />
              </CardTable.Row>
            ))
          : items.map((item) => {
              const detailHref = `/project/${appID}/audit-log/${item.id}/details`;
              const detailState: any = { searchParams };
              const userHref =
                item.userID != null
                  ? `/project/${appID}/user-management/users/${item.userID}/details#logs`
                  : null;

              const userCell = (
                <CardTable.Cell className={styles.cellUser}>
                  {userHref != null ? (
                    <Link className={styles.cellUserLink} to={userHref}>
                      <UserCellContent
                        primary={item.userPrimary}
                        secondary={item.userSecondary}
                        deleted={item.userDeleted}
                      />
                    </Link>
                  ) : (
                    <UserCellContent
                      primary={item.userPrimary}
                      secondary={item.userSecondary}
                      deleted={item.userDeleted}
                    />
                  )}
                </CardTable.Cell>
              );

              return (
                <CardTable.Row
                  key={item.id}
                  clickable={true}
                  className={styles.tableRow}
                  onClick={(e) => {
                    // The row's own links handle their clicks.
                    if ((e.target as HTMLElement).closest("a") != null) {
                      return;
                    }
                    navigate(detailHref, { state: detailState });
                  }}
                >
                  {showActor ? (
                    <CardTable.Cell className={styles.cellActor}>
                      <AuditLogActorLabel
                        appID={appID}
                        actor={item.actor}
                        emailClassName={styles.userPrimary}
                      />
                    </CardTable.Cell>
                  ) : (
                    userCell
                  )}
                  <CardTable.Cell className={styles.cellActivityType}>
                    <Link
                      className={styles.activityTypeLink}
                      to={detailHref}
                      state={detailState}
                    >
                      <Text size="2">{item.activityType}</Text>
                    </Link>
                  </CardTable.Cell>
                  {showActor ? userCell : null}
                  <CardTable.Cell className={styles.cellCreatedAt}>
                    <Text size="2" className={styles.cellText}>
                      {item.createdAt}
                    </Text>
                  </CardTable.Cell>
                  <CardTable.Cell className={styles.cellChevron}>
                    <Link to={detailHref} state={detailState}>
                      <ChevronRightIcon
                        className={styles.chevronIcon}
                        width="1rem"
                        height="1rem"
                      />
                    </Link>
                  </CardTable.Cell>
                </CardTable.Row>
              );
            })}

        {/* Empty state row inside the table */}
        {isEmpty ? (
          <CardTable.Row className={styles.emptyRow}>
            <Text size="2" className={styles.emptyText}>
              <FormattedMessage id="AuditLogList.empty" />
            </Text>
          </CardTable.Row>
        ) : null}
      </CardTable>

      <PaginationWidget
        className={cn(styles.pagination, isEmpty && styles.paginationHidden)}
        offset={offset}
        pageSize={pageSize}
        totalCount={totalCount}
        onChangeOffset={onChangeOffset}
        itemType="logs"
      />
    </div>
  );
};

export default AuditLogList;
