export interface User {
  id: string;
  email: string;
  emailVerified: boolean;
  createdAt: string;
  updatedAt: string;
  metadata?: Record<string, unknown>;
}

export interface Session {
  token: string;
  expiresAt: string;
  user: User;
}

export interface SignUpParams {
  email: string;
  password: string;
  name?: string;
}

export interface SignInParams {
  email: string;
  password: string;
}

export interface ChangePasswordParams {
  currentPassword: string;
  newPassword: string;
}

export interface ForgotPasswordParams {
  email: string;
}

export interface ResetPasswordParams {
  token: string;
  password: string;
}

export interface SendVerificationEmailParams {
  email: string;
}

export interface VerifyEmailParams {
  token: string;
}

export interface UpdateUserParams {
  email?: string;
  name?: string;
  metadata?: Record<string, unknown>;
}

export interface ChangeEmailParams {
  email: string;
}

export interface VerifyEmailChangeParams {
  token: string;
}

export interface DeleteAccountParams {
  password: string;
}

export interface AuthError {
  status: number;
  message: string;
  code?: string;
}

export type SignUpResponse = User;
export type SignInResponse = Session;
export type GetSessionResponse = Session;
export type UpdateUserResponse = User;
export type ChangeEmailResponse = { message: string };
export type DeleteAccountResponse = { message: string };

export interface GoauthClientConfig {
  baseURL: string;
  fetchOptions?: RequestInit;
}