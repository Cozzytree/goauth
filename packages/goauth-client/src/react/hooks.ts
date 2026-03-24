import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useGoauth } from './client';
import { SignUpParams, SignInParams, UpdateUserParams, Session } from '../types';
import type {
  ListSessionsResponse,
  GetCurrentSessionResponse,
  DeleteAllSessionsResponse,
  DeleteSessionResponse,
} from '../plugins/multisession';

export interface UseSessionOptions {
  enabled?: boolean;
  staleTime?: number;
}

export function useSession(options: UseSessionOptions = {}) {
  const client = useGoauth();

  return useQuery<Session>({
    queryKey: ['goauth', 'session'],
    queryFn: () => client.getSession(),
    enabled: options.enabled !== false,
    staleTime: options.staleTime ?? 1000 * 60 * 5,
    retry: false,
    throwOnError: false,
    refetchOnWindowFocus: false,
    refetchOnMount: false,
  });
}

export function useSignUp() {
  const client = useGoauth();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (params: SignUpParams) => client.signUp(params),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['goauth', 'session'] });
    },
  });
}

export function useSignIn() {
  const client = useGoauth();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (params: SignInParams) => client.signIn(params),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['goauth', 'session'] });
    },
  });
}

export function useSignOut() {
  const client = useGoauth();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: () => client.signOut(),
    onSuccess: () => {
      queryClient.clear();
    },
  });
}

export function useUpdateUser() {
  const client = useGoauth();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (params: UpdateUserParams) => client.updateUser(params),
    onSuccess: (data) => {
      queryClient.setQueryData(['goauth', 'session'], (old: Session | undefined) => {
        if (old) {
          return { ...old, user: data };
        }
        return old;
      });
    },
  });
}

export function useChangePassword() {
  const client = useGoauth();

  return useMutation({
    mutationFn: (params: { currentPassword: string; newPassword: string }) =>
      client.changePassword(params),
  });
}

export function useForgotPassword() {
  const client = useGoauth();

  return useMutation({
    mutationFn: (params: { email: string }) => client.forgotPassword(params),
  });
}

export function useResetPassword() {
  const client = useGoauth();

  return useMutation({
    mutationFn: (params: { token: string; password: string }) =>
      client.resetPassword(params),
  });
}

export function useSendVerificationEmail() {
  const client = useGoauth();

  return useMutation({
    mutationFn: (params: { email: string }) =>
      client.sendVerificationEmail(params),
  });
}

export function useVerifyEmail() {
  const client = useGoauth();
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (params: { token: string }) => client.verifyEmail(params),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['goauth', 'session'] });
    },
  });
}

export function useDeleteAccount() {
  const client = useGoauth();

  return useMutation({
    mutationFn: (params: { password: string }) => client.deleteAccount(params),
  });
}

export function useListSessions() {
  const client = useGoauth();

  return useQuery<ListSessionsResponse>({
    queryKey: ['goauth', 'sessions'],
    queryFn: () => client.multisession.listSessions(),
    retry: false,
    throwOnError: false,
  });
}

export function useGetCurrentSession() {
  const client = useGoauth();

  return useQuery<GetCurrentSessionResponse>({
    queryKey: ['goauth', 'sessions', 'me'],
    queryFn: () => client.multisession.getCurrentSession(),
    retry: false,
    throwOnError: false,
  });
}

export function useDeleteAllOtherSessions() {
  const client = useGoauth();
  const queryClient = useQueryClient();

  return useMutation<DeleteAllSessionsResponse>({
    mutationFn: () => client.multisession.deleteAllOtherSessions(),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['goauth', 'sessions'] });
    },
  });
}

export function useDeleteCurrentSession() {
  const client = useGoauth();
  const queryClient = useQueryClient();

  return useMutation<DeleteSessionResponse>({
    mutationFn: () => client.multisession.deleteCurrentSession(),
    onSuccess: () => {
      queryClient.clear();
    },
  });
}

export function useDeleteSession() {
  const client = useGoauth();
  const queryClient = useQueryClient();

  return useMutation<DeleteSessionResponse, Error, string>({
    mutationFn: (sessionId: string) => client.multisession.deleteSession(sessionId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['goauth', 'sessions'] });
    },
  });
}