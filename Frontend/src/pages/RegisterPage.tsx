import { useState } from "react";
import type { FormEvent } from "react";
import { Link, Navigate, useNavigate } from "react-router-dom";

import { AuthCard } from "@/components/features/AuthCard";
import { AuthField } from "@/components/features/AuthField";
import { PasswordField } from "@/components/features/PasswordField";
import { useAuth } from "@/lib/auth-context";
import {
  PASSWORD_MAX_LENGTH,
  PASSWORD_MIN_LENGTH,
  validateEmail,
  validatePassword,
  validatePasswordConfirmation,
  validateUsername,
} from "@/lib/validation";

type RegisterErrors = {
  username?: string | null;
  email?: string | null;
  password?: string | null;
  confirmPassword?: string | null;
};

type RegisterField = keyof RegisterErrors;

export function RegisterPage() {
  const navigate = useNavigate();
  const { signUp, status } = useAuth();
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [errors, setErrors] = useState<RegisterErrors>({});
  const [error, setError] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  function validateField(field: RegisterField, value: string): string | null {
    switch (field) {
      case "username":
        return validateUsername(value);
      case "email":
        return validateEmail(value);
      case "password":
        return validatePassword(value);
      case "confirmPassword":
        return validatePasswordConfirmation(value, password);
    }
  }

  function handleChange(field: RegisterField, value: string) {
    const setters: Record<
      RegisterField,
      (value: string) => void
    > = {
      username: setUsername,
      email: setEmail,
      password: setPassword,
      confirmPassword: setConfirmPassword,
    };

    setters[field](value);

    if (errors[field]) {
      setErrors((current) => ({
        ...current,
        [field]: validateField(field, value),
      }));
    }
  }

  function handleBlur(field: RegisterField, value: string) {
    setErrors((current) => ({
      ...current,
      [field]: validateField(field, value),
    }));
  }

  async function submitRegistration() {
    setIsSubmitting(true);
    setError(null);

    const result = await signUp(
      username.trim(),
      email.trim(),
      password,
    );

    setIsSubmitting(false);

    if (result.ok) {
      navigate("/", { replace: true });
      return;
    }

    setError(result.error);
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    const nextErrors: RegisterErrors = {
      username: validateField("username", username),
      email: validateField("email", email),
      password: validateField("password", password),
      confirmPassword: validateField("confirmPassword", confirmPassword),
    };

    setErrors(nextErrors);

    if (
      nextErrors.username ||
      nextErrors.email ||
      nextErrors.password ||
      nextErrors.confirmPassword
    ) {
      setError(null);
      return;
    }

    void submitRegistration();
  }

  if (status === "authenticated") {
    return <Navigate replace to="/" />;
  }

  return (
    <AuthCard
      description="Create an account to track portfolios and analyze companies."
      footer={
        <>
          Already have an account?{" "}
          <Link
            className="rounded font-medium text-primary underline-offset-4 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            to="/login"
          >
            Log in
          </Link>
        </>
      }
      title="Create an account"
      titleId="register-title"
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
          error={errors.username}
          id="register-username"
          label="Username"
          onBlur={() => handleBlur("username", username)}
          onChange={(value) => handleChange("username", value)}
          placeholder="janedoe"
          value={username}
        />
        <AuthField
          autoComplete="email"
          error={errors.email}
          id="register-email"
          label="Email"
          onBlur={() => handleBlur("email", email)}
          onChange={(value) => handleChange("email", value)}
          placeholder="you@example.com"
          type="email"
          value={email}
        />
        <PasswordField
          autoComplete="new-password"
          error={errors.password}
          hint={`Use ${PASSWORD_MIN_LENGTH} to ${PASSWORD_MAX_LENGTH} characters, including an uppercase letter and a digit.`}
          id="register-password"
          label="Password"
          onBlur={() => handleBlur("password", password)}
          onChange={(value) => handleChange("password", value)}
          value={password}
        />
        <PasswordField
          autoComplete="new-password"
          error={errors.confirmPassword}
          id="register-confirm-password"
          label="Confirm password"
          onBlur={() => handleBlur("confirmPassword", confirmPassword)}
          onChange={(value) => handleChange("confirmPassword", value)}
          value={confirmPassword}
        />
        <button
          className="min-h-11 w-full rounded-lg bg-primary px-5 text-sm font-semibold text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60"
          disabled={isSubmitting}
          type="submit"
        >
          {isSubmitting ? "Creating account…" : "Create account"}
        </button>
      </form>
    </AuthCard>
  );
}
