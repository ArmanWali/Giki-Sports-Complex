import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { api, ApiError } from "../api";

describe("API Client core request & error handling", () => {
  const fetchMock = vi.fn();

  beforeEach(() => {
    vi.stubGlobal("fetch", fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.clearAllMocks();
  });

  it("returns parsed JSON for authenticated user profile with credentials included", async () => {
    const userPayload = {
      id: "u-1",
      email: "u2023050@giki.edu.pk",
      displayName: "Abdullah Zia",
      roles: ["student"],
    };
    fetchMock.mockResolvedValueOnce(
      new Response(JSON.stringify(userPayload), {
        status: 200,
        headers: { "content-type": "application/json" },
      })
    );

    const res = await api.me();
    expect(res).toEqual(userPayload);
    expect(fetchMock).toHaveBeenCalledWith(
      "/api/auth/me",
      expect.objectContaining({ credentials: "include" })
    );
  });

  it("returns undefined on 204 No Content responses (e.g. logout)", async () => {
    fetchMock.mockResolvedValueOnce(new Response(null, { status: 204 }));

    const res = await api.logout();
    expect(res).toBeUndefined();
    expect(fetchMock).toHaveBeenCalledWith(
      "/api/auth/logout",
      expect.objectContaining({ method: "POST", credentials: "include" })
    );
  });

  it("throws ApiError with server JSON error message on non-OK response", async () => {
    fetchMock.mockResolvedValueOnce(
      new Response(JSON.stringify({ error: "Invalid credentials" }), {
        status: 401,
        headers: { "content-type": "application/json" },
      })
    );

    await expect(
      api.login({ email: "u2023050@giki.edu.pk", password: "wrong" })
    ).rejects.toMatchObject({
      name: "ApiError",
      status: 401,
      message: "Invalid credentials",
    });
  });

  it("falls back to generic status message when error body is not JSON", async () => {
    fetchMock.mockResolvedValueOnce(
      new Response("Bad Gateway Upstream", {
        status: 502,
        headers: { "content-type": "text/plain" },
      })
    );

    await expect(api.me()).rejects.toThrowError(
      new ApiError(502, "Request to /auth/me failed (502)")
    );
  });

  it("omits Content-Type header for FormData uploads so multipart boundary is preserved", async () => {
    fetchMock.mockResolvedValueOnce(
      new Response(JSON.stringify({ id: "post-1", caption: "Win" }), {
        status: 200,
        headers: { "content-type": "application/json" },
      })
    );

    const photo = new File(["img"], "photo.png", { type: "image/png" });
    const res = await api.createAchievement({ caption: "Win", photo });
    expect(res).toEqual({ id: "post-1", caption: "Win" });

    const [, init] = fetchMock.mock.calls[0];
    expect(init.headers).not.toHaveProperty("Content-Type");
  });
});

describe("API Client facilities & schedules endpoints", () => {
  const fetchMock = vi.fn();

  const sampleFacility = {
    id: "fac-1",
    slug: "padel-court-1",
    name: "Padel Court 1",
    description: "Glass court",
    status: "active",
    schedules: [
      {
        id: "sched-1",
        dayOfWeek: 1,
        startTime: "09:00:00",
        endTime: "12:00:00",
        audience: "student",
      },
    ],
  };

  beforeEach(() => {
    vi.stubGlobal("fetch", fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.clearAllMocks();
  });

  it("fetches facilities list and URL-encodes slug on getFacility", async () => {
    fetchMock
      .mockResolvedValueOnce(
        new Response(JSON.stringify([sampleFacility]), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify(sampleFacility), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      );

    const list = await api.getFacilities();
    expect(list).toHaveLength(1);
    expect(list[0].slug).toBe("padel-court-1");

    const single = await api.getFacility("padel court/1");
    expect(single.id).toBe("fac-1");
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      "/api/facilities/padel%20court%2F1",
      expect.any(Object)
    );
  });

  it("creates, updates, and updates description of a facility", async () => {
    fetchMock.mockImplementation(() =>
      Promise.resolve(
        new Response(JSON.stringify(sampleFacility), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      )
    );

    await api.createFacility({
      name: "Padel Court 1",
      slug: "padel-court-1",
      status: "active",
      description: "Glass court",
    });
    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      "/api/facilities",
      expect.objectContaining({ method: "POST" })
    );

    await api.updateFacilityDescription("padel-court-1", "Updated");
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      "/api/facilities/padel-court-1",
      expect.objectContaining({
        method: "PATCH",
        body: JSON.stringify({ description: "Updated" }),
      })
    );
  });

  it("creates, updates, and deletes facility schedules", async () => {
    const schedule = sampleFacility.schedules[0];
    fetchMock
      .mockResolvedValueOnce(
        new Response(JSON.stringify(schedule), {
          status: 201,
          headers: { "content-type": "application/json" },
        })
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify(schedule), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      )
      .mockResolvedValueOnce(new Response(null, { status: 204 }));

    await api.createSchedule("padel-court-1", {
      dayOfWeek: 1,
      startTime: "09:00:00",
      endTime: "12:00:00",
      audience: "student",
    });
    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      "/api/facilities/padel-court-1/schedules",
      expect.objectContaining({ method: "POST" })
    );

    await api.updateSchedule("padel-court-1", "sched-1", {
      dayOfWeek: 1,
      startTime: "10:00:00",
      endTime: "12:00:00",
      audience: "faculty",
    });
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      "/api/facilities/padel-court-1/schedules/sched-1",
      expect.objectContaining({ method: "PUT" })
    );

    await api.deleteSchedule("padel-court-1", "sched-1");
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      "/api/facilities/padel-court-1/schedules/sched-1",
      expect.objectContaining({ method: "DELETE" })
    );
  });
});

describe("API Client padel & events endpoints", () => {
  const fetchMock = vi.fn();

  beforeEach(() => {
    vi.stubGlobal("fetch", fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.clearAllMocks();
  });

  it("queries padel slots with date and optional facilityId, and holds/releases slots", async () => {
    const slotsPayload = {
      date: "2026-12-06",
      facility: {
        id: "fac-p1",
        slug: "padel-court-1",
        name: "Padel Court 1",
        description: null,
        status: "active",
        schedules: [],
      },
      slots: [],
    };

    fetchMock
      .mockResolvedValueOnce(
        new Response(JSON.stringify(slotsPayload), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ slotId: "slot-1", status: "HELD" }), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ slotId: "slot-1", status: "AVAILABLE" }), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      );

    await api.getPadelSlots("2026-12-06", "fac-p1");
    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      "/api/padel/slots?date=2026-12-06&facilityId=fac-p1",
      expect.any(Object)
    );

    await api.holdPadelSlot("slot/1");
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      "/api/padel/slots/slot%2F1/hold",
      expect.objectContaining({ method: "POST" })
    );

    await api.releasePadelHold("slot/1");
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      "/api/padel/slots/slot%2F1/release-hold",
      expect.objectContaining({ method: "POST" })
    );
  });

  it("sends checkout, ticket verification (with optional bookingId), and admin cancel", async () => {
    fetchMock.mockImplementation(() =>
      Promise.resolve(
        new Response(JSON.stringify({ ok: true }), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      )
    );

    await api.checkoutPadelSlot({ slotId: "slot-1", idempotencyKey: "idem-1" });
    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      "/api/padel/checkout",
      expect.objectContaining({
        method: "POST",
        body: JSON.stringify({ slotId: "slot-1", idempotencyKey: "idem-1" }),
      })
    );

    await api.verifyPadelTicket("7419", "book-99");
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      "/api/padel/bookings/verify-ticket",
      expect.objectContaining({
        method: "POST",
        body: JSON.stringify({ checkInCode: "7419", bookingId: "book-99" }),
      })
    );

    await api.cancelPadelBooking("book-99", "Rainout");
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      "/api/admin/bookings/book-99/cancel",
      expect.objectContaining({
        method: "POST",
        body: JSON.stringify({ reason: "Rainout" }),
      })
    );
  });

  it("fetches, creates, and cancels university events", async () => {
    fetchMock.mockImplementation(() =>
      Promise.resolve(
        new Response(JSON.stringify([]), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      )
    );

    await api.getEvents();
    expect(fetchMock).toHaveBeenNthCalledWith(1, "/api/events", expect.any(Object));

    await api.createEvent({
      title: "Intervarsity",
      description: "Finals",
      facilityId: "fac-p1",
      startTime: "2026-12-10T09:00:00Z",
      endTime: "2026-12-10T12:00:00Z",
    });
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      "/api/admin/events",
      expect.objectContaining({ method: "POST" })
    );

    await api.cancelEvent("ev-1");
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      "/api/admin/events/ev-1/cancel",
      expect.objectContaining({
        method: "POST",
        body: JSON.stringify({ reason: "Cancelled by administrator" }),
      })
    );
  });
});

describe("API Client wallet & membership endpoints", () => {
  const fetchMock = vi.fn();

  beforeEach(() => {
    vi.stubGlobal("fetch", fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.clearAllMocks();
  });

  it("fetches wallet balance, initiates JazzCash top-up, and submits cashier cash top-up", async () => {
    const walletPayload = {
      wallet: { status: "ACTIVE", currency: "PKR", balancePaisa: "150000" },
      activity: [],
    };
    fetchMock
      .mockResolvedValueOnce(
        new Response(JSON.stringify(walletPayload), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ referenceId: "jc-1", redirectUrl: "https://jc.test" }), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ status: "CREDITED", balancePaisa: "250000" }), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      );

    const me = await api.getMyWallet();
    expect(me.wallet?.balancePaisa).toBe("150000");

    await api.initiateJazzCashTopUp(1000, "https://giki.test/cb");
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      "/api/wallet/top-up/initiate",
      expect.objectContaining({
        method: "POST",
        body: JSON.stringify({ amountPkr: 1000, callbackUrl: "https://giki.test/cb" }),
      })
    );

    await api.cashierCashTopUp({
      email: "u2023050@giki.edu.pk",
      amountPaisa: "100000",
      receiptReference: "RCP-101",
    });
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      "/api/wallet/top-up/cash",
      expect.objectContaining({ method: "POST" })
    );
  });

  it("fetches and updates gym membership, plan, and admin membership list", async () => {
    fetchMock.mockImplementation(() =>
      Promise.resolve(
        new Response(JSON.stringify({ ok: true }), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      )
    );

    await api.getMyGymMembership();
    expect(fetchMock).toHaveBeenNthCalledWith(1, "/api/memberships/me", expect.any(Object));

    await api.purchaseGymMembership("STANDARD_30_DAY", "idem-gym-1");
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      "/api/memberships/purchase",
      expect.objectContaining({
        method: "POST",
        body: JSON.stringify({ planType: "STANDARD_30_DAY", idempotencyKey: "idem-gym-1" }),
      })
    );

    await api.getAdminGymMemberships(25, 10);
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      "/api/admin/memberships?limit=25&offset=10",
      expect.any(Object)
    );

    await api.getGymMembershipPlan();
    expect(fetchMock).toHaveBeenNthCalledWith(4, "/api/membership/plan", expect.any(Object));

    await api.updateGymMembershipPlan({ pricePaisa: 350000, durationDays: 30 });
    expect(fetchMock).toHaveBeenNthCalledWith(
      5,
      "/api/admin/membership/plan",
      expect.objectContaining({ method: "PATCH" })
    );
  });
});

describe("API Client content drafts, publish & upload endpoints", () => {
  const fetchMock = vi.fn();

  const sampleDraft = {
    id: "draft-1",
    kind: "announcement",
    status: "draft",
    title: "Notice",
    content: "Body",
    imageUrls: [],
    createdAt: "2026-12-01T10:00:00Z",
    updatedAt: "2026-12-01T10:00:00Z",
    publishedAt: null,
    creatorId: "u-dir",
  };

  const samplePublic = {
    id: "draft-1",
    kind: "announcement",
    title: "Notice",
    content: "Body",
    publishedAt: "2026-12-01T11:00:00Z",
  };

  beforeEach(() => {
    vi.stubGlobal("fetch", fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.clearAllMocks();
  });

  it("uploads content images and handles upload error responses", async () => {
    fetchMock
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ urls: ["/uploads/a.png"] }), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ error: "File exceeds 10 MB" }), {
          status: 413,
          headers: { "content-type": "application/json" },
        })
      );

    const file = new File(["bytes"], "a.png", { type: "image/png" });
    const urls = await api.uploadContentImages([file]);
    expect(urls).toEqual(["/uploads/a.png"]);
    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      "/api/admin/content/upload",
      expect.objectContaining({ method: "POST", credentials: "include" })
    );

    await expect(api.uploadContentImages([file])).rejects.toThrow("File exceeds 10 MB");
  });

  it("creates, fetches, updates, and publishes content drafts", async () => {
    fetchMock
      .mockResolvedValueOnce(
        new Response(JSON.stringify(sampleDraft), {
          status: 201,
          headers: { "content-type": "application/json" },
        })
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify(sampleDraft), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify(sampleDraft), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify(samplePublic), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      );

    const created = await api.createDraft({ kind: "announcement", title: "Notice" });
    expect(created.id).toBe("draft-1");

    await api.getDraft("draft-1");
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      "/api/admin/content/drafts/draft-1",
      expect.any(Object)
    );

    await api.updateDraft("draft-1", { title: "Notice", content: "Body", imageUrls: [] });
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      "/api/admin/content/drafts/draft-1",
      expect.objectContaining({ method: "PUT" })
    );

    const pub = await api.publishDraft("draft-1");
    expect(pub.publishedAt).toBe("2026-12-01T11:00:00Z");
  });

  it("fetches public announcements and achievements feeds", async () => {
    fetchMock
      .mockResolvedValueOnce(
        new Response(JSON.stringify([samplePublic]), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      )
      .mockResolvedValueOnce(
        new Response(JSON.stringify([{ ...samplePublic, kind: "achievement" }]), {
          status: 200,
          headers: { "content-type": "application/json" },
        })
      );

    const announcements = await api.getAnnouncements();
    expect(announcements).toHaveLength(1);
    const achievements = await api.getAchievementsFeed();
    expect(achievements[0].kind).toBe("achievement");
  });
});
