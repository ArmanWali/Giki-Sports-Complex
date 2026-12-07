import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { FacilitiesGrid } from "../components/FacilitiesGrid";
import { useAuth } from "../context/AuthContext";
import type { Facility } from "../types";

vi.mock("../context/AuthContext", () => ({
  useAuth: vi.fn(),
}));

const sampleFacility: Facility = {
  id: "fac-1",
  slug: "squash-1",
  name: "Squash Court 1",
  description: "Glass-backed court",
  status: "active",
  schedules: [],
};

describe("FacilitiesGrid component", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(useAuth).mockReturnValue({
      user: null,
      isLoading: false,
      checkError: null,
      logoutError: null,
      login: vi.fn(),
      signup: vi.fn(),
      logout: vi.fn(),
      retryCheckSession: vi.fn(),
      clearLogoutError: vi.fn(),
    });
  });

  it("renders loading and error states with Retry callback", () => {
    const onRetry = vi.fn();
    const { rerender } = render(
      <MemoryRouter>
        <FacilitiesGrid facilities={[]} isLoading={true} error={null} onRetry={onRetry} />
      </MemoryRouter>
    );
    expect(screen.getByTestId("facilities-loading")).toBeInTheDocument();

    rerender(
      <MemoryRouter>
        <FacilitiesGrid facilities={[]} isLoading={false} error="DB timeout" onRetry={onRetry} />
      </MemoryRouter>
    );
    expect(screen.getByTestId("facilities-error")).toHaveTextContent("DB timeout");
    fireEvent.click(screen.getByRole("button", { name: "Retry" }));
    expect(onRetry).toHaveBeenCalledTimes(1);
  });

  it("shows singular/plural facility count and hides Add Facility for students", () => {
    vi.mocked(useAuth).mockReturnValue({
      user: {
        id: "u-1",
        email: "u2023050@giki.edu.pk",
        displayName: "Abdullah",
        roles: ["student"],
      },
      isLoading: false,
      checkError: null,
      logoutError: null,
      login: vi.fn(),
      signup: vi.fn(),
      logout: vi.fn(),
      retryCheckSession: vi.fn(),
      clearLogoutError: vi.fn(),
    });

    render(
      <MemoryRouter>
        <FacilitiesGrid facilities={[sampleFacility]} isLoading={false} error={null} onRetry={vi.fn()} />
      </MemoryRouter>
    );

    expect(screen.getByText("1 facility")).toBeInTheDocument();
    expect(screen.queryByTestId("add-facility-btn")).not.toBeInTheDocument();
  });

  it("shows Add First Facility in empty state for sports_director", () => {
    vi.mocked(useAuth).mockReturnValue({
      user: {
        id: "u-dir",
        email: "director@giki.edu.pk",
        displayName: "Director",
        roles: ["sports_director"],
      },
      isLoading: false,
      checkError: null,
      logoutError: null,
      login: vi.fn(),
      signup: vi.fn(),
      logout: vi.fn(),
      retryCheckSession: vi.fn(),
      clearLogoutError: vi.fn(),
    });

    render(
      <MemoryRouter>
        <FacilitiesGrid facilities={[]} isLoading={false} error={null} onRetry={vi.fn()} />
      </MemoryRouter>
    );

    expect(screen.getByTestId("facilities-empty")).toBeInTheDocument();
    const addFirst = screen.getByRole("button", { name: /Add First Facility/i });
    expect(addFirst).toBeInTheDocument();
    fireEvent.click(addFirst);
    expect(screen.getByRole("dialog")).toBeInTheDocument();
  });
});
