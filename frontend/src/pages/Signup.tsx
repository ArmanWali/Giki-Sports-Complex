import { useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router-dom";
import { ArrowLeft, AlertCircle, ShieldCheck, UserPlus } from "lucide-react";
import { useAuth } from "../context/AuthContext";
import { ApiError } from "../api";
import { Navbar } from "../components/Navbar";
import { Footer } from "../components/Footer";
import { PasswordInput } from "../components/PasswordInput";
import { usePageTitle } from "../components/ScrollManager";

// Mirrors backend limits in internal/authentication/signup.go.
const MIN_PASSWORD = 8;
const MAX_PASSWORD = 1024;
const MAX_NAME = 100;
const MAX_EMAIL = 255;
const EMAIL_PATTERN = /^[^\s@<>]+@[^\s@<>]+\.[^\s@<>]+$/;
export const ALLOWED_SIGNUP_DOMAIN = "giki.edu.pk";

type Field = "displayName" | "email" | "password" | "confirmPassword";
type FieldErrors = Partial<Record<Field, string>>;

const inputClass =
  "w-full rounded-lg border border-[var(--color-border)] bg-[var(--color-card)] px-3.5 py-3 text-base text-[var(--color-ink)] placeholder:text-gray-400 focus:border-[var(--color-gold)] focus:outline-none focus:ring-1 focus:ring-[var(--color-gold)] disabled:bg-gray-50 disabled:text-gray-500";
const labelClass =
  "block text-sm font-semibold text-[var(--color-ink)] mb-1.5";

export function validateSignupForm(values: Record<Field, string>): FieldErrors {
  const errors: FieldErrors = {};
  const name = values.displayName.trim();
  const email = values.email.trim();

  if (!name) errors.displayName = "Full name is required";
  else if (name.length > MAX_NAME) errors.displayName = `Full name must be at most ${MAX_NAME} characters`;

  if (!email) errors.email = "Email address is required";
  else if (email.length > MAX_EMAIL) errors.email = `Email address must be at most ${MAX_EMAIL} characters`;
  else if (!EMAIL_PATTERN.test(email)) errors.email = "Enter a valid email address";
  else if (!email.toLowerCase().endsWith(`@${ALLOWED_SIGNUP_DOMAIN}`))
    errors.email = `Use your GIKI email address (@${ALLOWED_SIGNUP_DOMAIN})`;

  // Passwords are never trimmed.
  if (!values.password) errors.password = "Password is required";
  else if (values.password.length < MIN_PASSWORD) errors.password = `Password must be at least ${MIN_PASSWORD} characters`;
  else if (new TextEncoder().encode(values.password).length > MAX_PASSWORD) errors.password = "Password is too long";

  if (!values.confirmPassword) errors.confirmPassword = "Please confirm your password";
  else if (values.confirmPassword !== values.password) errors.confirmPassword = "Passwords do not match";

  return errors;
}

export function Signup() {
  usePageTitle("Create account");
  const navigate = useNavigate();
  const { user, signup, logout } = useAuth();

  const [values, setValues] = useState<Record<Field, string>>({
    displayName: "",
    email: "",
    password: "",
    confirmPassword: "",
  });
  const [errors, setErrors] = useState<FieldErrors>({});
  const [serverError, setServerError] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const update = (field: Field) => (e: React.ChangeEvent<HTMLInputElement>) => {
    setValues((v) => ({ ...v, [field]: e.target.value }));
    if (errors[field]) setErrors((prev) => ({ ...prev, [field]: undefined }));
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (isSubmitting) return;

    const found = validateSignupForm(values);
    if (Object.keys(found).length > 0) {
      setErrors(found);
      return;
    }

    setErrors({});
    setServerError(null);
    setIsSubmitting(true);
    try {
      await signup({
        displayName: values.displayName.trim(),
        email: values.email.trim(),
        password: values.password,
      });
      navigate("/", { replace: true });
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.status === 409) {
          setErrors({ email: "An account with this email already exists. Try signing in instead." });
        } else if (err.status === 429) {
          setServerError("Too many attempts. Please wait a moment before trying again.");
        } else if (err.status === 503) {
          setServerError("The service is busy or temporarily unavailable. Please retry shortly.");
        } else if (err.status === 400) {
          setServerError(err.message || "Some details are not valid. Please review the form.");
        } else {
          setServerError("Sign up failed due to a server error. Please try again.");
        }
      } else {
        setServerError("Network error: unable to reach the server. Please check your connection.");
      }
    } finally {
      setIsSubmitting(false);
    }
  };

  const fields: Array<{
    name: Field;
    label: string;
    type: string;
    autoComplete: string;
    placeholder: string;
    maxLength: number;
  }> = [
    { name: "displayName", label: "Full name", type: "text", autoComplete: "name", placeholder: "e.g. Ali Khan", maxLength: MAX_NAME },
    { name: "email", label: "GIKI email address", type: "email", autoComplete: "email", placeholder: "e.g. u2023001@giki.edu.pk", maxLength: MAX_EMAIL },
    { name: "password", label: "Password", type: "password", autoComplete: "new-password", placeholder: `At least ${MIN_PASSWORD} characters`, maxLength: MAX_PASSWORD },
    { name: "confirmPassword", label: "Confirm password", type: "password", autoComplete: "new-password", placeholder: "Re-enter your password", maxLength: MAX_PASSWORD },
  ];

  return (
    <div className="min-h-screen bg-[var(--color-bg)] flex flex-col justify-between">
      <Navbar />

      <main id="main" className="mx-auto flex w-full max-w-md flex-col px-6 py-12">
        <div className="rounded-2xl border border-[var(--color-border)] bg-[var(--color-card)] p-6 sm:p-8 shadow-sm">
          <div className="text-center mb-6">
            <img src="/giki-logo.png" alt="GIKI crest" className="h-12 w-12 object-contain mx-auto mb-3" />
            <h1 className="font-display text-2xl font-bold tracking-wide text-[var(--color-ink)]">
              Create Account
            </h1>
            <p className="text-sm text-[var(--color-ink-soft)] mt-1">
              GIKI Sports Complex
            </p>
          </div>

          {user ? (
            <div className="space-y-4">
              <div className="rounded-lg border border-[var(--color-border)] bg-[var(--color-surface)] p-4 text-center">
                <ShieldCheck className="h-6 w-6 text-[var(--color-accent)] mx-auto mb-1.5" />
                <p className="text-sm font-semibold text-[var(--color-ink)]">Already Signed In</p>
                <p className="text-xs text-[var(--color-ink-soft)] mt-0.5">
                  Signed in as <span className="font-medium text-[var(--color-ink)]">{user.displayName}</span> ({user.email}).
                  Sign out first to create a different account.
                </p>
              </div>
              <div className="flex gap-2">
                <Link
                  to="/"
                  className="flex-1 rounded-lg bg-[var(--color-maroon)] py-2 text-center text-xs font-semibold text-white transition hover:bg-[var(--color-maroon-dark)]"
                >
                  Return to Home
                </Link>
                <button
                  type="button"
                  onClick={() => logout().catch(() => {})}
                  className="rounded-lg border border-[var(--color-border)] bg-[var(--color-card)] px-3 py-2 text-xs font-semibold text-[var(--color-ink)] transition hover:bg-gray-50 hover:text-[var(--color-accent)] cursor-pointer"
                >
                  Sign Out
                </button>
              </div>
            </div>
          ) : (
            <form onSubmit={handleSubmit} noValidate className="space-y-4">
              {serverError && (
                <div
                  className="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-800 flex items-start gap-2"
                  role="alert"
                >
                  <AlertCircle className="h-4 w-4 text-red-600 shrink-0 mt-0.5" />
                  <span>{serverError}</span>
                </div>
              )}

              <p className="rounded-lg bg-[var(--color-surface)] px-3 py-2 text-sm text-[var(--color-ink-soft)]">
                Sign up is open to GIKI students with an <span className="font-semibold">@{ALLOWED_SIGNUP_DOMAIN}</span> email address.
              </p>

              {fields.map((f) => {
                const FieldInput = f.type === "password" ? PasswordInput : "input";
                return (
                <div key={f.name}>
                  <label htmlFor={`signup-${f.name}`} className={labelClass}>
                    {f.label}
                  </label>
                  <FieldInput
                        id={`signup-${f.name}`}
                        name={f.name}
                        type={f.type}
                        autoComplete={f.autoComplete}
                        placeholder={f.placeholder}
                        required
                        maxLength={f.maxLength}
                        value={values[f.name]}
                        onChange={update(f.name)}
                        disabled={isSubmitting}
                        aria-invalid={Boolean(errors[f.name])}
                        aria-describedby={errors[f.name] ? `signup-${f.name}-error` : undefined}
                        className={inputClass}
                      />
                  {errors[f.name] && (
                    <p id={`signup-${f.name}-error`} className="mt-1.5 text-sm text-red-600" role="alert">
                      {errors[f.name]}
                    </p>
                  )}
                </div>
                );
              })}

              <button
                type="submit"
                disabled={isSubmitting}
                className="w-full inline-flex items-center justify-center gap-2 rounded-lg bg-[var(--color-maroon)] px-4 py-3 text-base font-semibold text-white shadow-sm transition hover:bg-[var(--color-maroon-dark)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--color-gold)] disabled:cursor-not-allowed disabled:opacity-60 cursor-pointer"
              >
                <UserPlus className="h-4 w-4" aria-hidden="true" />
                {isSubmitting ? "Creating account..." : "Sign Up"}
              </button>

              <p className="text-center text-sm text-[var(--color-ink-soft)]">
                Already have an account?{" "}
                <Link to="/login" className="font-semibold text-[var(--color-accent)] hover:underline">
                  Sign in
                </Link>
              </p>
            </form>
          )}

          <div className="text-center mt-6 pt-4 border-t border-[var(--color-border)]">
            <Link
              to="/"
              className="text-sm text-[var(--color-ink-soft)] hover:text-[var(--color-accent)] hover:underline inline-flex min-h-11 items-center gap-1 font-medium"
            >
              <ArrowLeft className="h-3.5 w-3.5" />
              Back to Sports Complex Home
            </Link>
          </div>
        </div>
      </main>

      <div className="mx-auto max-w-6xl px-6 pb-8 w-full">
        <Footer />
      </div>
    </div>
  );
}
