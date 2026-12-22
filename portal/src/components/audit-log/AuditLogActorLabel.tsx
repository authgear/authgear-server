import React from "react";
import cn from "classnames";
import { Text } from "@radix-ui/themes";
import { FormattedMessage } from "../../intl";
import { useSystemConfig } from "../../context/SystemConfigContext";
import { useCollaboratorEmailsQuery } from "../../graphql/portal/query/collaboratorEmailsQuery";
import { Badge } from "../v2/Badge/Badge";
import styles from "./AuditLogActorLabel.module.css";

const PLACEHOLDER = "-";

export interface AuditLogActor {
  userID: string;
  clientID: string | null;
  clientName: string | null;
}

// The project collaborator who performed the activity.
// data is the untyped AuditLogData scalar.
export function getActorFromAuditLogData(data: any): AuditLogActor | null {
  const auditContext = data?.context?.audit_context;
  if (!auditContext?.actor_user_id) {
    return null;
  }
  return {
    userID: auditContext.actor_user_id,
    clientID: auditContext.actor_client_id || null,
    clientName: auditContext.actor_client_name || null,
  };
}

export interface AuditLogActorLabelProps {
  appID: string;
  actor: AuditLogActor | null;
  // Applied to the email only, not to a raw user ID.
  emailClassName?: string;
}

export function AuditLogActorLabel({
  appID,
  actor,
  emailClassName,
}: AuditLogActorLabelProps): React.ReactElement {
  const { authgearClientID } = useSystemConfig();
  const { emails, loading } = useCollaboratorEmailsQuery(appID, {
    skip: actor == null,
  });

  const email = actor != null ? emails?.get(actor.userID) : null;
  const primary =
    email || (actor == null || loading ? PLACEHOLDER : actor.userID);
  // No longer a collaborator: removed from the project, or account deleted.
  const removed = actor != null && emails != null && !emails.has(actor.userID);

  // The portal is the usual way to act on a project; only name other clients.
  const client =
    actor?.clientID != null && actor.clientID !== authgearClientID
      ? actor.clientName ?? actor.clientID
      : null;

  return (
    <div className={styles.root}>
      <div className={styles.primaryLine}>
        <Text
          size="2"
          className={cn(styles.text, email ? emailClassName : null)}
          title={primary}
        >
          {primary}
        </Text>
        {removed ? (
          <Text size="2" color="gray" className={styles.removed}>
            <FormattedMessage id="AuditLogActorLabel.removed" />
          </Text>
        ) : null}
      </div>
      {client != null ? (
        <Badge
          size="1"
          variant="info"
          className={styles.badge}
          text={
            <span className={styles.text} title={client}>
              <FormattedMessage
                id="AuditLogActorLabel.via-client"
                values={{ client }}
              />
            </span>
          }
        />
      ) : null}
    </div>
  );
}
