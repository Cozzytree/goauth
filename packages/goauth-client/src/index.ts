import {
  GoauthClientConfig,
  Session,
  User,
  SignUpParams,
  SignInParams,
  GetSessionResponse,
  SignUpResponse,
  SignInResponse,
  UpdateUserParams,
  UpdateUserResponse,
  ChangeEmailParams,
  ChangeEmailResponse,
  DeleteAccountParams,
  DeleteAccountResponse,
  ChangePasswordParams,
  ForgotPasswordParams,
  ResetPasswordParams,
  SendVerificationEmailParams,
  VerifyEmailParams,
} from './types';
import { handleResponse, GoauthError } from './errors';
import { EmailPasswordPlugin } from './plugins/emailpassword';
import { MultisessionPlugin } from './plugins/multisession';
import type {
  SessionInfo,
  ListSessionsResponse,
  GetCurrentSessionResponse,
  DeleteSessionResponse,
  DeleteAllSessionsResponse,
} from './plugins/multisession/types';

export type { SessionInfo, ListSessionsResponse, GetCurrentSessionResponse, DeleteSessionResponse, DeleteAllSessionsResponse };

interface ClientInterface {
  baseURL: string;
  fetchOptions: RequestInit;
  getSessionToken: () => string | null;
}

export class GoauthClient {
  private baseURL: string;
  private fetchOptions: RequestInit;
  private sessionToken: string | null = null;

  emailPassword: EmailPasswordPlugin;
  multisession: MultisessionPlugin;

  constructor(config: GoauthClientConfig) {
    this.baseURL = config.baseURL.replace(/\/$/, '');
    this.fetchOptions = config.fetchOptions || {};
    this.emailPassword = new EmailPasswordPlugin({
      baseURL: this.baseURL,
      fetchOptions: this.fetchOptions,
      getSessionToken: () => this.sessionToken,
    });
    this.multisession = new MultisessionPlugin({
      baseURL: this.baseURL,
      fetchOptions: this.fetchOptions,
      getSessionToken: () => this.sessionToken,
    });
  }

  private getHeaders(includeAuth = true): HeadersInit {
    const headers: HeadersInit = {
      'Content-Type': 'application/json',
      ...this.fetchOptions.headers,
    };
    if (includeAuth && this.sessionToken) {
      return { ...headers, 'Authorization': `Bearer ${this.sessionToken}` };
    }
    return headers;
  }

  private async request<T>(
    method: string,
    path: string,
    body?: unknown,
    includeAuth = true
  ): Promise<T> {
    const url = `${this.baseURL}${path}`;
    const options: RequestInit = {
      ...this.fetchOptions,
      method,
      headers: this.getHeaders(includeAuth),
      credentials: 'include',
    };
    if (body) {
      options.body = JSON.stringify(body);
    }

    const res = await fetch(url, options);
    return handleResponse<T>(res);
  }

  async getSession(): Promise<GetSessionResponse> {
    return this.request<GetSessionResponse>('GET', '/session');
  }

  async signOut(): Promise<void> {
    await this.request('POST', '/sign-out');
    this.sessionToken = null;
  }

  setSession(token: string): void {
    this.sessionToken = token;
  }

  clearSession(): void {
    this.sessionToken = null;
  }

  getSessionToken(): string | null {
    return this.sessionToken;
  }

  async signUp(params: SignUpParams): Promise<SignUpResponse> {
    const session = await this.emailPassword.signUp(params);
    this.sessionToken = session.token;
    return session.user;
  }

  async signIn(params: SignInParams): Promise<SignInResponse> {
    const session = await this.emailPassword.signIn(params);
    this.sessionToken = session.token;
    return session;
  }

  async updateUser(params: UpdateUserParams): Promise<UpdateUserResponse> {
    return this.emailPassword.updateUser(params);
  }

  async changePassword(params: ChangePasswordParams): Promise<void> {
    return this.emailPassword.changePassword(params);
  }

  async forgotPassword(params: ForgotPasswordParams): Promise<void> {
    return this.emailPassword.forgotPassword(params);
  }

  async resetPassword(params: ResetPasswordParams): Promise<void> {
    return this.emailPassword.resetPassword(params);
  }

  async sendVerificationEmail(params: SendVerificationEmailParams): Promise<void> {
    return this.emailPassword.sendVerificationEmail(params);
  }

  async verifyEmail(params: VerifyEmailParams): Promise<User> {
    return this.emailPassword.verifyEmail(params);
  }

  async changeEmail(params: ChangeEmailParams): Promise<ChangeEmailResponse> {
    return this.emailPassword.changeEmail(params);
  }

  async verifyEmailChange(params: VerifyEmailChangeParams): Promise<User> {
    return this.emailPassword.verifyEmailChange(params);
  }

  async deleteAccount(params: DeleteAccountParams): Promise<DeleteAccountResponse> {
    return this.emailPassword.deleteAccount(params);
  }
}

interface VerifyEmailChangeParams {
  token: string;
}