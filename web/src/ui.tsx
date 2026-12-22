import { useEffect, useRef, useState, type ComponentProps, type ReactNode } from "react";
import { useChange } from "./hooks";

export const GRADES = ["9", "10", "11", "12"];

export function PageHeader(props: { title: string; about: string; action?: ReactNode }) {
  return (
    <header className="mb-6 flex flex-wrap items-end justify-between gap-3">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">{props.title}</h1>
        <p className="mt-1 text-sm text-soft">{props.about}</p>
      </div>
      {props.action}
    </header>
  );
}

export function Card({ className = "", ...rest }: ComponentProps<"section">) {
  return <section {...rest} className={`rounded-lg border border-line bg-white ${className}`} />;
}

const buttonStyles = {
  main: "bg-board text-white hover:bg-board-dark",
  plain: "border border-line bg-white hover:bg-page",
  danger: "text-red-700 hover:bg-red-50",
};

export function Button({
  look = "plain",
  className = "",
  ...rest
}: ComponentProps<"button"> & { look?: keyof typeof buttonStyles }) {
  return (
    <button
      type="button"
      {...rest}
      className={`min-h-10 rounded-md px-3.5 text-sm font-medium disabled:opacity-50 ${buttonStyles[look]} ${className}`}
    />
  );
}

export function Problem({ error }: { error: Error | null }) {
  if (!error) return null;
  return (
    <p role="alert" className="my-3 rounded-md bg-red-50 px-3 py-2 text-sm text-red-800">
      {error.message}
    </p>
  );
}

export function Waiting() {
  return <p className="py-12 text-center text-sm text-soft">Loading…</p>;
}

export function Nothing({ children }: { children: ReactNode }) {
  return (
    <p className="rounded-lg border border-dashed border-line px-4 py-12 text-center text-sm text-soft">
      {children}
    </p>
  );
}

const toneOf: Record<string, string> = {
  active: "bg-emerald-100 text-emerald-900",
  enrolled: "bg-emerald-100 text-emerald-900",
  "on-leave": "bg-amber-100 text-amber-900",
  graduated: "bg-sky-100 text-sky-900",
  declined: "bg-stone-200 text-stone-800",
  inactive: "bg-stone-200 text-stone-800",
};

/** Turns "on-leave" into "On leave". */
export function words(value: string): string {
  return value.charAt(0).toUpperCase() + value.slice(1).replaceAll("-", " ");
}

export function Tag({ value }: { value: string }) {
  return (
    <span
      className={`inline-block rounded px-2 py-0.5 text-xs font-medium whitespace-nowrap ${toneOf[value] ?? "bg-page text-soft"}`}
    >
      {words(value)}
    </span>
  );
}

const inputStyle =
  "min-h-10 w-full rounded-md border border-stone-400 bg-white px-3 py-2 text-base sm:text-sm";

export function Input({ className = "", ...rest }: ComponentProps<"input">) {
  return <input {...rest} className={`${inputStyle} ${className}`} />;
}

export function Select({
  options,
  className = "",
  ...rest
}: ComponentProps<"select"> & { options: (readonly [value: string, label: string])[] }) {
  return (
    <select {...rest} className={`${inputStyle} ${className}`}>
      {options.map(([value, label]) => (
        <option key={value} value={value}>
          {label}
        </option>
      ))}
    </select>
  );
}

export function TextArea(props: ComponentProps<"textarea">) {
  return <textarea rows={3} {...props} className={inputStyle} />;
}

export function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <label className="block text-sm">
      <span className="mb-1 block font-medium">{label}</span>
      {children}
    </label>
  );
}

export function Pair({ children }: { children: ReactNode }) {
  return <div className="grid gap-4 sm:grid-cols-2">{children}</div>;
}

/** A search box that waits until the person stops typing. */
export function Search(props: { label: string; onSearch: (text: string) => void }) {
  const { label, onSearch } = props;
  const [text, setText] = useState("");
  useEffect(() => {
    const timer = setTimeout(() => onSearch(text), 250);
    return () => clearTimeout(timer);
  }, [text, onSearch]);
  return (
    <Input
      type="search"
      aria-label={label}
      placeholder={label}
      value={text}
      onChange={(e) => setText(e.target.value)}
      className="sm:max-w-72"
    />
  );
}

export function Pager(props: {
  page: number;
  limit: number;
  total: number;
  onPage: (page: number) => void;
}) {
  const last = Math.max(1, Math.ceil(props.total / props.limit));
  return (
    <div className="mt-4 flex items-center justify-between gap-3 text-sm text-soft">
      <span>{props.total} in total</span>
      {last > 1 ? (
        <span className="flex items-center gap-2">
          <Button disabled={props.page <= 1} onClick={() => props.onPage(props.page - 1)}>
            Previous
          </Button>
          Page {props.page} of {last}
          <Button disabled={props.page >= last} onClick={() => props.onPage(props.page + 1)}>
            Next
          </Button>
        </span>
      ) : null}
    </div>
  );
}

/**
 * A form in a dialog that adds or changes one record. It sends what `read`
 * takes from the form, so a field that is not in the form is not sent, and
 * the server keeps its stored value.
 */
export function EditDialog(props: {
  title: string;
  path: string;
  id?: string | undefined;
  read: (form: FormData) => unknown;
  mayDelete?: boolean;
  onClose: () => void;
  children: ReactNode;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const save = useChange(props.onClose);
  const remove = useChange(props.onClose);
  const path = props.id ? `${props.path}/${props.id}` : props.path;
  useEffect(() => dialog.current?.showModal(), []);
  return (
    <dialog
      ref={dialog}
      onClose={props.onClose}
      aria-label={props.title}
      className="m-auto w-[calc(100%-1.5rem)] max-w-xl rounded-lg bg-white p-5 text-ink backdrop:bg-black/50 sm:p-6"
    >
      <h2 className="mb-4 text-lg font-bold">{props.title}</h2>
      <form
        className="space-y-4"
        onSubmit={(e) => {
          e.preventDefault();
          save.mutate({
            method: props.id ? "PATCH" : "POST",
            path,
            body: props.read(new FormData(e.currentTarget)),
          });
        }}
      >
        {props.children}
        <Problem error={save.error ?? remove.error} />
        <div className="flex flex-wrap gap-2 pt-2">
          {props.id && props.mayDelete ? (
            <Button
              look="danger"
              disabled={remove.isPending}
              onClick={() => {
                if (confirm("Delete this record? This cannot be undone.")) {
                  remove.mutate({ method: "DELETE", path });
                }
              }}
            >
              Delete
            </Button>
          ) : null}
          <Button className="ml-auto" onClick={props.onClose}>
            Cancel
          </Button>
          <Button type="submit" look="main" disabled={save.isPending}>
            {save.isPending ? "Saving…" : "Save"}
          </Button>
        </div>
      </form>
    </dialog>
  );
}

/** Reads one text field of a form. */
export function text(form: FormData, name: string): string {
  const value = form.get(name);
  return typeof value === "string" ? value : "";
}

/** Splits "a, b" into a list. */
export function list(form: FormData, name: string): string[] {
  return text(form, name)
    .split(",")
    .map((s) => s.trim())
    .filter(Boolean);
}
