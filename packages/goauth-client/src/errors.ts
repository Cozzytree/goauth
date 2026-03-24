import { AuthError } from './types';

export class GoauthError extends Error {
  status: number;
  code?: string;

  constructor(message: string, status: number = 500, code?: string) {
    super(message);
    this.name = 'GoauthError';
    this.status = status;
    this.code = code;
  }

  static fromResponse(res: Response): GoauthError {
    const message = res.headers.get('content-type')?.includes('application/json')
      ? res.json().then((j) => j.error || j.message || 'Unknown error').catch(() => res.statusText)
      : Promise.resolve(res.statusText);

    return new GoauthError(message, res.status, `ERR_${res.status}`);
  }
}

export class InvalidCredentialsError extends GoauthError {
  constructor(message = 'Invalid email or password') {
    super(message, 401, 'INVALID_CREDENTIALS');
    this.name = 'InvalidCredentialsError';
  }
}

export class UserAlreadyExistsError extends GoauthError {
  constructor(message = 'User already exists') {
    super(message, 400, 'USER_ALREADY_EXISTS');
    this.name = 'UserAlreadyExistsError';
  }
}

export class InvalidTokenError extends GoauthError {
  constructor(message = 'Invalid or expired token') {
    super(message, 400, 'INVALID_TOKEN');
    this.name = 'InvalidTokenError';
  }
}

export class UnauthorizedError extends GoauthError {
  constructor(message = 'Unauthorized') {
    super(message, 401, 'UNAUTHORIZED');
    this.name = 'UnauthorizedError';
  }
}

export class RateLimitError extends GoauthError {
  constructor(message = 'Too many requests') {
    super(message, 429, 'RATE_LIMITED');
    this.name = 'RateLimitError';
  }
}

export function handleResponse<T>(res: Response): Promise<T> {
  if (res.status === 401) {
    throw new UnauthorizedError();
  }
  if (res.status === 429) {
    throw new RateLimitError();
  }
  if (res.status === 400) {
    return res.json().then((j) => {
      if (j.error?.includes('already exists')) {
        throw new UserAlreadyExistsError(j.error);
      }
      if (j.error?.includes('invalid') || j.error?.includes('expired')) {
        throw new InvalidTokenError(j.error);
      }
      throw new GoauthError(j.error || 'Bad request', 400);
    });
  }
  if (!res.ok) {
    throw GoauthError.fromResponse(res);
  }
  if (res.status === 204 || res.headers.get('content-length') === '0') {
    return Promise.resolve(undefined as T);
  }
  return res.json();
}