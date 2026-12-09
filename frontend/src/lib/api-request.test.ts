import { afterEach, describe, expect, it, vi } from "vitest";
import { apiRequest } from "./api-request";
import { ApiError } from "@/errors/api-error";

describe("apiRequest", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("parses JSON responses by default", async () => {
    const response = new Response('{"title":"The Correct Song"}', {
      status: 200,
      headers: { "Content-Type": "application/json" },
    });

    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(response));

    type TestSong = {
      title: string;
    };
    const result = await apiRequest<TestSong>(
      "https://anyurlwoulddo.com/songs/1",
    );

    expect(result).toEqual({ title: "The Correct Song" });
  });

  it("ignores an empty response body", async () => {
    const response = new Response(null, {
      status: 201,
    });

    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(response));

    const result = await apiRequest("https://thisurlisalsofine.com/songs/1", {
      method: "POST",
      response: "ignore",
    });

    expect(result).toBeUndefined();
  });

  it("ignores a non-empty response body", async () => {
    const response = new Response("This content should be ignored", {
      status: 200,
      headers: { "Content-Type": "text/plain" },
    });

    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(response));

    const result = await apiRequest("https://someurl.com", {
      method: "POST",
      response: "ignore",
    });

    expect(result).toBeUndefined();
  });

  it("uses the provided response parser", async () => {
    const response = new Response("Amazing PDF content", {
      status: 200,
      headers: { "Content-Type": "application/pdf" },
    });

    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(response));

    const result = await apiRequest<Blob>("https://someurl.com", {
      responseParser: (response) => response.blob(),
    });

    expect(result).toBeInstanceOf(Blob);
    expect(result.type).toBe("application/pdf");
    expect(await result.text()).toBe("Amazing PDF content");
  });

  it("rejects an empty JSON response", async () => {
    const response = new Response(null, {
      status: 200,
      headers: { "Content-Type": "application/json" },
    });

    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(response));

    type ExpectedSong = {
      title: string;
    };

    const result = apiRequest<ExpectedSong>("https://blabla.bla");

    await expect(result).rejects.toThrow(ApiError);
  });

  it("uses GET by default", async () => {
    const response = new Response('{"title":"Any Title Will Do"}', {
      status: 200,
    });

    const fetchMock = vi.fn().mockResolvedValue(response);
    vi.stubGlobal("fetch", fetchMock);

    const url = "https://thisurlmatters.com";

    await apiRequest<{ title: string }>(url);

    expect(fetchMock).toHaveBeenCalledWith(
      url,
      expect.objectContaining({
        method: "GET",
      }),
    );
  });

  it.each(["POST", "PUT", "PATCH", "DELETE"] as const)(
    "uses the specified HTTP method: %s",
    async (method) => {
      const response = new Response(null, {
        status: 204,
      });

      const fetchMock = vi.fn().mockResolvedValue(response);
      vi.stubGlobal("fetch", fetchMock);

      const url = "https://thisurlmatters.com";

      await apiRequest(url, {
        method,
        response: "ignore",
      });

      expect(fetchMock).toHaveBeenCalledWith(
        url,
        expect.objectContaining({
          method,
        }),
      );
    },
  );

  it("enables credentials for cross-origin requests", async () => {
    const response = new Response(null, {
      status: 204,
    });

    const fetchMock = vi.fn().mockResolvedValue(response);
    vi.stubGlobal("fetch", fetchMock);

    const url = "https://api.example.com";

    await apiRequest(url, {
      response: "ignore",
    });

    expect(fetchMock).toHaveBeenCalledWith(
      url,
      expect.objectContaining({
        credentials: "include",
      }),
    );
  });

  it("serializes the request body as JSON", async () => {
    const response = new Response(null, {
      status: 201,
    });

    const fetchMock = vi.fn().mockResolvedValue(response);
    vi.stubGlobal("fetch", fetchMock);

    const url = "https://someurl.com";
    const body = { title: "Amazing Song" };

    await apiRequest(url, {
      method: "POST",
      body,
      response: "ignore",
    });

    expect(fetchMock).toHaveBeenCalledWith(
      url,
      expect.objectContaining({
        body: '{"title":"Amazing Song"}',
      }),
    );
  });

  it("sets Content-Type for JSON requests", async () => {
    const response = new Response(null, {
      status: 201,
    });

    const fetchMock = vi.fn().mockResolvedValue(response);
    vi.stubGlobal("fetch", fetchMock);

    const url = "https://jason.com";
    const body = { title: "Argonaut Song" };

    await apiRequest(url, {
      method: "POST",
      body,
      response: "ignore",
    });

    expect(fetchMock).toHaveBeenCalledWith(
      url,
      expect.objectContaining({
        headers: new Headers({
          "Content-Type": "application/json",
        }),
      }),
    );
  });

  it("preserves a provided Content-Type header", async () => {
    const response = new Response(null, {
      status: 201,
    });

    const fetchMock = vi.fn().mockResolvedValue(response);
    vi.stubGlobal("fetch", fetchMock);

    const url = "https://headers.com";
    const body = { title: "Header Song" };

    await apiRequest(url, {
      method: "POST",
      body,
      headers: {
        "Content-Type": "application/vnd.api+json",
      },
      response: "ignore",
    });

    expect(fetchMock).toHaveBeenCalledWith(
      url,
      expect.objectContaining({
        headers: new Headers({
          "Content-Type": "application/vnd.api+json",
        }),
      }),
    );
  });

  it("sends FormData without JSON serialization", async () => {
    const response = new Response(null, {
      status: 201,
    });

    const fetchMock = vi.fn().mockResolvedValue(response);
    vi.stubGlobal("fetch", fetchMock);

    const url = "https://medeaofficial.com";

    const file = new File(["Let's settle the score"], "score.pdf", {
      type: "application/pdf",
    });

    const formData = new FormData();
    formData.append("file", file);

    await apiRequest(url, {
      method: "POST",
      body: formData,
      response: "ignore",
    });

    expect(fetchMock).toHaveBeenCalledWith(
      url,
      expect.objectContaining({
        body: formData,
      }),
    );
  });

  it("leaves request headers empty when sending FormData", async () => {
    const response = new Response(null, {
      status: 201,
    });

    const fetchMock = vi.fn().mockResolvedValue(response);
    vi.stubGlobal("fetch", fetchMock);

    const url = "https://medeaofficial.com";

    const file = new File(["Leave the headers empty!"], "score.pdf", {
      type: "application/pdf",
    });

    const formData = new FormData();
    formData.append("file", file);

    await apiRequest(url, {
      method: "POST",
      body: formData,
      response: "ignore",
    });

    expect(fetchMock).toHaveBeenCalledWith(
      url,
      expect.objectContaining({
        headers: new Headers(),
      }),
    );
  });

  it.each([400, 404, 500])(
    "throws ApiError for unsuccessful HTTP responses: %s",
    async (status) => {
      const response = new Response(null, {
        status,
      });

      vi.stubGlobal("fetch", vi.fn().mockResolvedValue(response));

      const result = apiRequest("https://||||||||||.com", {
        response: "ignore",
      });

      await expect(result).rejects.toThrow(ApiError);
      await expect(result).rejects.toMatchObject({ status });
    },
  );

  it("wraps network errors in ApiError", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockRejectedValue(new Error("Network error")),
    );

    const result = apiRequest("https://irrelevant.com");

    await expect(result).rejects.toThrow(ApiError);
  });

  it("wraps JSON parsing errors in ApiError", async () => {
    const response = new Response("Invalid JSON", {
      status: 200,
      headers: {
        "Content-Type": "application/json",
      },
    });

    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(response));

    const result = apiRequest("https://pelias.gr");

    await expect(result).rejects.toThrow(ApiError);
  });

  it("wraps custom response parser errors in ApiError", async () => {
    const response = new Response("Some Content (Graal)", {
      status: 200,
    });

    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(response));

    const responseParser = vi.fn().mockRejectedValue(new Error("Parser error"));

    const result = apiRequest("https://parsifal.com", {
      responseParser,
    });

    await expect(result).rejects.toThrow(ApiError);
  });
});
