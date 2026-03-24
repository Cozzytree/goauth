export type {
  SessionInfo,
  ListSessionsResponse,
  GetCurrentSessionResponse,
  DeleteSessionResponse,
  DeleteAllSessionsResponse,
} from './types';

import {
  SessionInfo,
  ListSessionsResponse,
  GetCurrentSessionResponse,
  DeleteSessionResponse,
  DeleteAllSessionsResponse,
} from './types';

class MultisessionClientInternal {
  constructor(
    public baseURL: string,
    public fetchOptions: RequestInit
  ) {}

  private getHeaders(): HeadersInit {
    return {
      'Content-Type': 'application/json',
      ...this.fetchOptions.headers,
    };
  }

  async request<T>(
    method: string,
    path: string,
    includeAuth = true
  ): Promise<T> {
    const url = `${this.baseURL}${path}`;
    const options: RequestInit = {
      ...this.fetchOptions,
      method,
      credentials: 'include',
      headers: this.getHeaders(),
    };

    const res = await fetch(url, options);
    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: 'Unknown error' }));
      throw new Error(error.error || `HTTP ${res.status}`);
    }
    return res.json();
  }
}

export class MultisessionPlugin {
  private client: MultisessionClientInternal;

  constructor(
    private parent: { baseURL: string; fetchOptions: RequestInit; getSessionToken: () => string | null }
  ) {
    this.client = new MultisessionClientInternal(parent.baseURL, parent.fetchOptions);
  }

  async listSessions(): Promise<ListSessionsResponse> {
    const token = this.parent.getSessionToken();
    const url = `${this.parent.baseURL}/sessions`;
    const options: RequestInit = {
      ...this.parent.fetchOptions,
      method: 'GET',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
        ...this.parent.fetchOptions.headers,
        ...(token ? { 'Authorization': `Bearer ${token}` } : {}),
      },
    };

    const res = await fetch(url, options);
    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: 'Unknown error' }));
      throw new Error(error.error || `HTTP ${res.status}`);
    }
    return res.json();
  }

  async getCurrentSession(): Promise<GetCurrentSessionResponse> {
    const token = this.parent.getSessionToken();
    const url = `${this.parent.baseURL}/sessions/me`;
    const options: RequestInit = {
      ...this.parent.fetchOptions,
      method: 'GET',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
        ...this.parent.fetchOptions.headers,
        ...(token ? { 'Authorization': `Bearer ${token}` } : {}),
      },
    };

    const res = await fetch(url, options);
    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: 'Unknown error' }));
      throw new Error(error.error || `HTTP ${res.status}`);
    }
    return res.json();
  }

  async deleteAllOtherSessions(): Promise<DeleteAllSessionsResponse> {
    const token = this.parent.getSessionToken();
    const url = `${this.parent.baseURL}/sessions`;
    const options: RequestInit = {
      ...this.parent.fetchOptions,
      method: 'DELETE',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
        ...this.parent.fetchOptions.headers,
        ...(token ? { 'Authorization': `Bearer ${token}` } : {}),
      },
    };

    const res = await fetch(url, options);
    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: 'Unknown error' }));
      throw new Error(error.error || `HTTP ${res.status}`);
    }
    return res.json();
  }

  async deleteCurrentSession(): Promise<DeleteSessionResponse> {
    const token = this.parent.getSessionToken();
    const url = `${this.parent.baseURL}/sessions/me`;
    const options: RequestInit = {
      ...this.parent.fetchOptions,
      method: 'DELETE',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
        ...this.parent.fetchOptions.headers,
        ...(token ? { 'Authorization': `Bearer ${token}` } : {}),
      },
    };

    const res = await fetch(url, options);
    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: 'Unknown error' }));
      throw new Error(error.error || `HTTP ${res.status}`);
    }
    return res.json();
  }

  async deleteSession(sessionId: string): Promise<DeleteSessionResponse> {
    const token = this.parent.getSessionToken();
    const url = `${this.parent.baseURL}/sessions/${encodeURIComponent(sessionId)}`;
    const options: RequestInit = {
      ...this.parent.fetchOptions,
      method: 'DELETE',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
        ...this.parent.fetchOptions.headers,
        ...(token ? { 'Authorization': `Bearer ${token}` } : {}),
      },
    };

    const res = await fetch(url, options);
    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: 'Unknown error' }));
      throw new Error(error.error || `HTTP ${res.status}`);
    }
    return res.json();
  }
}
