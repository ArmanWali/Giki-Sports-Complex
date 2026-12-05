import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { FacilityCard, getFacilityAccessModel } from "../components/FacilityCard";
import type { Facility } from "../types";

const mockNavigate = vi.fn();
vi.mock("react-router-dom", async (importOriginal) => {
  const actual = await importOriginal<typeof import("react-router-dom")>();
  return {
    ...actual,
    useNavigate: () => mockNavigate,
  };
});

describe("FacilityCard component", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("classifies padel, gym, and timetable access models", () => {
    expect(getFacilityAccessModel({ slug: "padel-1", name: "Padel" })).toBe("padel");
    expect(getFacilityAccessModel({ slug: "fitness-center", name: "Fitness" })).toBe("gym");
    expect(getFacilityAccessModel({ slug: "squash-1", name: "Squash" })).toBe("timetable");
  });

  it("renders reserved badge, reservedFor, and statusNote for non-active facilities", () => {
    const facility: Facility = {
      id: "fac-res",
      slug: "badminton-hall",
      name: "Badminton Hall",
      description: null,
      status: "reserved",
      reservedFor: "HEC Intervarsity",
      statusNote: "Reserved until 17:00",
      schedules: [],
    };

    render(
      <MemoryRouter>
        <FacilityCard facility={facility} />
      </MemoryRouter>
    );

    expect(screen.getByText("Reserved")).toBeInTheDocument();
    expect(screen.getByText("Reserved for: HEC Intervarsity")).toBeInTheDocument();
    expect(screen.getByText("Reserved until 17:00")).toBeInTheDocument();
  });

  it("renders unknown status fallback and navigates when card body is clicked", () => {
    const facility: Facility = {
      id: "fac-unk",
      slug: "swimming-pool",
      name: "Swimming Pool",
      description: null,
      status: "winter_closure" as Facility["status"],
      schedules: [],
    };

    render(
      <MemoryRouter>
        <FacilityCard facility={facility} />
      </MemoryRouter>
    );

    expect(screen.getByText("winter_closure")).toBeInTheDocument();

    fireEvent.click(screen.getByTestId("facility-card-swimming-pool"));
    expect(mockNavigate).toHaveBeenCalledWith("/facilities/swimming-pool");

    mockNavigate.mockClear();
    fireEvent.click(screen.getByRole("link", { name: "Swimming Pool" }));
    expect(mockNavigate).not.toHaveBeenCalled();
  });

  it("renders gym subtitle and padel Book Court link", () => {
    const gym: Facility = {
      id: "fac-gym",
      slug: "gymnasium",
      name: "Campus Gym",
      description: null,
      status: "active",
      schedules: [],
    };
    const padel: Facility = {
      id: "fac-padel",
      slug: "padel-court-1",
      name: "Padel Court 1",
      description: null,
      status: "active",
      schedules: [],
    };

    render(
      <MemoryRouter>
        <FacilityCard facility={gym} />
        <FacilityCard facility={padel} />
      </MemoryRouter>
    );

    expect(screen.getByText(/New Gym \(Pass\)/)).toBeInTheDocument();
    expect(screen.getByRole("link", { name: /Book Court/i })).toHaveAttribute(
      "href",
      "/padel?facility=padel-court-1"
    );
  });
});
