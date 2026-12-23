import React, { useContext, useMemo } from "react";
import cn from "classnames";
import { Text } from "@radix-ui/themes";
import { Context, FormattedMessage } from "../../intl";
import PaginationWidget, { PaginationProps } from "../../PaginationWidget";
import styles from "./ApplicationResourcesList.module.css";
import { useAppContext } from "../../context/AppContext";
import { Toggle } from "../v2/Toggle/Toggle";
import { CardTable } from "../v2/CardTable/CardTable";
import Link from "../../Link";

export interface ApplicationResourceListItem {
  id: string;
  name?: string | null;
  resourceURI: string;
  isAuthorized: boolean;
}

interface ApplicationResourcesListProps {
  className?: string;
  resources: ApplicationResourceListItem[];
  loading: boolean;
  pagination: PaginationProps;
  onToggleAuthorization: (
    item: ApplicationResourceListItem,
    isAuthorized: boolean
  ) => void;
  disabledToggleClientIDs?: string[];
  onManageScopes?: (item: ApplicationResourceListItem) => void;
  /** When true, an empty result means "no match" rather than "no resources
   * exist yet", and the empty state must not suggest creating one. */
  isSearchActive?: boolean;
}

export const ApplicationResourcesList: React.FC<ApplicationResourcesListProps> =
  function ApplicationResourcesList(props) {
    const {
      className,
      resources,
      loading,
      pagination,
      onToggleAuthorization,
      onManageScopes,
      disabledToggleClientIDs,
      isSearchActive = false,
    } = props;
    const { appNodeID } = useAppContext();
    const { renderToString } = useContext(Context);

    const disabledSet = useMemo(() => {
      return new Set(disabledToggleClientIDs ?? []);
    }, [disabledToggleClientIDs]);

    const isEmpty = !loading && resources.length === 0;

    return (
      <div className={cn(className, styles.listRoot)}>
        {!isEmpty ? (
          <>
            <CardTable
              layout="list"
              maxHeight="max(280px, calc(100vh - 320px))"
              stickyHeader={true}
              compact={true}
              scrollResetKey={pagination.offset}
            >
              <CardTable.Header>
                <CardTable.HeaderCell
                  className={styles.tableHeaderCellResources}
                >
                  <FormattedMessage id="ApplicationResourcesList.columns.resources" />
                </CardTable.HeaderCell>
                <CardTable.HeaderCell
                  className={styles.tableHeaderCellAuthorized}
                >
                  <FormattedMessage id="ApplicationResourcesList.columns.authorized" />
                </CardTable.HeaderCell>
                {onManageScopes ? (
                  <CardTable.HeaderCell
                    className={styles.tableHeaderCellActions}
                  />
                ) : null}
              </CardTable.Header>
              {resources.map((item) => {
                const toggleDisabled = disabledSet.has(item.id);
                return (
                  <CardTable.Row key={item.id}>
                    <CardTable.Cell className={styles.tableCellResources}>
                      <Text size="2" className={styles.resourceName}>
                        {item.name || item.resourceURI}
                      </Text>
                    </CardTable.Cell>
                    <CardTable.Cell className={styles.tableCellAuthorized}>
                      <Toggle
                        checked={item.isAuthorized}
                        disabled={toggleDisabled}
                        onCheckedChange={(checked) => {
                          onToggleAuthorization(item, checked);
                        }}
                      />
                    </CardTable.Cell>
                    {onManageScopes ? (
                      <CardTable.Cell className={styles.tableCellActions}>
                        {item.isAuthorized ? (
                          <button
                            type="button"
                            className={styles.manageScopesButton}
                            onClick={() => onManageScopes(item)}
                          >
                            {renderToString(
                              "ApplicationResourcesList.columns.manageScopes"
                            )}
                          </button>
                        ) : null}
                      </CardTable.Cell>
                    ) : null}
                  </CardTable.Row>
                );
              })}
            </CardTable>
            <PaginationWidget
              className={styles.paginator}
              itemLabel="resources"
              {...pagination}
            />
          </>
        ) : null}

        {isEmpty ? (
          <Text as="p" size="2" color="gray" className={styles.empty}>
            {isSearchActive ? (
              <FormattedMessage id="ApplicationResourcesList.empty-search" />
            ) : (
              <FormattedMessage
                id="ApplicationResourcesList.empty"
                values={{
                  // eslint-disable-next-line react/no-unstable-nested-components
                  ReactRouterLink: (chunks: React.ReactNode) => (
                    <Link to={`/project/${appNodeID}/api-resources`}>
                      {chunks}
                    </Link>
                  ),
                }}
              />
            )}
          </Text>
        ) : null}
      </div>
    );
  };
