import * as react_jsx_runtime from 'react/jsx-runtime';
import * as _tanstack_react_query from '@tanstack/react-query';
import { QueryClient } from '@tanstack/react-query';
import { G as GoauthClient, D as DeleteAccountResponse, a as DeleteAllSessionsResponse, b as DeleteSessionResponse, c as GetCurrentSessionResponse, L as ListSessionsResponse, S as Session, d as SignInParams, U as User, e as SignUpParams, f as UpdateUserParams } from './index-CxOzeOKm.js';

interface GoauthProviderProps {
    children: React.ReactNode;
    client: GoauthClient;
    queryClient?: QueryClient;
}
declare function GoauthProvider({ children, client, queryClient }: GoauthProviderProps): react_jsx_runtime.JSX.Element;
declare function useGoauth(): GoauthClient;

interface UseSessionOptions {
    enabled?: boolean;
    staleTime?: number;
}
declare function useSession(options?: UseSessionOptions): _tanstack_react_query.UseQueryResult<Session, Error>;
declare function useSignUp(): _tanstack_react_query.UseMutationResult<User, Error, SignUpParams, unknown>;
declare function useSignIn(): _tanstack_react_query.UseMutationResult<Session, Error, SignInParams, unknown>;
declare function useSignOut(): _tanstack_react_query.UseMutationResult<void, Error, void, unknown>;
declare function useUpdateUser(): _tanstack_react_query.UseMutationResult<User, Error, UpdateUserParams, unknown>;
declare function useChangePassword(): _tanstack_react_query.UseMutationResult<void, Error, {
    currentPassword: string;
    newPassword: string;
}, unknown>;
declare function useForgotPassword(): _tanstack_react_query.UseMutationResult<void, Error, {
    email: string;
}, unknown>;
declare function useResetPassword(): _tanstack_react_query.UseMutationResult<void, Error, {
    token: string;
    password: string;
}, unknown>;
declare function useSendVerificationEmail(): _tanstack_react_query.UseMutationResult<void, Error, {
    email: string;
}, unknown>;
declare function useVerifyEmail(): _tanstack_react_query.UseMutationResult<User, Error, {
    token: string;
}, unknown>;
declare function useDeleteAccount(): _tanstack_react_query.UseMutationResult<DeleteAccountResponse, Error, {
    password: string;
}, unknown>;
declare function useListSessions(): _tanstack_react_query.UseQueryResult<ListSessionsResponse, Error>;
declare function useGetCurrentSession(): _tanstack_react_query.UseQueryResult<GetCurrentSessionResponse, Error>;
declare function useDeleteAllOtherSessions(): _tanstack_react_query.UseMutationResult<DeleteAllSessionsResponse, Error, void, unknown>;
declare function useDeleteCurrentSession(): _tanstack_react_query.UseMutationResult<DeleteSessionResponse, Error, void, unknown>;
declare function useDeleteSession(): _tanstack_react_query.UseMutationResult<DeleteSessionResponse, Error, string, unknown>;

export { GoauthProvider, useChangePassword, useDeleteAccount, useDeleteAllOtherSessions, useDeleteCurrentSession, useDeleteSession, useForgotPassword, useGetCurrentSession, useGoauth, useListSessions, useResetPassword, useSendVerificationEmail, useSession, useSignIn, useSignOut, useSignUp, useUpdateUser, useVerifyEmail };
