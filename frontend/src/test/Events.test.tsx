import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { Events } from "../pages/Events";
import { AuthProvider } from "../context/AuthContext";
import { api } from "../api";

vi.mock("../api", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../api")>();
  return {
    ...actual,
    api: {
      ...actual.api,
      me: vi.fn(),
      getFacilities: vi.fn(),
      getEvents: vi.fn(),
      createEvent: vi.fn(),
      cancelEvent: vi.fn(),
    },
  };
});

const mockFacilities = [
  {
    id: "fac-padel-1",
    slug: "padel-court-1",
    name: "Padel Court 1",
    description: "Outdoor Padel",
    status: "active" as const,
    schedules: [],
  },
];

const mockEvents = [
  {
    id: "ev-1",
    title: "All-GIKI Padel Open",
    description: "Inter-batch championship",
    organizerId: "usr-dir",
    status: "CONFIRMED" as const,
    createdAt: "2026-12-05T10:00:00Z",
    blockouts: [
      {
        id: "blk-1",
        eventId: "ev-1",
        facilityId: "fac-padel-1",
        facilityName: "Padel Court 1",
        facilitySlug: "padel-court-1",
        startTime: "2026-12-10T10:00:00Z",
        endTime: "2026-12-10T13:00:00Z",
        status: "ACTIVE" as const,
        cancelledBookingsCount: 2,
      },
    ],
  },
];

describe("Events & Facility Blockouts Page (Module 7 / FR-08)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(api.getFacilities).mockResolvedValue(mockFacilities);
    vi.mocked(api.getEvents).mockResolvedValue(mockEvents);
  });

  it("renders public campus events and hides admin blockout form for students", async () => {
    vi.mocked(api.me).mockResolvedValueOnce({
      id: "usr-stu",
      email: "student@giki.edu.pk",
      displayName: "Student User",
      roles: ["student"],
    });

    render(
      <MemoryRouter initialEntries={["/events"]}>
        <AuthProvider>
          <Routes>
            <Route path="/events" element={<Events />} />
          </Routes>
        </AuthProvider>
      </MemoryRouter>
    );

    expect(await screen.findByText("All-GIKI Padel Open")).toBeInTheDocument();
    expect(screen.getByText("Padel Court 1")).toBeInTheDocument();
    expect(screen.queryByText("Create Event & Facility Blockout")).not.toBeInTheDocument();
  });

  it("allows sports_director to create an event blockout and shows refunded booking summary", async () => {
    vi.mocked(api.me).mockResolvedValueOnce({
      id: "usr-dir",
      email: "director@giki.edu.pk",
      displayName: "Director Sports",
      roles: ["sports_director"],
    });
    vi.mocked(api.createEvent).mockResolvedValueOnce({
      event: {
        id: "ev-2",
        title: "Convocation Ceremony",
        description: "Full court reservation",
        organizerId: "usr-dir",
        status: "CONFIRMED",
        createdAt: "2026-12-05T11:00:00Z",
        blockouts: [
          {
            id: "blk-2",
            eventId: "ev-2",
            facilityId: "fac-padel-1",
            facilityName: "Padel Court 1",
            facilitySlug: "padel-court-1",
            startTime: "2026-12-12T08:00:00Z",
            endTime: "2026-12-12T12:00:00Z",
            status: "ACTIVE",
            cancelledBookingsCount: 1,
          },
        ],
      },
      refundedBookingsCount: 1,
      blockedSlotsCount: 4,
      refundTransactionIds: ["tx-refund-1"],
    });

    render(
      <MemoryRouter initialEntries={["/events"]}>
        <AuthProvider>
          <Routes>
            <Route path="/events" element={<Events />} />
          </Routes>
        </AuthProvider>
      </MemoryRouter>
    );

    expect(await screen.findByText("Create Event & Facility Blockout")).toBeInTheDocument();

    fireEvent.change(screen.getByLabelText("Event Title"), {
      target: { value: "Convocation Ceremony" },
    });
    fireEvent.change(screen.getByLabelText("Facility"), {
      target: { value: "fac-padel-1" },
    });
    fireEvent.change(screen.getByLabelText("Start Date & Time"), {
      target: { value: "2026-12-12T08:00" },
    });
    fireEvent.change(screen.getByLabelText("End Date & Time"), {
      target: { value: "2026-12-12T12:00" },
    });

    fireEvent.click(screen.getByRole("button", { name: "Reserve & Block Facility" }));

    await waitFor(() => {
      expect(api.createEvent).toHaveBeenCalledTimes(1);
      expect(screen.getByText(/1 conflicting booking\(s\) cancelled & refunded/i)).toBeInTheDocument();
    });
  });

  it("allows sports_director to cancel an active event", async () => {
    vi.mocked(api.me).mockResolvedValueOnce({
      id: "usr-dir",
      email: "director@giki.edu.pk",
      displayName: "Director Sports",
      roles: ["sports_director"],
    });
    vi.mocked(api.cancelEvent).mockResolvedValueOnce({
      ...mockEvents[0],
      status: "CANCELLED",
    });

    render(
      <MemoryRouter initialEntries={["/events"]}>
        <AuthProvider>
          <Routes>
            <Route path="/events" element={<Events />} />
          </Routes>
        </AuthProvider>
      </MemoryRouter>
    );

    const cancelBtn = await screen.findByRole("button", { name: "Cancel Event" });
    fireEvent.click(cancelBtn);

    await waitFor(() => {
      expect(api.cancelEvent).toHaveBeenCalledWith("ev-1", "Cancelled by administrator");
    });
  });
});
