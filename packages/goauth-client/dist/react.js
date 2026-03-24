// src/react/client.tsx
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createContext, useContext } from "react";
import { jsx } from "react/jsx-runtime";
function GoauthProvider({ children, client, queryClient }) {
  const qc = queryClient || new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 1e3 * 60 * 5,
        refetchOnWindowFocus: false
      }
    }
  });
  return /* @__PURE__ */ jsx(GoauthContext.Provider, { value: client, children: /* @__PURE__ */ jsx(QueryClientProvider, { client: qc, children }) });
}
var GoauthContext = createContext(null);
function useGoauth() {
  const client = useContext(GoauthContext);
  if (!client) {
    throw new Error("useGoauth must be used within GoauthProvider");
  }
  return client;
}

// src/react/hooks.ts
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
function useSession(options = {}) {
  const client = useGoauth();
  return useQuery({
    queryKey: ["goauth", "session"],
    queryFn: () => client.getSession(),
    enabled: options.enabled !== false,
    staleTime: options.staleTime ?? 1e3 * 60 * 5,
    retry: false,
    throwOnError: false,
    refetchOnWindowFocus: false,
    refetchOnMount: false
  });
}
function useSignUp() {
  const client = useGoauth();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (params) => client.signUp(params),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["goauth", "session"] });
    }
  });
}
function useSignIn() {
  const client = useGoauth();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (params) => client.signIn(params),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["goauth", "session"] });
    }
  });
}
function useSignOut() {
  const client = useGoauth();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => client.signOut(),
    onSuccess: () => {
      queryClient.clear();
    }
  });
}
function useUpdateUser() {
  const client = useGoauth();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (params) => client.updateUser(params),
    onSuccess: (data) => {
      queryClient.setQueryData(["goauth", "session"], (old) => {
        if (old) {
          return { ...old, user: data };
        }
        return old;
      });
    }
  });
}
function useChangePassword() {
  const client = useGoauth();
  return useMutation({
    mutationFn: (params) => client.changePassword(params)
  });
}
function useForgotPassword() {
  const client = useGoauth();
  return useMutation({
    mutationFn: (params) => client.forgotPassword(params)
  });
}
function useResetPassword() {
  const client = useGoauth();
  return useMutation({
    mutationFn: (params) => client.resetPassword(params)
  });
}
function useSendVerificationEmail() {
  const client = useGoauth();
  return useMutation({
    mutationFn: (params) => client.sendVerificationEmail(params)
  });
}
function useVerifyEmail() {
  const client = useGoauth();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (params) => client.verifyEmail(params),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["goauth", "session"] });
    }
  });
}
function useDeleteAccount() {
  const client = useGoauth();
  return useMutation({
    mutationFn: (params) => client.deleteAccount(params)
  });
}
function useListSessions() {
  const client = useGoauth();
  return useQuery({
    queryKey: ["goauth", "sessions"],
    queryFn: () => client.multisession.listSessions(),
    retry: false,
    throwOnError: false
  });
}
function useGetCurrentSession() {
  const client = useGoauth();
  return useQuery({
    queryKey: ["goauth", "sessions", "me"],
    queryFn: () => client.multisession.getCurrentSession(),
    retry: false,
    throwOnError: false
  });
}
function useDeleteAllOtherSessions() {
  const client = useGoauth();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => client.multisession.deleteAllOtherSessions(),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["goauth", "sessions"] });
    }
  });
}
function useDeleteCurrentSession() {
  const client = useGoauth();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => client.multisession.deleteCurrentSession(),
    onSuccess: () => {
      queryClient.clear();
    }
  });
}
function useDeleteSession() {
  const client = useGoauth();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (sessionId) => client.multisession.deleteSession(sessionId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["goauth", "sessions"] });
    }
  });
}
export {
  GoauthProvider,
  useChangePassword,
  useDeleteAccount,
  useDeleteAllOtherSessions,
  useDeleteCurrentSession,
  useDeleteSession,
  useForgotPassword,
  useGetCurrentSession,
  useGoauth,
  useListSessions,
  useResetPassword,
  useSendVerificationEmail,
  useSession,
  useSignIn,
  useSignOut,
  useSignUp,
  useUpdateUser,
  useVerifyEmail
};
//# sourceMappingURL=react.js.map