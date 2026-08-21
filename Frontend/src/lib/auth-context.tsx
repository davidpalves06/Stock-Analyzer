import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";
import type { ReactNode } from "react";

import {
  login as loginRequest,
  logout as logoutRequest,
  refreshSession,
  register as registerRequest,
} from "@/lib/auth";
import type { AuthResult, AuthUser } from "@/lib/auth";

type AuthStatus = "loading" | "authenticated" | "guest";

type AuthContextValue = {
  status: AuthStatus;
  user: AuthUser | null;
  signIn: (identifier: string, password: string) => Promise<AuthResult>;
  signUp: (
    username: string,
    email: string,
    password: string,
  ) => Promise<AuthResult>;
  signOut: () => Promise<void>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [status, setStatus] = useState<AuthStatus>("loading");
  const [user, setUser] = useState<AuthUser | null>(null);

  useEffect(() => {
    let cancelled = false;

    void refreshSession().then((result) => {
      if (cancelled) {
        return;
      }

      if (result.ok) {
        setUser(result.user);
        setStatus("authenticated");
      } else {
        setStatus("guest");
      }
    });

    return () => {
      cancelled = true;
    };
  }, []);

  const signIn = useCallback(
    async (identifier: string, password: string) => {
      const result = await loginRequest(identifier, password);

      if (result.ok) {
        setUser(result.user);
        setStatus("authenticated");
      }

      return result;
    },
    [],
  );

  const signUp = useCallback(
    async (username: string, email: string, password: string) => {
      const result = await registerRequest(username, email, password);

      if (result.ok) {
        setUser(result.user);
        setStatus("authenticated");
      }

      return result;
    },
    [],
  );

  const signOut = useCallback(async () => {
    setUser(null);
    setStatus("guest");
    await logoutRequest();
    window.location.assign("/");
  }, []);

  const value = useMemo(
    () => ({ status, user, signIn, signUp, signOut }),
    [signIn, signOut, signUp, status, user],
  );

  return (
    <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
  );
}

export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext);

  if (!context) {
    throw new Error("useAuth must be used within an AuthProvider.");
  }

  return context;
}
