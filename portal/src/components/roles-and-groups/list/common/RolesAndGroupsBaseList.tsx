import React from "react";
import { Spinner, Text } from "@radix-ui/themes";
import styles from "./RolesAndGroupsBaseList.module.css";
import cn from "classnames";
import PaginationWidget, {
  PaginationItemType,
} from "../../../../PaginationWidget";
import { CardTable } from "../../../v2/CardTable/CardTable";

export interface RolesAndGroupsListColumn {
  key: string;
  name: string;
  fieldName?: string;
  minWidth?: number;
  maxWidth?: number;
  isResizable?: boolean;
}

interface PaginationProps {
  isSearch: boolean;
  offset: number;
  pageSize: number;
  totalCount?: number;
  onChangeOffset?: (offset: number) => void;
  itemType?: PaginationItemType;
}

interface RolesAndGroupsBaseListProps<T> {
  className?: string;
  loading?: boolean;
  pagination?: PaginationProps;

  onRenderItemColumn: (
    item: T,
    index?: number,
    column?: RolesAndGroupsListColumn
  ) => React.ReactNode;
  items: T[];
  columns: RolesAndGroupsListColumn[];
  emptyText: string;
  onItemClick?: (item: T) => void;
  // Stable per-item key. Falls back to the array index, which is only correct
  // while the whole page is replaced at once.
  getItemKey?: (item: T, index: number) => React.Key;
}

function RolesAndGroupsBaseList<T>(
  props: RolesAndGroupsBaseListProps<T>
): React.ReactElement {
  const {
    className,
    loading,
    pagination,
    onRenderItemColumn,
    items,
    columns,
    emptyText,
    onItemClick,
    getItemKey,
  } = props;

  const isEmpty = items.length === 0 && !loading;

  return isEmpty ? (
    <Text as="p" size="2" color="gray" className={styles.message}>
      {emptyText}
    </Text>
  ) : (
    <>
      {loading ? (
        <div className={cn(styles.loading, className)}>
          <Spinner />
        </div>
      ) : (
        <CardTable
          className={cn(styles.tableFrame, className)}
          layout="list"
          stickyHeader={true}
          compact={true}
          scrollResetKey={pagination?.offset}
        >
          <CardTable.Header>
            {columns.map((column) => (
              <CardTable.HeaderCell
                key={column.key}
                className={styles.cell}
                style={{
                  flex:
                    column.maxWidth != null
                      ? `0 1 ${column.maxWidth}px`
                      : "1 1 0",
                  minWidth: column.minWidth ?? 120,
                }}
              >
                {column.name}
              </CardTable.HeaderCell>
            ))}
          </CardTable.Header>
          {items.map((item, index) => (
            <CardTable.Row
              key={getItemKey?.(item, index) ?? index}
              clickable={onItemClick != null}
              onClick={
                onItemClick != null ? () => onItemClick(item) : undefined
              }
            >
              {columns.map((column) => (
                <CardTable.Cell
                  key={column.key}
                  className={styles.cell}
                  style={{
                    flex:
                      column.maxWidth != null
                        ? `0 1 ${column.maxWidth}px`
                        : "1 1 0",
                    minWidth: column.minWidth ?? 120,
                  }}
                >
                  {onRenderItemColumn(item, index, column)}
                </CardTable.Cell>
              ))}
            </CardTable.Row>
          ))}
        </CardTable>
      )}
      {pagination != null && !pagination.isSearch ? (
        <PaginationWidget className={styles.pagination} {...pagination} />
      ) : null}
    </>
  );
}

export default RolesAndGroupsBaseList;
