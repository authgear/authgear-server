import React, { useContext, useCallback, useMemo, useState } from "react";
import cn from "classnames";
import { Cross2Icon } from "@radix-ui/react-icons";
import { Checkbox, Text } from "@radix-ui/themes";
import { Context, FormattedMessage } from "../../intl";
import styles from "./EditApplicationScopesList.module.css";
import { TextField, TextFieldIcon } from "../v2/TextField/TextField";
import { CardTable } from "../v2/CardTable/CardTable";

export interface EditApplicationScopesListItem {
  scope: string;
  description?: string | null;
  isAssigned: boolean;
}

interface EditApplicationScopesListProps {
  className?: string;
  scopes: EditApplicationScopesListItem[];
  /** Reserve space at the bottom of the scroll area so the floating
   * SaveFunctionBar does not cover the last rows. */
  bottomInset?: boolean;
  onToggleAssignedScopes: (
    items: EditApplicationScopesListItem[],
    isAssigned: boolean
  ) => void;
}

export const EditApplicationScopesList: React.VFC<EditApplicationScopesListProps> =
  function EditApplicationScopesList(props: EditApplicationScopesListProps) {
    const { className, scopes, bottomInset, onToggleAssignedScopes } = props;
    const { renderToString } = useContext(Context);
    const [searchKeyword, setSearchKeyword] = useState("");

    const handleSearchChange = useCallback(
      (e: React.ChangeEvent<HTMLInputElement>) => {
        setSearchKeyword(e.target.value);
      },
      []
    );

    const onClearSearchKeyword = useCallback(() => {
      setSearchKeyword("");
    }, []);

    const filteredScopes = useMemo(() => {
      if (!searchKeyword) {
        return scopes;
      }
      const lowerCaseSearchKeyword = searchKeyword.toLowerCase();
      return scopes.filter((item) =>
        item.scope.toLowerCase().includes(lowerCaseSearchKeyword)
      );
    }, [scopes, searchKeyword]);

    const handleToggleAllScopes = useCallback(() => {
      onToggleAssignedScopes(filteredScopes, true);
    }, [filteredScopes, onToggleAssignedScopes]);

    const handleToggleNoneScopes = useCallback(() => {
      onToggleAssignedScopes(filteredScopes, false);
    }, [filteredScopes, onToggleAssignedScopes]);

    return (
      <div className={cn(className, styles.listRoot)}>
        <div className={styles.toolbar}>
          <div className={styles.searchField}>
            <TextField
              size="2"
              type="search"
              placeholder={renderToString("search")}
              value={searchKeyword}
              iconStart={TextFieldIcon.MagnifyingGlass}
              onChange={handleSearchChange}
              suffixPlain={true}
              suffix={
                searchKeyword !== "" ? (
                  <button
                    type="button"
                    className={styles.searchClearButton}
                    aria-label={renderToString(
                      "APIResourcesScreen.clear-search"
                    )}
                    onClick={onClearSearchKeyword}
                  >
                    <Cross2Icon className={styles.searchClearIcon} />
                  </button>
                ) : undefined
              }
            />
          </div>
          <div className={styles.selectActions}>
            <Text size="2">
              <FormattedMessage id="EditApplicationScopesList.select" />
            </Text>
            <button
              type="button"
              className={styles.textAction}
              onClick={handleToggleAllScopes}
            >
              <FormattedMessage id="EditApplicationScopesList.buttons.all" />
            </button>
            <span className={styles.selectDivider} />
            <button
              type="button"
              className={styles.textAction}
              onClick={handleToggleNoneScopes}
            >
              <FormattedMessage id="EditApplicationScopesList.buttons.none" />
            </button>
          </div>
        </div>
        <CardTable
          layout="list"
          maxHeight={
            bottomInset
              ? "max(240px, calc(100vh - 320px))"
              : "max(240px, calc(100vh - 240px))"
          }
          stickyHeader={true}
          compact={true}
        >
          <CardTable.Header>
            <CardTable.HeaderCell className={styles.tableHeaderCellScope}>
              <FormattedMessage id="EditApplicationScopesList.columns.scope" />
            </CardTable.HeaderCell>
            <CardTable.HeaderCell className={styles.tableHeaderCellDescription}>
              <FormattedMessage id="EditApplicationScopesList.columns.description" />
            </CardTable.HeaderCell>
          </CardTable.Header>
          {filteredScopes.map((item) => (
            <CardTable.Row
              key={item.scope}
              clickable={true}
              onClick={(e) => {
                // The label toggles the checkbox itself.
                if ((e.target as HTMLElement).closest("label") != null) {
                  return;
                }
                onToggleAssignedScopes([item], !item.isAssigned);
              }}
            >
              <CardTable.Cell className={styles.tableCellScope}>
                <label className="flex items-center gap-2 cursor-pointer">
                  <Checkbox
                    checked={item.isAssigned}
                    onCheckedChange={(checked) => {
                      if (checked === "indeterminate") {
                        return;
                      }
                      onToggleAssignedScopes([item], checked);
                    }}
                  />
                  <Text size="2">{item.scope}</Text>
                </label>
              </CardTable.Cell>
              <CardTable.Cell className={styles.tableCellDescription}>
                <Text size="2" color="gray" className={styles.description}>
                  {item.description}
                </Text>
              </CardTable.Cell>
            </CardTable.Row>
          ))}
          {filteredScopes.length === 0 ? (
            <CardTable.Row>
              <CardTable.Cell>
                <Text as="p" size="2" color="gray" className={styles.empty}>
                  <FormattedMessage id="EditApplicationScopesList.empty" />
                </Text>
              </CardTable.Cell>
            </CardTable.Row>
          ) : null}
        </CardTable>
      </div>
    );
  };
