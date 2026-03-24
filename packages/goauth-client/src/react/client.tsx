import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { GoauthClient } from '../index';

export interface GoauthProviderProps {
  children: React.ReactNode;
  client: GoauthClient;
  queryClient?: QueryClient;
}

export function GoauthProvider({ children, client, queryClient }: GoauthProviderProps) {
  const qc = queryClient || new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 1000 * 60 * 5,
        refetchOnWindowFocus: false,
      },
    },
  });

  return (
    <GoauthContext.Provider value={client}>
      <QueryClientProvider client={qc}>
        {children}
      </QueryClientProvider>
    </GoauthContext.Provider>
  );
}

import { createContext, useContext } from 'react';

export const GoauthContext = createContext<GoauthClient | null>(null);

export function useGoauth(): GoauthClient {
  const client = useContext(GoauthContext);
  if (!client) {
    throw new Error('useGoauth must be used within GoauthProvider');
  }
  return client;
}