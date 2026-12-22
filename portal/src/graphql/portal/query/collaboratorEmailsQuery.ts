import { QueryResult, useQuery } from "@apollo/client";
import { useMemo } from "react";

import { usePortalClient } from "../../portal/apollo";
import { extractRawID } from "../../../util/graphql";
import {
  CollaboratorEmailsQueryQuery,
  CollaboratorEmailsQueryQueryVariables,
  CollaboratorEmailsQueryDocument,
} from "./collaboratorEmailsQuery.generated";

interface CollaboratorEmailsQueryResult
  extends Pick<
    QueryResult<
      CollaboratorEmailsQueryQuery,
      CollaboratorEmailsQueryQueryVariables
    >,
    "loading" | "error"
  > {
  // Keyed by raw user ID; the email is null if the collaborator has none.
  // null when the collaborators are not known, e.g. loading or on error.
  emails: ReadonlyMap<string, string | null> | null;
}

export function useCollaboratorEmailsQuery(
  appID: string,
  options: { skip: boolean }
): CollaboratorEmailsQueryResult {
  const client = usePortalClient();
  const { data, loading, error } = useQuery<
    CollaboratorEmailsQueryQuery,
    CollaboratorEmailsQueryQueryVariables
  >(CollaboratorEmailsQueryDocument, {
    client,
    variables: { appID },
    skip: options.skip,
  });

  const emails = useMemo(() => {
    if (data?.node?.__typename !== "App") {
      return null;
    }
    return new Map(
      data.node.collaborators.map(({ user }) => [
        extractRawID(user.id),
        user.email ?? null,
      ])
    );
  }, [data]);

  return { emails, loading, error };
}
