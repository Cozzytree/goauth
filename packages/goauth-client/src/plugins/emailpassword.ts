import {
  SignUpParams,
  SignInParams,
  SignUpResponse,
  SignInResponse,
  UpdateUserParams,
  UpdateUserResponse,
  ChangePasswordParams,
  ForgotPasswordParams,
  ResetPasswordParams,
  SendVerificationEmailParams,
  VerifyEmailParams,
  ChangeEmailParams,
  VerifyEmailChangeParams,
  DeleteAccountParams,
} from '../types';

class GoauthClientInternal {
  constructor(public baseURL: string, public fetchOptions: RequestInit) {}

  private getHeaders(includeAuth = true): HeadersInit {
    const headers: HeadersInit = {
      'Content-Type': 'application/json',
      ...this.fetchOptions.headers,
    };
    return headers;
  }

  async request<T>(
    method: string,
    path: string,
    body?: unknown,
    includeAuth = true
  ): Promise<T> {
    const url = `${this.baseURL}${path}`;
    const options: RequestInit = {
      ...this.fetchOptions,
      method,
      credentials: 'include',
      headers: this.getHeaders(includeAuth),
    };
    if (body) {
      options.body = JSON.stringify(body);
    }

    const res = await fetch(url, options);
    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: 'Unknown error' }));
      throw new Error(error.error || `HTTP ${res.status}`);
    }
    return res.json();
  }
}

export class EmailPasswordPlugin {
  private client: GoauthClientInternal;

  constructor(private parent: { baseURL: string; fetchOptions: RequestInit; getSessionToken: () => string | null }) {
    this.client = new GoauthClientInternal(parent.baseURL, parent.fetchOptions);
  }

  private async authRequest<T>(method: string, path: string, body?: unknown): Promise<T> {
    const token = this.parent.getSessionToken();
    const url = `${this.parent.baseURL}${path}`;
    const options: RequestInit = {
      ...this.parent.fetchOptions,
      method,
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
        ...this.parent.fetchOptions.headers,
        ...(token ? { 'Authorization': `Bearer ${token}` } : {}),
      },
    };
    if (body) {
      options.body = JSON.stringify(body);
    }

    const res = await fetch(url, options);
    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: 'Unknown error' }));
      throw new Error(error.error || `HTTP ${res.status}`);
    }
    return res.json();
  }

  async signUp(params: SignUpParams): Promise<SignInResponse> {
    return this.authRequest<SignInResponse>('POST', '/sign-up/email', params);
  }

  async signIn(params: SignInParams): Promise<SignInResponse> {
    return this.authRequest<SignInResponse>('POST', '/sign-in/email', params);
  }

  async signOut(): Promise<void> {
    await this.authRequest('POST', '/sign-out');
  }

  async updateUser(params: UpdateUserParams): Promise<UpdateUserResponse> {
    return this.authRequest<UpdateUserResponse>('PATCH', '/update-user', params);
  }

  async changePassword(params: ChangePasswordParams): Promise<void> {
    await this.authRequest('POST', '/change-password', params);
  }

  async forgotPassword(params: ForgotPasswordParams): Promise<void> {
    await this.client.request('POST', '/forgot-password', params, false);
  }

  async resetPassword(params: ResetPasswordParams): Promise<void> {
    await this.client.request('POST', '/reset-password', params, false);
  }

  async sendVerificationEmail(params: SendVerificationEmailParams): Promise<void> {
    await this.authRequest('POST', '/send-verification-email', params);
  }

  async verifyEmail(params: VerifyEmailParams): Promise<any> {
    return this.client.request('GET', `/verify-email?token=${encodeURIComponent(params.token)}`, undefined, false);
  }

  async changeEmail(params: ChangeEmailParams): Promise<{ message: string }> {
    return this.authRequest<{ message: string }>('POST', '/change-email', params);
  }

  async verifyEmailChange(params: VerifyEmailChangeParams): Promise<any> {
    return this.client.request('GET', `/verify-email-change?token=${encodeURIComponent(params.token)}`, undefined, false);
  }

  async deleteAccount(params: DeleteAccountParams): Promise<{ message: string }> {
    return this.authRequest<{ message: string }>('POST', '/delete-account', params);
  }
}