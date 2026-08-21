const AUTH_ENDPOINT = "http://localhost:8080/auth";

export type AuthUser = {
  email: string;
  username: string;
};

export type AuthResult =
  | { ok: true; user: AuthUser }
  | { ok: false; error: string };

function isAuthUser(value: unknown): value is AuthUser {
  if (!value || typeof value !== "object") {
    return false;
  }

  const user = value as Record<string, unknown>;

  return (
    typeof user.email === "string" && typeof user.username === "string"
  );
}

async function requestAuth(
  path: string,
  body: Record<string, string>,
  getErrorMessage: (response: Response) => Promise<string>,
): Promise<AuthResult> {
  let response: Response;

  try {
    response = await fetch(`${AUTH_ENDPOINT}/${path}`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      credentials: "include",
      body: JSON.stringify(body),
    });
  } catch {
    return {
      ok: false,
      error: "Unable to reach the authentication service.",
    };
  }

  if (!response.ok) {
    return { ok: false, error: await getErrorMessage(response) };
  }

  try {
    const data: unknown = await response.json();

    if (!isAuthUser(data)) {
      throw new Error("invalid");
    }

    return { ok: true, user: data };
  } catch {
    return {
      ok: false,
      error: "The authentication service returned an invalid response.",
    };
  }
}

export function login(identifier: string, password: string): Promise<AuthResult> {
  return requestAuth(
    "login",
    { identifier, password },
    async () => "Invalid email/username or password.",
  );
}

export function register(
  username: string,
  email: string,
  password: string,
): Promise<AuthResult> {
  return requestAuth(
    "register",
    { username, email, password },
    async (response) =>
      (await response.text()) || "Unable to create your account.",
  );
}

export async function refreshSession(): Promise<AuthResult> {
  const response = await fetch(`${AUTH_ENDPOINT}/refresh`, {
    credentials: "include",
    method: "POST",
  }).catch(() => null);

  if (!response?.ok) {
    return { ok: false, error: "Not signed in." };
  }

  try {
    const data: unknown = await response.json();

    if (!isAuthUser(data)) {
      throw new Error("invalid");
    }

    return { ok: true, user: data };
  } catch {
    return {
      ok: false,
      error: "The authentication service returned an invalid response.",
    };
  }
}

export async function logout(): Promise<void> {
  await fetch(`${AUTH_ENDPOINT}/logout`, {
    credentials: "include",
    method: "POST",
  }).catch(() => undefined);
}
