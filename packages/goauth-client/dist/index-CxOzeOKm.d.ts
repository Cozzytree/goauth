interface User {
    id: string;
    email: string;
    emailVerified: boolean;
    createdAt: string;
    updatedAt: string;
    metadata?: Record<string, unknown>;
}
interface Session {
    token: string;
    expiresAt: string;
    user: User;
}
interface SignUpParams {
    email: string;
    password: string;
    name?: string;
}
interface SignInParams {
    email: string;
    password: string;
}
interface ChangePasswordParams {
    currentPassword: string;
    newPassword: string;
}
interface ForgotPasswordParams {
    email: string;
}
interface ResetPasswordParams {
    token: string;
    password: string;
}
interface SendVerificationEmailParams {
    email: string;
}
interface VerifyEmailParams {
    token: string;
}
interface UpdateUserParams {
    email?: string;
    name?: string;
    metadata?: Record<string, unknown>;
}
interface ChangeEmailParams {
    email: string;
}
interface VerifyEmailChangeParams$1 {
    token: string;
}
interface DeleteAccountParams {
    password: string;
}
type SignUpResponse = User;
type SignInResponse = Session;
type GetSessionResponse = Session;
type UpdateUserResponse = User;
type ChangeEmailResponse = {
    message: string;
};
type DeleteAccountResponse = {
    message: string;
};
interface GoauthClientConfig {
    baseURL: string;
    fetchOptions?: RequestInit;
}

declare class EmailPasswordPlugin {
    private parent;
    private client;
    constructor(parent: {
        baseURL: string;
        fetchOptions: RequestInit;
        getSessionToken: () => string | null;
    });
    private authRequest;
    signUp(params: SignUpParams): Promise<SignInResponse>;
    signIn(params: SignInParams): Promise<SignInResponse>;
    signOut(): Promise<void>;
    updateUser(params: UpdateUserParams): Promise<UpdateUserResponse>;
    changePassword(params: ChangePasswordParams): Promise<void>;
    forgotPassword(params: ForgotPasswordParams): Promise<void>;
    resetPassword(params: ResetPasswordParams): Promise<void>;
    sendVerificationEmail(params: SendVerificationEmailParams): Promise<void>;
    verifyEmail(params: VerifyEmailParams): Promise<any>;
    changeEmail(params: ChangeEmailParams): Promise<{
        message: string;
    }>;
    verifyEmailChange(params: VerifyEmailChangeParams$1): Promise<any>;
    deleteAccount(params: DeleteAccountParams): Promise<{
        message: string;
    }>;
}

interface SessionInfo {
    id: string;
    ipAddress: string;
    userAgent: string;
    createdAt: string;
    expiresAt: string;
    isCurrent: boolean;
}
interface ListSessionsResponse {
    sessions: SessionInfo[];
    count: number;
}
interface GetCurrentSessionResponse {
    session: SessionInfo;
    user: User;
}
interface DeleteSessionResponse {
    message: string;
    session?: {
        id: string;
    };
}
interface DeleteAllSessionsResponse {
    message: string;
    deletedCount: number;
    currentSession: string;
}

declare class MultisessionPlugin {
    private parent;
    private client;
    constructor(parent: {
        baseURL: string;
        fetchOptions: RequestInit;
        getSessionToken: () => string | null;
    });
    listSessions(): Promise<ListSessionsResponse>;
    getCurrentSession(): Promise<GetCurrentSessionResponse>;
    deleteAllOtherSessions(): Promise<DeleteAllSessionsResponse>;
    deleteCurrentSession(): Promise<DeleteSessionResponse>;
    deleteSession(sessionId: string): Promise<DeleteSessionResponse>;
}

declare class GoauthClient {
    private baseURL;
    private fetchOptions;
    private sessionToken;
    emailPassword: EmailPasswordPlugin;
    multisession: MultisessionPlugin;
    constructor(config: GoauthClientConfig);
    private getHeaders;
    private request;
    getSession(): Promise<GetSessionResponse>;
    signOut(): Promise<void>;
    setSession(token: string): void;
    clearSession(): void;
    getSessionToken(): string | null;
    signUp(params: SignUpParams): Promise<SignUpResponse>;
    signIn(params: SignInParams): Promise<SignInResponse>;
    updateUser(params: UpdateUserParams): Promise<UpdateUserResponse>;
    changePassword(params: ChangePasswordParams): Promise<void>;
    forgotPassword(params: ForgotPasswordParams): Promise<void>;
    resetPassword(params: ResetPasswordParams): Promise<void>;
    sendVerificationEmail(params: SendVerificationEmailParams): Promise<void>;
    verifyEmail(params: VerifyEmailParams): Promise<User>;
    changeEmail(params: ChangeEmailParams): Promise<ChangeEmailResponse>;
    verifyEmailChange(params: VerifyEmailChangeParams): Promise<User>;
    deleteAccount(params: DeleteAccountParams): Promise<DeleteAccountResponse>;
}
interface VerifyEmailChangeParams {
    token: string;
}

export { type DeleteAccountResponse as D, GoauthClient as G, type ListSessionsResponse as L, type Session as S, type User as U, type DeleteAllSessionsResponse as a, type DeleteSessionResponse as b, type GetCurrentSessionResponse as c, type SignInParams as d, type SignUpParams as e, type UpdateUserParams as f, type SessionInfo as g };
