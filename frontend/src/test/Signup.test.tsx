import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, waitFor, fireEvent } from "@testing-library/react";
import { MemoryRouter, Routes, Route } from "react-router-dom";
import { AuthProvider } from "../context/AuthContext";
import { Signup, validateSignupForm } from "../pages/Signup";
import { api, ApiError } from "../api";
import type { AuthUser } from "../types";

vi.mock("../api", () => {
  class MockApiError extends Error {
    status: number;
    constructor(status: number, message: string) {
      super(message);
      this.status = status;
      this.name = "ApiError";
    }
  }
  return {
    ApiError: MockApiError,
    api: {
      getFacilities: vi.fn().mockResolvedValue([]),
      login: vi.fn(),
      signup: vi.fn(),
      me: vi.fn(),
      logout: vi.fn(),
    },
  };
});

const newUser: AuthUser = {
  id: "usr-new-1",
  email: "ali@giki.edu.pk",
  displayName: "Ali Khan",
  roles: ["student"],
};

function renderSignup() {
  return render(
    <MemoryRouter initialEntries={["/signup"]}>
      <AuthProvider>
        <Routes>
          <Route path="/signup" element={<Signup />} />
          <Route path="/" element={<div>Home page</div>} />
        </Routes>
      </AuthProvider>
    </MemoryRouter>
  );
}

function fill(label: string, value: string) {
  fireEvent.change(screen.getByLabelText(label), { target: { value } });
}

describe("validateSignupForm", () => {
  const ok = { displayName: "Ali", email: "ali@giki.edu.pk", password: "password1", confirmPassword: "password1" };

  it("accepts valid input", () => {
    expect(validateSignupForm(ok)).toEqual({});
  });

  it("flags each invalid field", () => {
    expect(validateSignupForm({ ...ok, displayName: "  " }).displayName).toMatch(/required/);
    expect(validateSignupForm({ ...ok, email: "nope" }).email).toMatch(/valid email/);
    expect(validateSignupForm({ ...ok, email: "ali@gmail.com" }).email).toMatch(/@giki\.edu\.pk/);
    expect(validateSignupForm({ ...ok, email: "ali@giki.edu.pk.evil.com" }).email).toMatch(/@giki\.edu\.pk/);
    expect(validateSignupForm({ ...ok, email: "ali@notgiki.edu.pk" }).email).toMatch(/@giki\.edu\.pk/);
    expect(validateSignupForm({ ...ok, email: "Ali@GIKI.edu.pk" })).toEqual({});
    expect(validateSignupForm({ ...ok, password: "short", confirmPassword: "short" }).password).toMatch(/at least 8/);
    expect(validateSignupForm({ ...ok, confirmPassword: "different" }).confirmPassword).toMatch(/do not match/);
  });
});

describe("Signup page", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(api.me).mockRejectedValue(new ApiError(401, "unauthorized"));
  });

  it("creates the account, signs in, and returns home", async () => {
    vi.mocked(api.signup).mockResolvedValueOnce(newUser);
    renderSignup();
    await screen.findByRole("button", { name: "Sign Up" });

    fill("Full name", "  Ali Khan ");
    fill("GIKI email address", " ali@giki.edu.pk ");
    fill("Password", "password1");
    fill("Confirm password", "password1");
    fireEvent.click(screen.getByRole("button", { name: "Sign Up" }));

    await waitFor(() => expect(screen.getByText("Home page")).toBeInTheDocument());
    expect(api.signup).toHaveBeenCalledWith({
      displayName: "Ali Khan",
      email: "ali@giki.edu.pk",
      password: "password1",
    });
  });

  it("blocks submission when passwords differ", async () => {
    renderSignup();
    await screen.findByRole("button", { name: "Sign Up" });

    fill("Full name", "Ali");
    fill("GIKI email address", "ali@giki.edu.pk");
    fill("Password", "password1");
    fill("Confirm password", "password2");
    fireEvent.click(screen.getByRole("button", { name: "Sign Up" }));

    expect(await screen.findByText("Passwords do not match")).toBeInTheDocument();
    expect(api.signup).not.toHaveBeenCalled();
  });

  it("rejects non-GIKI emails without calling the server", async () => {
    renderSignup();
    await screen.findByRole("button", { name: "Sign Up" });

    fill("Full name", "Ali");
    fill("GIKI email address", "ali@gmail.com");
    fill("Password", "password1");
    fill("Confirm password", "password1");
    fireEvent.click(screen.getByRole("button", { name: "Sign Up" }));

    expect(await screen.findByText(/Use your GIKI email address/)).toBeInTheDocument();
    expect(api.signup).not.toHaveBeenCalled();
  });

  it("shows a field error when the email is already registered", async () => {
    vi.mocked(api.signup).mockRejectedValueOnce(new ApiError(409, "an account with this email already exists"));
    renderSignup();
    await screen.findByRole("button", { name: "Sign Up" });

    fill("Full name", "Ali");
    fill("GIKI email address", "ali@giki.edu.pk");
    fill("Password", "password1");
    fill("Confirm password", "password1");
    fireEvent.click(screen.getByRole("button", { name: "Sign Up" }));

    expect(await screen.findByText(/already exists/)).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Sign in" })).toHaveAttribute("href", "/login");
  });
});
