import * as Types from '../globalTypes.generated';

import { gql } from '@apollo/client';
import * as Apollo from '@apollo/client';
const defaultOptions = {} as const;
export type StandardAuthenticationFlowsQueryQueryVariables = Types.Exact<{
  id: Types.Scalars['ID']['input'];
  appConfig: Types.Scalars['AppConfig']['input'];
  signupLoginIDs: Types.StandardFlowSignupLoginIDs;
  signupFormFields: Array<Types.StandardFlowFormFieldInput> | Types.StandardFlowFormFieldInput;
}>;


export type StandardAuthenticationFlowsQueryQuery = { __typename?: 'Query', node?: { __typename: 'App', id: string, standardAuthenticationFlows: { __typename?: 'StandardAuthenticationFlows', signupFlow: any, promoteFlow: any, loginFlow: any, signupLoginFlow: any, reauthFlow: any, accountRecoveryFlow?: any | null } } | { __typename: 'User' } | { __typename: 'Viewer' } | null };


export const StandardAuthenticationFlowsQueryDocument = gql`
    query standardAuthenticationFlowsQuery($id: ID!, $appConfig: AppConfig!, $signupLoginIDs: StandardFlowSignupLoginIDs!, $signupFormFields: [StandardFlowFormFieldInput!]!) {
  node(id: $id) {
    __typename
    ... on App {
      id
      standardAuthenticationFlows(
        appConfig: $appConfig
        signupLoginIDs: $signupLoginIDs
        signupFormFields: $signupFormFields
      ) {
        signupFlow
        promoteFlow
        loginFlow
        signupLoginFlow
        reauthFlow
        accountRecoveryFlow
      }
    }
  }
}
    `;

/**
 * __useStandardAuthenticationFlowsQueryQuery__
 *
 * To run a query within a React component, call `useStandardAuthenticationFlowsQueryQuery` and pass it any options that fit your needs.
 * When your component renders, `useStandardAuthenticationFlowsQueryQuery` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the query, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useStandardAuthenticationFlowsQueryQuery({
 *   variables: {
 *      id: // value for 'id'
 *      appConfig: // value for 'appConfig'
 *      signupLoginIDs: // value for 'signupLoginIDs'
 *      signupFormFields: // value for 'signupFormFields'
 *   },
 * });
 */
export function useStandardAuthenticationFlowsQueryQuery(baseOptions: Apollo.QueryHookOptions<StandardAuthenticationFlowsQueryQuery, StandardAuthenticationFlowsQueryQueryVariables> & ({ variables: StandardAuthenticationFlowsQueryQueryVariables; skip?: boolean; } | { skip: boolean; }) ) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useQuery<StandardAuthenticationFlowsQueryQuery, StandardAuthenticationFlowsQueryQueryVariables>(StandardAuthenticationFlowsQueryDocument, options);
      }
export function useStandardAuthenticationFlowsQueryLazyQuery(baseOptions?: Apollo.LazyQueryHookOptions<StandardAuthenticationFlowsQueryQuery, StandardAuthenticationFlowsQueryQueryVariables>) {
          const options = {...defaultOptions, ...baseOptions}
          return Apollo.useLazyQuery<StandardAuthenticationFlowsQueryQuery, StandardAuthenticationFlowsQueryQueryVariables>(StandardAuthenticationFlowsQueryDocument, options);
        }
// @ts-ignore
export function useStandardAuthenticationFlowsQuerySuspenseQuery(baseOptions?: Apollo.SuspenseQueryHookOptions<StandardAuthenticationFlowsQueryQuery, StandardAuthenticationFlowsQueryQueryVariables>): Apollo.UseSuspenseQueryResult<StandardAuthenticationFlowsQueryQuery, StandardAuthenticationFlowsQueryQueryVariables>;
export function useStandardAuthenticationFlowsQuerySuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<StandardAuthenticationFlowsQueryQuery, StandardAuthenticationFlowsQueryQueryVariables>): Apollo.UseSuspenseQueryResult<StandardAuthenticationFlowsQueryQuery | undefined, StandardAuthenticationFlowsQueryQueryVariables>;
export function useStandardAuthenticationFlowsQuerySuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<StandardAuthenticationFlowsQueryQuery, StandardAuthenticationFlowsQueryQueryVariables>) {
          const options = baseOptions === Apollo.skipToken ? baseOptions : {...defaultOptions, ...baseOptions}
          return Apollo.useSuspenseQuery<StandardAuthenticationFlowsQueryQuery, StandardAuthenticationFlowsQueryQueryVariables>(StandardAuthenticationFlowsQueryDocument, options);
        }
export type StandardAuthenticationFlowsQueryQueryHookResult = ReturnType<typeof useStandardAuthenticationFlowsQueryQuery>;
export type StandardAuthenticationFlowsQueryLazyQueryHookResult = ReturnType<typeof useStandardAuthenticationFlowsQueryLazyQuery>;
export type StandardAuthenticationFlowsQuerySuspenseQueryHookResult = ReturnType<typeof useStandardAuthenticationFlowsQuerySuspenseQuery>;
export type StandardAuthenticationFlowsQueryQueryResult = Apollo.QueryResult<StandardAuthenticationFlowsQueryQuery, StandardAuthenticationFlowsQueryQueryVariables>;