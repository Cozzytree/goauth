// src/errors.ts
var GoauthError = class _GoauthError extends Error {
  constructor(message, status = 500, code) {
    super(message);
    this.name = "GoauthError";
    this.status = status;
    this.code = code;
  }
  static fromResponse(res) {
    const message = res.headers.get("content-type")?.includes("application/json") ? res.json().then((j) => j.error || j.message || "Unknown error").catch(() => res.statusText) : Promise.resolve(res.statusText);
    return new _GoauthError(message, res.status, `ERR_${res.status}`);
  }
};
var UserAlreadyExistsError = class extends GoauthError {
  constructor(message = "User already exists") {
    super(message, 400, "USER_ALREADY_EXISTS");
    this.name = "UserAlreadyExistsError";
  }
};
var InvalidTokenError = class extends GoauthError {
  constructor(message = "Invalid or expired token") {
    super(message, 400, "INVALID_TOKEN");
    this.name = "InvalidTokenError";
  }
};
var UnauthorizedError = class extends GoauthError {
  constructor(message = "Unauthorized") {
    super(message, 401, "UNAUTHORIZED");
    this.name = "UnauthorizedError";
  }
};
var RateLimitError = class extends GoauthError {
  constructor(message = "Too many requests") {
    super(message, 429, "RATE_LIMITED");
    this.name = "RateLimitError";
  }
};
function handleResponse(res) {
  if (res.status === 401) {
    throw new UnauthorizedError();
  }
  if (res.status === 429) {
    throw new RateLimitError();
  }
  if (res.status === 400) {
    return res.json().then((j) => {
      if (j.error?.includes("already exists")) {
        throw new UserAlreadyExistsError(j.error);
      }
      if (j.error?.includes("invalid") || j.error?.includes("expired")) {
        throw new InvalidTokenError(j.error);
      }
      throw new GoauthError(j.error || "Bad request", 400);
    });
  }
  if (!res.ok) {
    throw GoauthError.fromResponse(res);
  }
  if (res.status === 204 || res.headers.get("content-length") === "0") {
    return Promise.resolve(void 0);
  }
  return res.json();
}

// src/plugins/emailpassword.ts
var GoauthClientInternal = class {
  constructor(baseURL, fetchOptions) {
    this.baseURL = baseURL;
    this.fetchOptions = fetchOptions;
  }
  getHeaders(includeAuth = true) {
    const headers = {
      "Content-Type": "application/json",
      ...this.fetchOptions.headers
    };
    return headers;
  }
  async request(method, path, body, includeAuth = true) {
    const url = `${this.baseURL}${path}`;
    const options = {
      ...this.fetchOptions,
      method,
      credentials: "include",
      headers: this.getHeaders(includeAuth)
    };
    if (body) {
      options.body = JSON.stringify(body);
    }
    const res = await fetch(url, options);
    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: "Unknown error" }));
      throw new Error(error.error || `HTTP ${res.status}`);
    }
    return res.json();
  }
};
var EmailPasswordPlugin = class {
  constructor(parent) {
    this.parent = parent;
    this.client = new GoauthClientInternal(parent.baseURL, parent.fetchOptions);
  }
  async authRequest(method, path, body) {
    const token = this.parent.getSessionToken();
    const url = `${this.parent.baseURL}${path}`;
    const options = {
      ...this.parent.fetchOptions,
      method,
      credentials: "include",
      headers: {
        "Content-Type": "application/json",
        ...this.parent.fetchOptions.headers,
        ...token ? { "Authorization": `Bearer ${token}` } : {}
      }
    };
    if (body) {
      options.body = JSON.stringify(body);
    }
    const res = await fetch(url, options);
    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: "Unknown error" }));
      throw new Error(error.error || `HTTP ${res.status}`);
    }
    return res.json();
  }
  async signUp(params) {
    return this.authRequest("POST", "/sign-up/email", params);
  }
  async signIn(params) {
    return this.authRequest("POST", "/sign-in/email", params);
  }
  async signOut() {
    await this.authRequest("POST", "/sign-out");
  }
  async updateUser(params) {
    return this.authRequest("PATCH", "/update-user", params);
  }
  async changePassword(params) {
    await this.authRequest("POST", "/change-password", params);
  }
  async forgotPassword(params) {
    await this.client.request("POST", "/forgot-password", params, false);
  }
  async resetPassword(params) {
    await this.client.request("POST", "/reset-password", params, false);
  }
  async sendVerificationEmail(params) {
    await this.authRequest("POST", "/send-verification-email", params);
  }
  async verifyEmail(params) {
    return this.client.request("GET", `/verify-email?token=${encodeURIComponent(params.token)}`, void 0, false);
  }
  async changeEmail(params) {
    return this.authRequest("POST", "/change-email", params);
  }
  async verifyEmailChange(params) {
    return this.client.request("GET", `/verify-email-change?token=${encodeURIComponent(params.token)}`, void 0, false);
  }
  async deleteAccount(params) {
    return this.authRequest("POST", "/delete-account", params);
  }
};

// src/plugins/multisession/index.ts
var MultisessionClientInternal = class {
  constructor(baseURL, fetchOptions) {
    this.baseURL = baseURL;
    this.fetchOptions = fetchOptions;
  }
  getHeaders() {
    return {
      "Content-Type": "application/json",
      ...this.fetchOptions.headers
    };
  }
  async request(method, path, includeAuth = true) {
    const url = `${this.baseURL}${path}`;
    const options = {
      ...this.fetchOptions,
      method,
      credentials: "include",
      headers: this.getHeaders()
    };
    const res = await fetch(url, options);
    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: "Unknown error" }));
      throw new Error(error.error || `HTTP ${res.status}`);
    }
    return res.json();
  }
};
var MultisessionPlugin = class {
  constructor(parent) {
    this.parent = parent;
    this.client = new MultisessionClientInternal(parent.baseURL, parent.fetchOptions);
  }
  async listSessions() {
    const token = this.parent.getSessionToken();
    const url = `${this.parent.baseURL}/sessions`;
    const options = {
      ...this.parent.fetchOptions,
      method: "GET",
      credentials: "include",
      headers: {
        "Content-Type": "application/json",
        ...this.parent.fetchOptions.headers,
        ...token ? { "Authorization": `Bearer ${token}` } : {}
      }
    };
    const res = await fetch(url, options);
    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: "Unknown error" }));
      throw new Error(error.error || `HTTP ${res.status}`);
    }
    return res.json();
  }
  async getCurrentSession() {
    const token = this.parent.getSessionToken();
    const url = `${this.parent.baseURL}/sessions/me`;
    const options = {
      ...this.parent.fetchOptions,
      method: "GET",
      credentials: "include",
      headers: {
        "Content-Type": "application/json",
        ...this.parent.fetchOptions.headers,
        ...token ? { "Authorization": `Bearer ${token}` } : {}
      }
    };
    const res = await fetch(url, options);
    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: "Unknown error" }));
      throw new Error(error.error || `HTTP ${res.status}`);
    }
    return res.json();
  }
  async deleteAllOtherSessions() {
    const token = this.parent.getSessionToken();
    const url = `${this.parent.baseURL}/sessions`;
    const options = {
      ...this.parent.fetchOptions,
      method: "DELETE",
      credentials: "include",
      headers: {
        "Content-Type": "application/json",
        ...this.parent.fetchOptions.headers,
        ...token ? { "Authorization": `Bearer ${token}` } : {}
      }
    };
    const res = await fetch(url, options);
    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: "Unknown error" }));
      throw new Error(error.error || `HTTP ${res.status}`);
    }
    return res.json();
  }
  async deleteCurrentSession() {
    const token = this.parent.getSessionToken();
    const url = `${this.parent.baseURL}/sessions/me`;
    const options = {
      ...this.parent.fetchOptions,
      method: "DELETE",
      credentials: "include",
      headers: {
        "Content-Type": "application/json",
        ...this.parent.fetchOptions.headers,
        ...token ? { "Authorization": `Bearer ${token}` } : {}
      }
    };
    const res = await fetch(url, options);
    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: "Unknown error" }));
      throw new Error(error.error || `HTTP ${res.status}`);
    }
    return res.json();
  }
  async deleteSession(sessionId) {
    const token = this.parent.getSessionToken();
    const url = `${this.parent.baseURL}/sessions/${encodeURIComponent(sessionId)}`;
    const options = {
      ...this.parent.fetchOptions,
      method: "DELETE",
      credentials: "include",
      headers: {
        "Content-Type": "application/json",
        ...this.parent.fetchOptions.headers,
        ...token ? { "Authorization": `Bearer ${token}` } : {}
      }
    };
    const res = await fetch(url, options);
    if (!res.ok) {
      const error = await res.json().catch(() => ({ error: "Unknown error" }));
      throw new Error(error.error || `HTTP ${res.status}`);
    }
    return res.json();
  }
};

// src/index.ts
var GoauthClient = class {
  constructor(config) {
    this.sessionToken = null;
    this.baseURL = config.baseURL.replace(/\/$/, "");
    this.fetchOptions = config.fetchOptions || {};
    this.emailPassword = new EmailPasswordPlugin({
      baseURL: this.baseURL,
      fetchOptions: this.fetchOptions,
      getSessionToken: () => this.sessionToken
    });
    this.multisession = new MultisessionPlugin({
      baseURL: this.baseURL,
      fetchOptions: this.fetchOptions,
      getSessionToken: () => this.sessionToken
    });
  }
  getHeaders(includeAuth = true) {
    const headers = {
      "Content-Type": "application/json",
      ...this.fetchOptions.headers
    };
    if (includeAuth && this.sessionToken) {
      return { ...headers, "Authorization": `Bearer ${this.sessionToken}` };
    }
    return headers;
  }
  async request(method, path, body, includeAuth = true) {
    const url = `${this.baseURL}${path}`;
    const options = {
      ...this.fetchOptions,
      method,
      headers: this.getHeaders(includeAuth),
      credentials: "include"
    };
    if (body) {
      options.body = JSON.stringify(body);
    }
    const res = await fetch(url, options);
    return handleResponse(res);
  }
  async getSession() {
    return this.request("GET", "/session");
  }
  async signOut() {
    await this.request("POST", "/sign-out");
    this.sessionToken = null;
  }
  setSession(token) {
    this.sessionToken = token;
  }
  clearSession() {
    this.sessionToken = null;
  }
  getSessionToken() {
    return this.sessionToken;
  }
  async signUp(params) {
    const session = await this.emailPassword.signUp(params);
    this.sessionToken = session.token;
    return session.user;
  }
  async signIn(params) {
    const session = await this.emailPassword.signIn(params);
    this.sessionToken = session.token;
    return session;
  }
  async updateUser(params) {
    return this.emailPassword.updateUser(params);
  }
  async changePassword(params) {
    return this.emailPassword.changePassword(params);
  }
  async forgotPassword(params) {
    return this.emailPassword.forgotPassword(params);
  }
  async resetPassword(params) {
    return this.emailPassword.resetPassword(params);
  }
  async sendVerificationEmail(params) {
    return this.emailPassword.sendVerificationEmail(params);
  }
  async verifyEmail(params) {
    return this.emailPassword.verifyEmail(params);
  }
  async changeEmail(params) {
    return this.emailPassword.changeEmail(params);
  }
  async verifyEmailChange(params) {
    return this.emailPassword.verifyEmailChange(params);
  }
  async deleteAccount(params) {
    return this.emailPassword.deleteAccount(params);
  }
};
export {
  GoauthClient
};
//# sourceMappingURL=index.js.map