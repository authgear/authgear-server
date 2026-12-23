import * as Types from '../globalTypes.generated';

import { gql } from '@apollo/client';
import * as Apollo from '@apollo/client';
const defaultOptions = {} as const;
export type CollaboratorEmailsQueryQueryVariables = Types.Exact<{
  appID: Types.Scalars['ID']['input'];
}>;


export type CollaboratorEmailsQueryQuery = { __typename?: 'Query', node?: { __typename: 'App', id: string, collaborators: Array<{ __typename?: 'Collaborator', id: string, user: { __typename?: 'User', id: string, email?: string | null } }> } | { __typename: 'User' } | { __typename: 'Viewer' } | null };


export const CollaboratorEmailsQueryDocument = gql`
    query collaboratorEmailsQuery($appID: ID!) {
  node(id: $appID) {
    __typename
    ... on App {
      id
      collaborators {
        id
        user {
          id
          email
        }
      }
    }
  }
}
    `;

/**
 * __useCollaboratorEmailsQueryQuery__
 *
 * To run a query within a React component, call `useCollaboratorEmailsQueryQuery` and pass it any options that fit your needs.
 * When your component renders, `useCollaboratorEmailsQueryQuery` returns an object from Apollo Client that contains loading, error, and data properties
 * you can use to render your UI.
 *
 * @param baseOptions options that will be passed into the query, supported options are listed on: https://www.apollographql.com/docs/react/api/react-hooks/#options;
 *
 * @example
 * const { data, loading, error } = useCollaboratorEmailsQueryQuery({
 *   variables: {
 *      appID: // value for 'appID'
 *   },
 * });
 */
export function useCollaboratorEmailsQueryQuery(baseOptions: Apollo.QueryHookOptions<CollaboratorEmailsQueryQuery, CollaboratorEmailsQueryQueryVariables> & ({ variables: CollaboratorEmailsQueryQueryVariables; skip?: boolean; } | { skip: boolean; }) ) {
        const options = {...defaultOptions, ...baseOptions}
        return Apollo.useQuery<CollaboratorEmailsQueryQuery, CollaboratorEmailsQueryQueryVariables>(CollaboratorEmailsQueryDocument, options);
      }
export function useCollaboratorEmailsQueryLazyQuery(baseOptions?: Apollo.LazyQueryHookOptions<CollaboratorEmailsQueryQuery, CollaboratorEmailsQueryQueryVariables>) {
          const options = {...defaultOptions, ...baseOptions}
          return Apollo.useLazyQuery<CollaboratorEmailsQueryQuery, CollaboratorEmailsQueryQueryVariables>(CollaboratorEmailsQueryDocument, options);
        }
// @ts-ignore
export function useCollaboratorEmailsQuerySuspenseQuery(baseOptions?: Apollo.SuspenseQueryHookOptions<CollaboratorEmailsQueryQuery, CollaboratorEmailsQueryQueryVariables>): Apollo.UseSuspenseQueryResult<CollaboratorEmailsQueryQuery, CollaboratorEmailsQueryQueryVariables>;
export function useCollaboratorEmailsQuerySuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<CollaboratorEmailsQueryQuery, CollaboratorEmailsQueryQueryVariables>): Apollo.UseSuspenseQueryResult<CollaboratorEmailsQueryQuery | undefined, CollaboratorEmailsQueryQueryVariables>;
export function useCollaboratorEmailsQuerySuspenseQuery(baseOptions?: Apollo.SkipToken | Apollo.SuspenseQueryHookOptions<CollaboratorEmailsQueryQuery, CollaboratorEmailsQueryQueryVariables>) {
          const options = baseOptions === Apollo.skipToken ? baseOptions : {...defaultOptions, ...baseOptions}
          return Apollo.useSuspenseQuery<CollaboratorEmailsQueryQuery, CollaboratorEmailsQueryQueryVariables>(CollaboratorEmailsQueryDocument, options);
        }
export type CollaboratorEmailsQueryQueryHookResult = ReturnType<typeof useCollaboratorEmailsQueryQuery>;
export type CollaboratorEmailsQueryLazyQueryHookResult = ReturnType<typeof useCollaboratorEmailsQueryLazyQuery>;
export type CollaboratorEmailsQuerySuspenseQueryHookResult = ReturnType<typeof useCollaboratorEmailsQuerySuspenseQuery>;
export type CollaboratorEmailsQueryQueryResult = Apollo.QueryResult<CollaboratorEmailsQueryQuery, CollaboratorEmailsQueryQueryVariables>;