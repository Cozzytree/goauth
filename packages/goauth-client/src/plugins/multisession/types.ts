import type { User } from '../../types';

export interface SessionInfo {
  id: string;
  ipAddress: string;
  userAgent: string;
  createdAt: string;
  expiresAt: string;
  isCurrent: boolean;
}

export interface ListSessionsResponse {
  sessions: SessionInfo[];
  count: number;
}

export interface GetCurrentSessionResponse {
  session: SessionInfo;
  user: User;
}

export interface DeleteSessionResponse {
  message: string;
  session?: {
    id: string;
  };
}

export interface DeleteAllSessionsResponse {
  message: string;
  deletedCount: number;
  currentSession: string;
}
