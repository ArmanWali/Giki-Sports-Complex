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
