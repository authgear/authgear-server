import React, { useCallback, useContext, useMemo, useState } from "react";
import { useParams } from "react-router-dom";
import { Button, Heading, IconButton, Text, Tooltip } from "@radix-ui/themes";
import { CrossCircledIcon } from "@radix-ui/react-icons";
import { Context, FormattedMessage } from "../../intl";

import { formatDatetime } from "../../util/formatDatetime";

import styles from "./UserDetailsSession.module.css";
import { useRevokeSessionMutation } from "./mutations/revokeSessionMutation";
import { useRevokeAllSessionsMutation } from "./mutations/revokeAllSessionsMutation";
import ErrorDialog from "../../error/ErrorDialog";
import { OAuthClientConfig, Session } from "../../types";
import type { DynamicClients } from "./UserDetailsAuthorization";
import Link from "../../Link";
import { ConfirmationDialog } from "../../components/v2/ConfirmationDialog/ConfirmationDialog";
import { Callout } from "../../components/v2/Callout/Callout";
import { CardTable } from "../../components/v2/CardTable/CardTable";

interface RevokeConfirmationDialogProps {
  isHidden: boolean;
  isLoading: boolean;
  titleKey: string;
  messageKey: string;
  onConfirm: () => void;
  onDismiss: () => void;
}

const RevokeConfirmationDialog: React.VFC<RevokeConfirmationDialogProps> =
  function RevokeConfirmationDialog(props) {
    const { isHidden, isLoading, titleKey, messageKey, onConfirm, onDismiss } =
      props;

    const onDialogConfirm = useCallback(() => {
      if (!isHidden && !isLoading) {
        onConfirm();
      }
    }, [isHidden, isLoading, onConfirm]);

    const onDialogDismiss = useCallback(() => {
      if (!isHidden && !isLoading) {
        onDismiss();
      }
    }, [isHidden, isLoading, onDismiss]);

    return (
      <ConfirmationDialog
        open={!isHidden}
        onOpenChange={(open) => {
          if (!open) {
            onDialogDismiss();
          }
        }}
        title={<FormattedMessage id={titleKey} />}
        description={<FormattedMessage id={messageKey} />}
        confirmText={<FormattedMessage id="confirm" />}
        cancelText={<FormattedMessage id="cancel" />}
        onConfirm={onDialogConfirm}
        onCancel={onDialogDismiss}
        loading={isLoading}
        confirmColor="red"
      />
    );
  };

interface SessionItemViewModel {
  displayName: string;
  userAgent: string | null;
  clientID: string;
  ipAddress: string;
  lastActivity: string;
  revoke: () => void;
}

interface Props {
  sessions: Session[];
  oauthClients: OAuthClientConfig[];
  dynamicClients: DynamicClients;
}

const UserDetailsSession: React.VFC<Props> = function UserDetailsSession(
  props
) {
  const { locale, renderToString } = useContext(Context);
  const { appID, userID } = useParams() as { appID: string; userID: string };
  const { sessions, oauthClients, dynamicClients } = props;

  const {
    revokeSession,
    error: revokeError,
    loading: isRevokeLoading,
  } = useRevokeSessionMutation();
  const {
    revokeAllSessions,
    error: revokeAllError,
    loading: isRevokeAllLoading,
  } = useRevokeAllSessionsMutation();
  const isLoading = isRevokeLoading || isRevokeAllLoading;
  const error = revokeError || revokeAllError;

  interface ConfirmDialogProps {
    titleKey: string;
    messageKey: string;
    onConfirm: () => void;
  }
  const [confirmDialogProps, setConfirmDialogProps] =
    useState<ConfirmDialogProps | null>(null);
  const [isConfirmDialogHidden, setIsConfirmDialogHidden] = useState(true);

  const onConfirmDialogDismiss = useCallback(() => {
    setIsConfirmDialogHidden(true);
  }, []);

  const sessionListItems = useMemo(
    () =>
      sessions.map(
        (session): SessionItemViewModel => ({
          displayName: session.displayName,
          userAgent: session.userAgent ?? null,
          clientID: session.clientID ?? "-",
          ipAddress: session.lastAccessedByIP,
          lastActivity: formatDatetime(locale, session.lastAccessedAt) ?? "",
          revoke: () => {
            setConfirmDialogProps({
              titleKey: "UserDetails.session.confirm-dialog.revoke.title",
              messageKey: "UserDetails.session.confirm-dialog.revoke.message",
              onConfirm: () => {
                revokeSession(session.id).finally(() =>
                  setIsConfirmDialogHidden(true)
                );
              },
            });
            setIsConfirmDialogHidden(false);
          },
        })
      ),
    [sessions, locale, revokeSession]
  );

  const onRevokeAllClick = useCallback(() => {
    setConfirmDialogProps({
      titleKey: "UserDetails.session.confirm-dialog.revoke-all.title",
      messageKey: "UserDetails.session.confirm-dialog.revoke-all.message",
      onConfirm: () => {
        revokeAllSessions(userID).finally(() => setIsConfirmDialogHidden(true));
      },
    });
    setIsConfirmDialogHidden(false);
  }, [revokeAllSessions, userID]);

  return (
    <div className={styles.root}>
      <Heading as="h2" size="3" weight="medium" className={styles.header}>
        <FormattedMessage id="UserDetails.session.section-header" />
      </Heading>
      <div className={styles.content}>
        {sessionListItems.length === 0 ? (
          <Callout
            className={styles.emptyMessageBar}
            type="info"
            showCloseButton={false}
            text={<FormattedMessage id="UserDetails.session.empty" />}
          />
        ) : (
          <>
            <CardTable
              layout="embedded"
              maxHeight="295px"
              stickyHeader={true}
              compact={true}
            >
              <CardTable.Header>
                <CardTable.HeaderCell className={styles.deviceColumn}>
                  <FormattedMessage id="UserDetails.session.devices" />
                </CardTable.HeaderCell>
                <CardTable.HeaderCell className={styles.clientColumn}>
                  <FormattedMessage id="UserDetails.session.clientID" />
                </CardTable.HeaderCell>
                <CardTable.HeaderCell className={styles.ipColumn}>
                  <FormattedMessage id="UserDetails.session.ip-address" />
                </CardTable.HeaderCell>
                <CardTable.HeaderCell className={styles.activityColumn}>
                  <FormattedMessage id="UserDetails.session.last-activity" />
                </CardTable.HeaderCell>
                <CardTable.HeaderCell
                  className={styles.actionColumn}
                  aria-hidden={true}
                />
              </CardTable.Header>
              {sessionListItems.map((item, index) => {
                const client = oauthClients.find(
                  (candidate) => candidate.client_id === item.clientID
                );
                const deviceName = item.displayName || item.userAgent || null;
                return (
                  <CardTable.Row key={`${item.clientID}-${index}`}>
                    <CardTable.Cell className={styles.deviceColumn}>
                      {deviceName != null ? (
                        deviceName
                      ) : (
                        <Text
                          size="2"
                          color="gray"
                          className={styles.unknown}
                        >
                          <FormattedMessage id="UserDetails.session.devices.unknown" />
                        </Text>
                      )}
                    </CardTable.Cell>
                    <CardTable.Cell className={styles.clientColumn}>
                      {client != null ? (
                        <Tooltip
                          content={renderToString(
                            "UserDetails.session.clientID.tooltip.message",
                            { clientID: item.clientID }
                          )}
                        >
                          <Link
                            to={`/project/${appID}/configuration/apps/${item.clientID}/edit`}
                            className={styles.clientID}
                          >
                            {client.name}
                          </Link>
                        </Tooltip>
                      ) : (
                        dynamicClients.get(item.clientID)?.name ??
                        item.clientID
                      )}
                    </CardTable.Cell>
                    <CardTable.Cell className={styles.ipColumn}>
                      {item.ipAddress}
                    </CardTable.Cell>
                    <CardTable.Cell className={styles.activityColumn}>
                      {item.lastActivity}
                    </CardTable.Cell>
                    <CardTable.Cell className={styles.actionColumn}>
                      <Tooltip
                        content={renderToString(
                          "UserDetails.session.action.terminate-session"
                        )}
                      >
                        <IconButton
                          variant="ghost"
                          color="gray"
                          size="2"
                          aria-label={renderToString(
                            "UserDetails.session.action.terminate-session"
                          )}
                          onClick={item.revoke}
                        >
                          <CrossCircledIcon width="1rem" height="1rem" />
                        </IconButton>
                      </Tooltip>
                    </CardTable.Cell>
                  </CardTable.Row>
                );
              })}
            </CardTable>
            <Button
              className={styles.revokeAllButton}
              size="2"
              variant="outline"
              color="red"
              disabled={sessions.length === 0}
              onClick={onRevokeAllClick}
            >
              <FormattedMessage id="UserDetails.session.revoke-all" />
            </Button>
          </>
        )}
      </div>
      {confirmDialogProps ? (
        <RevokeConfirmationDialog
          {...confirmDialogProps}
          isHidden={isConfirmDialogHidden}
          isLoading={isLoading}
          onDismiss={onConfirmDialogDismiss}
        />
      ) : null}
      <ErrorDialog
        error={error}
        rules={[]}
        fallbackErrorMessageID="UserDetails.session.revoke-error.generic"
      />
    </div>
  );
};

export default UserDetailsSession;
