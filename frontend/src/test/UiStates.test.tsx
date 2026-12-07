import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, waitFor, fireEvent } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { StatsStrip } from "../components/StatsStrip";
import { Footer } from "../components/Footer";
import { Hero } from "../components/Hero";
import { NotFound } from "../pages/NotFound";
import { AchievementsSection } from "../components/AchievementsSection";
import { AnnouncementsSection } from "../components/AnnouncementsSection";
import { api } from "../api";
import type { PublicContentItem } from "../types";

vi.mock("../api", () => ({
  api: {
    getAchievementsFeed: vi.fn(),
    getAnnouncements: vi.fn(),
  },
}));

describe("StatsStrip", () => {
  it("shows the default venue count when none is supplied", () => {
    render(
      <MemoryRouter>
        <StatsStrip />
      </MemoryRouter>
    );
    expect(screen.getByText("8 Venues")).toBeInTheDocument();
  });

  it("shows the supplied facility count, including zero", () => {
    const { rerender } = render(
      <MemoryRouter>
        <StatsStrip facilityCount={11} />
      </MemoryRouter>
    );
    expect(screen.getByText("11 Venues")).toBeInTheDocument();

    rerender(
      <MemoryRouter>
        <StatsStrip facilityCount={0} />
      </MemoryRouter>
    );
    expect(screen.getByText("0 Venues")).toBeInTheDocument();
  });

  it("links padel and membership cards to their routes and the others to page anchors", () => {
    render(
      <MemoryRouter>
        <StatsStrip />
      </MemoryRouter>
    );
    expect(screen.getByText("Book slot").closest("a")).toHaveAttribute("href", "/padel");
    expect(screen.getByText("Get pass").closest("a")).toHaveAttribute("href", "/membership");
    expect(screen.getByText("View all").closest("a")).toHaveAttribute("href", "#facilities");
    expect(screen.getByText("View schedule").closest("a")).toHaveAttribute("href", "#facilities");
  });
});

describe("Hero", () => {
  it("renders main heading and quick links for Padel Booking, Gym Pass, and Facilities", () => {
    render(
      <MemoryRouter>
        <Hero />
      </MemoryRouter>
    );
    expect(screen.getByRole("heading", { level: 1, name: "GIKI Sports Complex" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: /Explore Facilities/i })).toHaveAttribute("href", "#facilities");
    expect(screen.getByRole("link", { name: /Padel Booking/i })).toHaveAttribute("href", "/padel");
    expect(screen.getByRole("link", { name: /Gym Pass/i })).toHaveAttribute("href", "/membership");
  });
});

describe("Footer", () => {
  it("renders the campus location landmark", () => {
    render(<MemoryRouter><Footer /></MemoryRouter>);
    expect(screen.getByRole("contentinfo")).toHaveTextContent(
      "GIKI Sports Complex, Topi, Khyber Pakhtunkhwa"
    );
  });
});

describe("NotFound page", () => {
  it("explains the problem and links back to the home page", () => {
    render(
      <MemoryRouter>
        <NotFound />
      </MemoryRouter>
    );
    expect(screen.getByText("Page not found")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Back to home" })).toHaveAttribute("href", "/");
  });
});

describe("AchievementsSection states", () => {
  const item: PublicContentItem = {
    id: "ach-1",
    kind: "achievement",
    title: "Intervarsity Padel Gold",
    content: "GIKI won the final in three sets.",
    publishedAt: "2026-11-08T12:00:00Z",
  };

  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("shows the empty state when nothing has been published", async () => {
    vi.mocked(api.getAchievementsFeed).mockResolvedValue([]);
    render(<AchievementsSection />);
    expect(await screen.findByRole("region", { name: "No achievements" })).toBeInTheDocument();
  });

  it("shows the server error and recovers when Retry succeeds", async () => {
    vi.mocked(api.getAchievementsFeed)
      .mockRejectedValueOnce(new Error("Service unavailable"))
      .mockResolvedValueOnce([item]);

    render(<AchievementsSection />);
    expect(await screen.findByRole("alert")).toHaveTextContent("Service unavailable");

    fireEvent.click(screen.getByRole("button", { name: "Retry" }));

    await waitFor(() => expect(screen.getByText("Intervarsity Padel Gold")).toBeInTheDocument());
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    expect(api.getAchievementsFeed).toHaveBeenCalledTimes(2);
  });

  it("falls back to a generic message when a non-Error value is thrown", async () => {
    vi.mocked(api.getAchievementsFeed).mockRejectedValueOnce("boom");
    render(<AchievementsSection />);
    expect(await screen.findByRole("alert")).toHaveTextContent("Failed to load achievements from server");
  });

  it("ignores an aborted request instead of showing an error", async () => {
    const abort = new DOMException("aborted", "AbortError");
    vi.mocked(api.getAchievementsFeed).mockRejectedValueOnce(abort);
    render(<AchievementsSection />);
    await waitFor(() => expect(api.getAchievementsFeed).toHaveBeenCalled());
    await waitFor(() => expect(screen.queryByRole("status")).not.toBeInTheDocument());
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });
});

describe("AnnouncementsSection states", () => {
  const notice: PublicContentItem = {
    id: "ann-1",
    kind: "announcement",
    title: "Padel Court Maintenance",
    content: "Court 1 closed Friday morning for resurfacing.",
    publishedAt: "2026-11-10T09:00:00Z",
  };

  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("shows the empty state when no announcements are published", async () => {
    vi.mocked(api.getAnnouncements).mockResolvedValue([]);
    render(<AnnouncementsSection />);
    expect(await screen.findByRole("region", { name: "No announcements" })).toBeInTheDocument();
  });

  it("shows the server error and recovers when Retry succeeds", async () => {
    vi.mocked(api.getAnnouncements)
      .mockRejectedValueOnce(new Error("Announcements unavailable"))
      .mockResolvedValueOnce([notice]);

    render(<AnnouncementsSection />);
    expect(await screen.findByRole("alert")).toHaveTextContent("Announcements unavailable");

    fireEvent.click(screen.getByRole("button", { name: "Retry" }));

    await waitFor(() => expect(screen.getByText("Padel Court Maintenance")).toBeInTheDocument());
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
    expect(api.getAnnouncements).toHaveBeenCalledTimes(2);
  });

  it("falls back to a generic message when a non-Error value is thrown", async () => {
    vi.mocked(api.getAnnouncements).mockRejectedValueOnce("network-down");
    render(<AnnouncementsSection />);
    expect(await screen.findByRole("alert")).toHaveTextContent("Failed to load announcements from server");
  });

  it("ignores an aborted request instead of showing an error", async () => {
    const abort = new DOMException("aborted", "AbortError");
    vi.mocked(api.getAnnouncements).mockRejectedValueOnce(abort);
    render(<AnnouncementsSection />);
    await waitFor(() => expect(api.getAnnouncements).toHaveBeenCalled());
    await waitFor(() => expect(screen.queryByRole("status")).not.toBeInTheDocument());
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });
});
