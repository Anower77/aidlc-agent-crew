"use client";

import { Fragment, useEffect, useRef, useState, type FormEvent } from "react";
import { ApiError, type MessagePart } from "@/lib/api/types";
import { postMessages } from "@/lib/api/client";
import { MessagePartView } from "@/components/message-part";

const SUGGESTED_QUESTIONS = [
  "Which products are out of stock?",
  "Which products are running low?",
  "Which products should I reorder first?",
];

type ChatItem =
  | { id: number; kind: "user"; text: string }
  | { id: number; kind: "assistant"; parts: MessagePart[] }
  | { id: number; kind: "error"; message: string; code: string; details: string[] };

function shopDate(now: Date): string {
  const weekday = new Intl.DateTimeFormat("en-GB", { weekday: "long", timeZone: "UTC" }).format(now);
  const day = new Intl.DateTimeFormat("en-GB", { day: "numeric", timeZone: "UTC" }).format(now);
  const month = new Intl.DateTimeFormat("en-GB", { month: "short", timeZone: "UTC" }).format(now);
  const year = new Intl.DateTimeFormat("en-GB", { year: "numeric", timeZone: "UTC" }).format(now);
  return `${weekday} ${day} ${month} ${year}`;
}

function errorText(error: unknown): { message: string; code: string; details: string[] } {
  if (error instanceof ApiError) {
    return {
      message: error.message || "The shop did not answer.",
      code: error.code,
      details: error.details,
    };
  }
  if (error instanceof Error && error.message) {
    return { message: error.message, code: "", details: [] };
  }
  return { message: "The shop did not answer.", code: "", details: [] };
}

export function ChatScreen() {
  const [items, setItems] = useState<ChatItem[]>([]);
  const [draft, setDraft] = useState("");
  const [pending, setPending] = useState(false);
  const [priorProductIds, setPriorProductIds] = useState<number[] | null>(null);
  const nextId = useRef(1);
  const sending = useRef(false);
  const mainRef = useRef<HTMLElement>(null);

  const today = shopDate(new Date());

  useEffect(() => {
    const main = mainRef.current;
    if (!main) {
      return;
    }
    main.scrollTop = main.scrollHeight;
  }, [items, pending]);

  function takeId(): number {
    const id = nextId.current;
    nextId.current += 1;
    return id;
  }

  async function ask(text: string) {
    if (sending.current) {
      return;
    }
    sending.current = true;
    setItems((current) => [...current, { id: takeId(), kind: "user", text }]);
    setPending(true);
    try {
      const request = priorProductIds === null ? { text } : { text, prior_product_ids: priorProductIds };
      const response = await postMessages(request);
      setPriorProductIds(response.product_ids);
      setItems((current) => [...current, { id: takeId(), kind: "assistant", parts: response.parts }]);
    } catch (error) {
      const parsed = errorText(error);
      setItems((current) => [...current, { id: takeId(), kind: "error", ...parsed }]);
    } finally {
      sending.current = false;
      setPending(false);
    }
  }

  function onSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const text = draft.trim();
    if (!text || sending.current) {
      return;
    }
    setDraft("");
    void ask(text);
  }

  function onSuggest(question: string) {
    if (sending.current) {
      return;
    }
    void ask(question);
  }

  const empty = items.length === 0 && !pending;

  return (
    <div className="min-h-dvh bg-[#F4F7F2] text-[#142018] min-[500px]:grid min-[500px]:place-items-center min-[500px]:bg-[#DDE1E8]">
      <section className="flex h-dvh w-full flex-col overflow-hidden bg-[#F4F7F2] min-[500px]:h-[min(844px,100dvh)] min-[500px]:w-[390px] min-[500px]:rounded-[36px] min-[500px]:shadow-[0_18px_50px_rgba(20,24,33,0.28)]">
        <header className="shrink-0 bg-[#146C43] px-4 py-4 text-white">
          <p className="text-sm font-extrabold">Example shop</p>
          <p className="text-[11px] text-white/80" suppressHydrationWarning>
            {today} · ask in your own words
          </p>
        </header>
        <main
          ref={mainRef}
          className={
            empty
              ? "flex min-h-0 flex-1 flex-col justify-end gap-2 px-3 py-4"
              : "min-h-0 flex-1 space-y-3 overflow-y-auto px-3 py-4 text-sm leading-snug"
          }
        >
          {empty
            ? SUGGESTED_QUESTIONS.map((question) => (
                <button
                  key={question}
                  type="button"
                  onClick={() => onSuggest(question)}
                  className="rounded-2xl bg-white px-3 py-3 text-left text-sm font-semibold"
                >
                  {question}
                </button>
              ))
            : null}
          {items.map((item) => {
            if (item.kind === "user") {
              return (
                <p
                  key={item.id}
                  className="ml-auto max-w-[85%] rounded-2xl rounded-br-md bg-[#146C43] px-3 py-2.5 font-semibold text-white"
                >
                  {item.text}
                </p>
              );
            }
            if (item.kind === "error") {
              return (
                <div key={item.id} className="max-w-[88%] rounded-2xl rounded-bl-md bg-white px-3 py-2.5">
                  <p>{item.message}</p>
                  {item.code ? (
                    <p className="mt-1 text-[11px] font-bold tracking-wide text-[#5E6B62] uppercase">{item.code}</p>
                  ) : null}
                  {item.details.length > 0 ? (
                    <ul className="mt-2 space-y-1 text-[#5E6B62]">
                      {item.details.map((detail, index) => (
                        <li key={`${detail}-${index}`}>{detail}</li>
                      ))}
                    </ul>
                  ) : null}
                </div>
              );
            }
            return (
              <Fragment key={item.id}>
                {item.parts.map((part, index) => (
                  <MessagePartView key={`${item.id}-${index}`} part={part} />
                ))}
              </Fragment>
            );
          })}
          {pending ? (
            <p className="inline-flex items-center gap-2 rounded-2xl rounded-bl-md bg-white px-3 py-2.5 font-semibold text-[#5E6B62]">
              <span className="inline-block h-2 w-2 animate-pulse rounded-full bg-[#146C43]" />
              Thinking
            </p>
          ) : null}
        </main>
        <footer className="shrink-0 border-t border-[#E6EEE8] bg-white px-3 py-3">
          <form onSubmit={onSubmit}>
            <label htmlFor="question" className="mb-1 block text-[11px] font-bold tracking-wide text-[#5E6B62] uppercase">
              Question
            </label>
            <div className="flex items-center gap-2">
              <input
                id="question"
                value={draft}
                onChange={(event) => setDraft(event.target.value)}
                placeholder="Ask in your own words"
                className="min-w-0 flex-1 rounded-full border border-[#D5E0D8] bg-[#F4F7F2] px-4 py-3 text-sm font-semibold"
              />
              <button type="submit" className="shrink-0 rounded-full bg-[#146C43] px-4 py-3 text-sm font-bold text-white">
                Send
              </button>
            </div>
          </form>
        </footer>
      </section>
    </div>
  );
}
