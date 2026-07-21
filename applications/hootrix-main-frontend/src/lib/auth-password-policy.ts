export type PasswordRuleStatus = {
  lengthOk: boolean;
  complexityOk: boolean;
};

export function checkPasswordRules(password: string): PasswordRuleStatus {
  const p = password;
  const lengthOk = p.length >= 8 && p.length <= 64;
  const complexityOk = /[a-zA-Z]/.test(p) && /[0-9]/.test(p);
  return { lengthOk, complexityOk };
}

export function passwordRulesMet(password: string): boolean {
  const { lengthOk, complexityOk } = checkPasswordRules(password);
  return lengthOk && complexityOk;
}

const USERNAME_RE = /^[a-zA-Z0-9_-]{3,32}$/;

export function isValidUsername(value: string): boolean {
  return USERNAME_RE.test(value.trim());
}

export function isValidEmail(value: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim());
}
