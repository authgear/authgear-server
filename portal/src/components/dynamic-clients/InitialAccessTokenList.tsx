import React, { useContext, useMemo } from "react";
import { Text } from "@radix-ui/themes";
import { Context as MessageContext, FormattedMessage } from "../../intl";
import { SecondaryButton } from "../v2/Button/SecondaryButton/SecondaryButton";
import { CardTable } from "../v2/CardTable/CardTable";
import { InitialAccessTokenType } from "../../graphql/adminapi/globalTypes.generated";
import { formatDatetime } from "../../util/formatDatetime";
import { ClientKindBadge } from "./ClientKindBadge";
import styles from "./InitialAccessTokenList.module.css";

export interface InitialAccessTokenListItem {
  id: string;
  createdAt: string;
  expiresAt: string;
  type: InitialAccessTokenType;
}

export interface InitialAccessTokenListProps {
  tokens: InitialAccessTokenListItem[];
  onRevoke: (token: InitialAccessTokenListItem) => void;
}

export function InitialAccessTokenList({
  tokens,
  onRevoke,
}: InitialAccessTokenListProps): React.ReactElement {
  const { locale } = useContext(MessageContext);

  const rows = useMemo(
    () =>
      tokens.map((token) => ({
        token,
        createdAt: formatDatetime(locale, token.createdAt) ?? "",
        expiresAt: formatDatetime(locale, token.expiresAt) ?? "",
      })),
    [locale, tokens]
  );

  if (tokens.length === 0) {
    return (
      <Text as="p" size="2" color="gray">
        <FormattedMessage id="InitialAccessTokenList.empty" />
      </Text>
    );
  }

  return (
    <CardTable
      layout="embedded"
      maxHeight="295px"
      stickyHeader={true}
      compact={true}
    >
      <CardTable.Header>
        <CardTable.HeaderCell className={styles.colType}>
          <FormattedMessage id="InitialAccessTokenList.column.type" />
        </CardTable.HeaderCell>
        <CardTable.HeaderCell className={styles.colDate}>
          <FormattedMessage id="InitialAccessTokenList.column.created-at" />
        </CardTable.HeaderCell>
        <CardTable.HeaderCell className={styles.colDate}>
          <FormattedMessage id="InitialAccessTokenList.column.expires-at" />
        </CardTable.HeaderCell>
        <CardTable.HeaderCell className={styles.colAction} aria-hidden={true} />
      </CardTable.Header>
      {rows.map(({ token, createdAt, expiresAt }) => (
        <CardTable.Row key={token.id}>
          <CardTable.Cell className={styles.colType}>
            <ClientKindBadge
              firstParty={token.type === InitialAccessTokenType.FirstParty}
            />
          </CardTable.Cell>
          <CardTable.Cell className={styles.colDate}>
            <Text size="2" className="truncate">
              {createdAt}
            </Text>
          </CardTable.Cell>
          <CardTable.Cell className={styles.colDate}>
            <Text size="2" className="truncate">
              {expiresAt}
            </Text>
          </CardTable.Cell>
          <CardTable.Cell className={styles.colAction}>
            <SecondaryButton
              size="1"
              text={<FormattedMessage id="InitialAccessTokenList.revoke" />}
              onClick={() => {
                onRevoke(token);
              }}
            />
          </CardTable.Cell>
        </CardTable.Row>
      ))}
    </CardTable>
  );
}
