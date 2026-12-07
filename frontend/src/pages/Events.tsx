import { useEffect, useState, useCallback } from "react";
import { usePageTitle } from "../components/ScrollManager";
import { Calendar, ShieldAlert, CheckCircle2, XCircle } from "lucide-react";
import { useAuth } from "../context/AuthContext";
import { Navbar } from "../components/Navbar";
import { Footer } from "../components/Footer";
import { api } from "../api";
import { type CampusEvent, type CreateEventResponse, type Facility } from "../types";

export function Events() {
  usePageTitle("Events");
  const { user } = useAuth();
  const isAdmin = Boolean(
    user &&
      (user.roles.includes("sports_director") || user.roles.includes("super_admin"))
  );

  const [events, setEvents] = useState<CampusEvent[]>([]);
  const [facilities, setFacilities] = useState<Facility[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);

  // Admin create blockout form state
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [facilityId, setFacilityId] = useState("");
  const [startTime, setStartTime] = useState("");
  const [endTime, setEndTime] = useState("");
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [createError, setCreateError] = useState<string | null>(null);
  const [createResult, setCreateResult] = useState<CreateEventResponse | null>(null);
  const [cancellingId, setCancellingId] = useState<string | null>(null);

  const fetchData = useCallback(async () => {
    setIsLoading(true);
    setLoadError(null);
    try {
      const [evList, facList] = await Promise.all([
        api.getEvents(),
        api.getFacilities(),
      ]);
      setEvents(evList);
      setFacilities(facList);
      setFacilityId((prev) => prev || facList[0]?.id || "");
    } catch (err: unknown) {
      setLoadError(err instanceof Error ? err.message : "Failed to load campus events");
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchData();
  }, [fetchData]);

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!title.trim() || !facilityId || !startTime || !endTime) {
      setCreateError("Event title, facility, start time, and end time are required.");
      return;
    }

    const parsedStart = new Date(startTime);
    const parsedEnd = new Date(endTime);
    if (Number.isNaN(parsedStart.getTime()) || Number.isNaN(parsedEnd.getTime())) {
      setCreateError("Please enter valid start and end timestamps.");
      return;
    }

    setIsSubmitting(true);
    setCreateError(null);
    setCreateResult(null);
    try {
      const res = await api.createEvent({
        title: title.trim(),
        description: description.trim(),
        facilityId,
        startTime: parsedStart.toISOString(),
        endTime: parsedEnd.toISOString(),
      });
      setCreateResult(res);
      setTitle("");
      setDescription("");
      await fetchData();
    } catch (err: unknown) {
      setCreateError(err instanceof Error ? err.message : "Failed to create event blockout");
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleCancelEvent = async (eventId: string) => {
    setCancellingId(eventId);
    setCreateError(null);
    try {
      await api.cancelEvent(eventId, "Cancelled by administrator");
      await fetchData();
    } catch (err: unknown) {
      setCreateError(err instanceof Error ? err.message : "Failed to cancel event");
    } finally {
      setCancellingId(null);
    }
  };

  return (
    <div className="flex min-h-screen flex-col bg-[var(--color-bg)]">
      <Navbar />
      <main id="main" className="flex-1 py-10 px-4 sm:px-6">
        <div className="mx-auto max-w-5xl space-y-8">
          <div>
            <h1 className="text-2xl font-bold tracking-tight text-[var(--color-ink)] sm:text-3xl">
              Campus Sports Events & Facility Blockouts
            </h1>
            <p className="mt-1 text-sm text-[var(--color-ink-soft)]">
              Official university tournaments and scheduled facility reservations (FR-08).
            </p>
          </div>

          {isAdmin && (
            <section className="rounded-2xl border border-[var(--color-border)] bg-[var(--color-card)] p-6 shadow-sm">
              <div className="flex items-center gap-2 mb-4">
                <ShieldAlert className="h-5 w-5 text-[var(--color-accent)]" />
                <h2 className="text-lg font-bold text-[var(--color-ink)]">
                  Create Event & Facility Blockout
                </h2>
              </div>
              <p className="text-xs text-[var(--color-ink-soft)] mb-4">
                Reserving a facility window atomically blocks overlapping court slots and issues 100% wallet refunds for conflicting confirmed bookings.
              </p>

              <form onSubmit={handleCreate} className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label htmlFor="event-title" className="block text-xs font-semibold text-[var(--color-ink)] mb-1">
                    Event Title
                  </label>
                  <input
                    id="event-title"
                    type="text"
                    value={title}
                    onChange={(e) => setTitle(e.target.value)}
                    placeholder="e.g. All-GIKI Padel Open"
                    className="w-full rounded-lg border border-[var(--color-border)] px-3 py-2 text-sm"
                    required
                  />
                </div>

                <div>
                  <label htmlFor="event-facility" className="block text-xs font-semibold text-[var(--color-ink)] mb-1">
                    Facility
                  </label>
                  <select
                    id="event-facility"
                    value={facilityId}
                    onChange={(e) => setFacilityId(e.target.value)}
                    className="w-full rounded-lg border border-[var(--color-border)] px-3 py-2 text-sm bg-[var(--color-card)]"
                    required
                  >
                    {facilities.map((f) => (
                      <option key={f.id} value={f.id}>
                        {f.name}
                      </option>
                    ))}
                  </select>
                </div>

                <div>
                  <label htmlFor="event-start" className="block text-xs font-semibold text-[var(--color-ink)] mb-1">
                    Start Date & Time
                  </label>
                  <input
                    id="event-start"
                    type="datetime-local"
                    value={startTime}
                    onChange={(e) => setStartTime(e.target.value)}
                    className="w-full rounded-lg border border-[var(--color-border)] px-3 py-2 text-sm"
                    required
                  />
                </div>

                <div>
                  <label htmlFor="event-end" className="block text-xs font-semibold text-[var(--color-ink)] mb-1">
                    End Date & Time
                  </label>
                  <input
                    id="event-end"
                    type="datetime-local"
                    value={endTime}
                    onChange={(e) => setEndTime(e.target.value)}
                    className="w-full rounded-lg border border-[var(--color-border)] px-3 py-2 text-sm"
                    required
                  />
                </div>

                <div className="sm:col-span-2">
                  <label htmlFor="event-desc" className="block text-xs font-semibold text-[var(--color-ink)] mb-1">
                    Description
                  </label>
                  <input
                    id="event-desc"
                    type="text"
                    value={description}
                    onChange={(e) => setDescription(e.target.value)}
                    placeholder="Optional event details"
                    className="w-full rounded-lg border border-[var(--color-border)] px-3 py-2 text-sm"
                  />
                </div>

                <div className="sm:col-span-2 flex items-center gap-4">
                  <button
                    type="submit"
                    disabled={isSubmitting}
                    className="rounded-md bg-[var(--color-maroon)] px-4 py-2 text-sm font-semibold text-white hover:bg-[var(--color-maroon-dark)] disabled:opacity-50 cursor-pointer"
                  >
                    {isSubmitting ? "Reserving..." : "Reserve & Block Facility"}
                  </button>
                </div>
              </form>

              {createError && (
                <div role="alert" className="mt-4 rounded-lg border border-red-200 bg-red-50 p-3 text-xs text-red-800">
                  {createError}
                </div>
              )}

              {createResult && (
                <div role="status" className="mt-4 rounded-lg border border-emerald-200 bg-emerald-50 p-3 text-xs text-emerald-900 flex items-center gap-2">
                  <CheckCircle2 className="h-4 w-4 shrink-0" />
                  <span>
                    Event reserved: {createResult.blockedSlotsCount} slot(s) blocked,{" "}
                    {createResult.refundedBookingsCount} conflicting booking(s) cancelled &amp; refunded.
                  </span>
                </div>
              )}
            </section>
          )}

          <section className="space-y-4">
            <h2 className="text-lg font-bold text-[var(--color-ink)]">Scheduled Events</h2>

            {isLoading && (
              <div className="rounded-2xl border border-[var(--color-border)] bg-[var(--color-card)] p-8 text-center text-sm text-[var(--color-ink-soft)]">
                Loading campus events...
              </div>
            )}

            {!isLoading && loadError && (
              <div role="alert" className="rounded-2xl border border-red-200 bg-red-50 p-6 text-sm text-red-800">
                {loadError}
              </div>
            )}

            {!isLoading && !loadError && events.length === 0 && (
              <div className="rounded-2xl border border-[var(--color-border)] bg-[var(--color-card)] p-8 text-center text-sm text-[var(--color-ink-soft)]">
                No university events scheduled yet.
              </div>
            )}

            {!isLoading && !loadError && events.length > 0 && (
              <div className="space-y-4">
                {events.map((ev) => (
                  <article
                    key={ev.id}
                    className="rounded-2xl border border-[var(--color-border)] bg-[var(--color-card)] p-5 shadow-sm space-y-3"
                  >
                    <div className="flex flex-wrap items-start justify-between gap-3">
                      <div>
                        <div className="flex items-center gap-2">
                          <Calendar className="h-4 w-4 text-[var(--color-accent)]" />
                          <h3 className="text-base font-bold text-[var(--color-ink)]">{ev.title}</h3>
                          <span
                            className={`rounded-full px-2.5 py-0.5 text-xs font-semibold ${
                              ev.status === "CONFIRMED"
                                ? "bg-emerald-100 text-emerald-800"
                                : "bg-slate-100 text-slate-700"
                            }`}
                          >
                            {ev.status}
                          </span>
                        </div>
                        {ev.description && (
                          <p className="mt-1 text-xs text-[var(--color-ink-soft)]">{ev.description}</p>
                        )}
                      </div>

                      {isAdmin && ev.status === "CONFIRMED" && (
                        <button
                          onClick={() => handleCancelEvent(ev.id)}
                          disabled={cancellingId === ev.id}
                          className="inline-flex items-center gap-1 rounded-md border border-red-200 bg-red-50 px-3 py-1.5 text-xs font-semibold text-red-800 hover:bg-red-100 disabled:opacity-50 cursor-pointer"
                        >
                          <XCircle className="h-3.5 w-3.5" />
                          {cancellingId === ev.id ? "Cancelling..." : "Cancel Event"}
                        </button>
                      )}
                    </div>

                    {ev.blockouts.length > 0 && (
                      <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                        {ev.blockouts.map((blk) => (
                          <div
                            key={blk.id}
                            className="rounded-lg border border-[var(--color-border)] bg-[var(--color-surface)] px-3 py-2 text-xs text-[var(--color-ink)]"
                          >
                            <div className="font-semibold">{blk.facilityName}</div>
                            <div className="text-[var(--color-ink-soft)]">
                              {new Date(blk.startTime).toLocaleString()} – {new Date(blk.endTime).toLocaleString()}
                            </div>
                            {blk.cancelledBookingsCount > 0 && (
                              <div className="mt-1 text-xs text-amber-800">
                                {blk.cancelledBookingsCount} conflicting booking(s) refunded
                              </div>
                            )}
                          </div>
                        ))}
                      </div>
                    )}
                  </article>
                ))}
              </div>
            )}
          </section>
        </div>
      </main>
      <div className="mx-auto w-full max-w-6xl px-4 pb-8 sm:px-6">
        <Footer />
      </div>
    </div>
  );
}
