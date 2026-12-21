import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, expect, test, vi } from "vitest";
import { exampleFactory, exampleMe, exampleNotFound, exampleRun } from "./examples";
import { useFactory, usePerson, useRun } from "./useLive";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  vi.useRealTimers();
});

interface Source {
  url: string;
  closed: boolean;
  send: (data: unknown) => void;
}

// webApi stands in for the web API. runs gives the answer for a run by how
// often it was asked for.
function webApi(run: (asked: number) => { status: number; body: unknown }) {
  const sources: Source[] = [];
  let asked = 0;
  vi.stubGlobal(
    "fetch",
    vi.fn(async (path: string) => {
      if (path === "/api/v1/me") {
        return new Response(JSON.stringify(exampleMe));
      }
      if (path === "/api/v1/factory") {
        return new Response(JSON.stringify(exampleFactory));
      }
      const found = run(asked++);
      return new Response(JSON.stringify(found.body), { status: found.status });
    }),
  );
  vi.stubGlobal(
    "EventSource",
    class {
      closed = false;
      private listener: (event: { data: string }) => void = () => {};
      constructor(readonly url: string) {
        sources.push({
          url,
          get closed() {
            return self.closed;
          },
          send: (data) => this.listener({ data: JSON.stringify(data) }),
        });
        // eslint-disable-next-line @typescript-eslint/no-this-alias
        const self = this;
      }
      addEventListener(name: string, listener: (event: { data: string }) => void) {
        if (name === "run") {
          this.listener = listener;
        }
      }
      close() {
        this.closed = true;
      }
    },
  );
  return sources;
}

test("the person and the factory load once", async () => {
  webApi(() => ({ status: 200, body: exampleRun }));

  const person = renderHook(() => usePerson());
  const factory = renderHook(() => useFactory());

  expect(person.result.current.state).toBe("loading");
  await waitFor(() => expect(person.result.current).toEqual({ state: "ready", value: exampleMe }));
  await waitFor(() => expect(factory.result.current.state).toBe("ready"));
});

test("a run loads, then follows the events of the web API", async () => {
  const sources = webApi(() => ({ status: 200, body: exampleRun }));

  const { result, unmount } = renderHook(() => useRun("latest"));
  await waitFor(() => expect(result.current.state).toBe("ready"));
  expect(sources[0].url).toBe("/api/v1/runs/latest/events");

  act(() => sources[0].send({ ...exampleRun, status: "failed" }));
  expect(result.current).toMatchObject({ state: "ready", value: { status: "failed" } });

  unmount();
  expect(sources[0].closed).toBe(true);
});

test("a run that is not there yet is asked for again, and shows when it starts", async () => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  webApi((asked) => (asked === 0 ? { status: 404, body: exampleNotFound } : { status: 200, body: exampleRun }));

  const { result } = renderHook(() => useRun("latest"));
  await waitFor(() => expect(result.current.state).toBe("missing"));

  await act(() => vi.advanceTimersByTimeAsync(5000));
  await waitFor(() => expect(result.current.state).toBe("ready"));
});

test("a web API that does not answer gives a message that says so", async () => {
  vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("Failed to fetch")));

  const { result } = renderHook(() => useFactory());

  await waitFor(() => expect(result.current.state).toBe("failed"));
  expect(result.current).toMatchObject({ message: expect.stringContaining("did not answer") });
});
