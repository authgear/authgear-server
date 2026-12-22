import { ApolloClient, NormalizedCacheObject } from "@apollo/client";
import { PortalAPIAppConfig } from "../../../types";
import { StandardFlowSignupLoginIDs } from "../globalTypes.generated";
import {
  StandardAuthenticationFlowsQueryDocument,
  StandardAuthenticationFlowsQueryQuery,
  StandardAuthenticationFlowsQueryQueryVariables,
} from "./standardAuthenticationFlowsQuery.generated";

type Flows = Extract<
  NonNullable<StandardAuthenticationFlowsQueryQuery["node"]>,
  { __typename: "App" }
>["standardAuthenticationFlows"];

// One-off fetch, not a hook: the flows depend on options chosen at save time.
// Rejects on a GraphQL error.
export async function fetchStandardFlows(
  client: ApolloClient<NormalizedCacheObject>,
  appID: string,
  config: PortalAPIAppConfig,
  options: {
    signupLoginIDs: "one_of" | "all_of";
    formFields: { pointer: string; required: boolean }[];
  }
): Promise<Flows> {
  const result = await client.query<
    StandardAuthenticationFlowsQueryQuery,
    StandardAuthenticationFlowsQueryQueryVariables
  >({
    query: StandardAuthenticationFlowsQueryDocument,
    variables: {
      id: appID,
      appConfig: config,
      signupLoginIDs:
        options.signupLoginIDs === "all_of"
          ? StandardFlowSignupLoginIDs.AllOf
          : StandardFlowSignupLoginIDs.OneOf,
      signupFormFields: options.formFields,
    },
    fetchPolicy: "no-cache",
    errorPolicy: "none",
  });
  const node = result.data.node;
  if (node?.__typename !== "App") {
    throw new Error("app not found");
  }
  return node.standardAuthenticationFlows;
}
