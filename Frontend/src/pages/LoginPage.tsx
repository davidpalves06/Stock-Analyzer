import { useState } from "react";
import type { FormEvent } from "react";
import { Link, Navigate, useNavigate } from "react-router-dom";

import { AuthCard } from "@/components/features/AuthCard";
import { AuthField } from "@/components/features/AuthField";
import { PasswordField } from "@/components/features/PasswordField";
import { useAuth } from "@/lib/auth-context";
import { validateIdentifier } from "@/lib/validation";

type LoginErrors = {
  identifier?: string | null;
  password?: string | null;
};

export function LoginPage() {
  const navigate = useNavigate();
  const { signIn, status } = useAuth();
  const [identifier, setIdentifier] = useState("");
  const [password, setPassword] = useState("");
  const [errors, setErrors] = useState<LoginErrors>({});
  const [error, setError] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  async function submitLogin() {
    setIsSubmitting(true);
    setError(null);

    const result = await signIn(identifier.trim(), password);

    setIsSubmitting(false);

    if (result.ok) {
      navigate("/", { replace: true });
      return;
    }

    setError(result.error);
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    const nextErrors: LoginErrors = {
      identifier: validateIdentifier(identifier),
      password: password ? null : "Enter your password.",
    };

    setErrors(nextErrors);

    if (nextErrors.identifier || nextErrors.password) {
      setError(null);
      return;
    }

    void submitLogin();
  }

  if (status === "authenticated") {
    return <Navigate replace to="/" />;
  }

  return (
    <AuthCard
      description="Access your portfolio and company analyses."
      footer={
        <>
          New here?{" "}
          <Link
            className="rounded font-medium text-primary underline-offset-4 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            to="/register"
          >
            Create an account
          </Link>
        </>
      }
      title="Log in"
      titleId="login-title"
    >
      {error ? (
        <p
          className="mb-4 rounded-lg border border-destructive/40 bg-destructive/10 p-3 text-sm text-destructive"
          role="alert"
        >
          {error}
        </p>
      ) : null}
      <form className="space-y-4" noValidate onSubmit={handleSubmit}>
        <AuthField
          autoComplete="username"
          error={errors.identifier}
          id="login-identifier"
          label="Email or username"
          onChange={(value) => {
            setIdentifier(value);
            if (errors.identifier) {
              setErrors((current) => ({ ...current, identifier: undefined }));
            }
          }}
          value={identifier}
        />
        <PasswordField
          autoComplete="current-password"
          error={errors.password}
          id="login-password"
          label="Password"
          onChange={(value) => {
            setPassword(value);
            if (errors.password) {
              setErrors((current) => ({ ...current, password: undefined }));
            }
          }}
          value={password}
        />
        <button
          className="min-h-11 w-full rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60"
          disabled={isSubmitting}
          type="submit"
        >
          {isSubmitting ? "Logging in…" : "Log in"}
        </button>
      </form>
    </AuthCard>
  );
}
