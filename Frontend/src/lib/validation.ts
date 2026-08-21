export const USERNAME_MIN_LENGTH = 7;
export const USERNAME_MAX_LENGTH = 20;
export const PASSWORD_MIN_LENGTH = 7;
export const PASSWORD_MAX_LENGTH = 20;

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export function validateIdentifier(value: string): string | null {
  const trimmed = value.trim();

  if (!trimmed) {
    return "Enter your email or username.";
  }

  if (trimmed.includes("@") && !EMAIL_PATTERN.test(trimmed)) {
    return "Enter a valid email address.";
  }

  return null;
}

export function validateUsername(value: string): string | null {
  const trimmed = value.trim();

  if (!trimmed) {
    return "Enter a username.";
  }

  if (
    trimmed.length < USERNAME_MIN_LENGTH ||
    trimmed.length > USERNAME_MAX_LENGTH
  ) {
    return `Username must be between ${USERNAME_MIN_LENGTH} and ${USERNAME_MAX_LENGTH} characters.`;
  }

  return null;
}

export function validateEmail(value: string): string | null {
  const trimmed = value.trim();

  if (!trimmed) {
    return "Enter your email address.";
  }

  if (!EMAIL_PATTERN.test(trimmed)) {
    return "Enter a valid email address.";
  }

  return null;
}

export function validatePassword(value: string): string | null {
  if (!value) {
    return "Create a password.";
  }

  if (
    value.length < PASSWORD_MIN_LENGTH ||
    value.length > PASSWORD_MAX_LENGTH
  ) {
    return `Password must be between ${PASSWORD_MIN_LENGTH} and ${PASSWORD_MAX_LENGTH} characters.`;
  }

  if (!/[A-Z]/.test(value)) {
    return "Password must contain at least one uppercase letter.";
  }

  if (!/\d/.test(value)) {
    return "Password must contain at least one digit.";
  }

  return null;
}

export function validatePasswordConfirmation(
  value: string,
  password: string,
): string | null {
  if (!value) {
    return "Confirm your password.";
  }

  if (value !== password) {
    return "Passwords do not match.";
  }

  return null;
}
