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
