import { useState } from "react";
import type { FormEvent } from "react";
import { Link } from "react-router-dom";

import { AuthCard } from "@/components/features/AuthCard";
import { AuthField } from "@/components/features/AuthField";
import { PasswordField } from "@/components/features/PasswordField";
import { validateIdentifier } from "@/lib/validation";

const LOGIN_NOTICE =
  "Login will be connected when the authentication endpoints are added.";

type LoginErrors = {
  identifier?: string | null;
  password?: string | null;
};

export function LoginPage() {
  const [identifier, setIdentifier] = useState("");
  const [password, setPassword] = useState("");
  const [errors, setErrors] = useState<LoginErrors>({});
  const [notice, setNotice] = useState<string | null>(null);

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    const nextErrors: LoginErrors = {
      identifier: validateIdentifier(identifier),
      password: password ? null : "Enter your password.",
    };

    setErrors(nextErrors);
    setNotice(
      nextErrors.identifier || nextErrors.password ? null : LOGIN_NOTICE,
    );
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
      {notice ? (
        <p
          className="mb-4 rounded-lg border border-border bg-muted p-3 text-sm text-muted-foreground"
          role="status"
        >
          {notice}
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
          type="submit"
        >
          Log in
        </button>
      </form>
    </AuthCard>
  );
}
