import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { Navbar } from "../components/Navbar";
import { useAuth } from "../context/AuthContext";

vi.mock("../context/AuthContext", () => ({
  useAuth: vi.fn(),
}));

const baseAuthState = {
  user: null,
  isLoading: false,
  checkError: null,
  logoutError: null,
  login: vi.fn(),
  signup: vi.fn(),
  logout: vi.fn().mockResolvedValue(undefined),
  retryCheckSession: vi.fn().mockResolvedValue(undefined),
  clearLogoutError: vi.fn(),
};

describe("Navbar component", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(useAuth).mockReturnValue({ ...baseAuthState });
  });

  it("renders public links and Sign In when unauthenticated, and toggles mobile drawer", () => {
    render(
      <MemoryRouter>
        <Navbar />
      </MemoryRouter>
    );

    expect(screen.getByText("GIKI Sports Complex")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Events" })).toHaveAttribute("href", "/events");
    expect(screen.getByRole("link", { name: "Sign In" })).toHaveAttribute("href", "/login");
    expect(screen.queryByRole("link", { name: "My wallet" })).not.toBeInTheDocument();
    expect(screen.queryByRole("link", { name: "Manage content" })).not.toBeInTheDocument();

    const toggle = screen.getByRole("button", { name: "Open menu" });
    expect(toggle).toHaveAttribute("aria-expanded", "false");

    fireEvent.click(toggle);
    expect(screen.getByRole("button", { name: "Close menu" })).toHaveAttribute("aria-expanded", "true");
    expect(screen.getAllByRole("link", { name: "Sign In" })).toHaveLength(2);

    fireEvent.click(screen.getByRole("button", { name: "Close menu" }));
    expect(screen.getByRole("button", { name: "Open menu" })).toHaveAttribute("aria-expanded", "false");
  });

  it("shows My wallet for students, hides Manage content, and handles Sign Out", async () => {
    const logout = vi.fn().mockResolvedValue(undefined);
    const clearLogoutError = vi.fn();
    vi.mocked(useAuth).mockReturnValue({
      ...baseAuthState,
      user: {
        id: "u-1",
        email: "u2023050@giki.edu.pk",
        displayName: "Abdullah Zia",
        roles: ["student"],
      },
      logout,
      clearLogoutError,
    });

    render(
      <MemoryRouter>
        <Navbar />
      </MemoryRouter>
    );

    expect(screen.getByText("Abdullah Zia")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "My wallet" })).toHaveAttribute("href", "/wallet");
    expect(screen.queryByRole("link", { name: "Manage content" })).not.toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Sign Out" }));
    await waitFor(() => expect(logout).toHaveBeenCalledTimes(1));
    expect(clearLogoutError).toHaveBeenCalledTimes(1);
  });

  it("shows Manage content for sports_director in desktop and mobile menu", () => {
    vi.mocked(useAuth).mockReturnValue({
      ...baseAuthState,
      user: {
        id: "u-dir",
        email: "director@giki.edu.pk",
        displayName: "Director Sports",
        roles: ["sports_director"],
      },
    });

    render(
      <MemoryRouter>
        <Navbar />
      </MemoryRouter>
    );

    expect(screen.getByRole("link", { name: "Manage content" })).toHaveAttribute("href", "/admin/content");

    fireEvent.click(screen.getByRole("button", { name: "Open menu" }));
    expect(screen.getAllByRole("link", { name: "Manage content" })).toHaveLength(2);
    expect(screen.getAllByRole("link", { name: "My wallet" })).toHaveLength(2);
  });

  it("displays session check error and logout error banners with retry/dismiss actions", async () => {
    const retryCheckSession = vi.fn().mockResolvedValue(undefined);
    const clearLogoutError = vi.fn();
    const logout = vi.fn().mockRejectedValue(new Error("Network error"));

    vi.mocked(useAuth).mockReturnValue({
      ...baseAuthState,
      checkError: "Timeout",
      logoutError: "Session expired",
      retryCheckSession,
      clearLogoutError,
      logout,
    });

    render(
      <MemoryRouter>
        <Navbar />
      </MemoryRouter>
    );

    expect(screen.getByText("Session check failed")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    expect(retryCheckSession).toHaveBeenCalledTimes(1);

    expect(screen.getByText("Sign out failed: Session expired")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: "Retry Sign Out" }));
    await waitFor(() => expect(logout).toHaveBeenCalledTimes(1));

    fireEvent.click(screen.getByRole("button", { name: "Dismiss sign out error" }));
    expect(clearLogoutError).toHaveBeenCalled();
  });
});
