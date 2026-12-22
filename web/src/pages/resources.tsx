import { useCallback, useState } from "react";
import type { Resource, Teacher } from "../api";
import { useList, useSession } from "../hooks";
import {
  Button,
  Card,
  EditDialog,
  Field,
  GRADES,
  Input,
  list,
  Nothing,
  PageHeader,
  Pager,
  Pair,
  Problem,
  Search,
  Select,
  Tag,
  text,
  TextArea,
  Waiting,
  words,
} from "../ui";

const types = ["lesson-plan", "worksheet", "video", "link", "assessment"];

export default function ResourcesPage() {
  const { can } = useSession();
  const [filter, setFilter] = useState({ q: "", type: "", page: 1 });
  const [editing, setEditing] = useState<Resource | "new" | null>(null);
  const { data, error } = useList<Resource>("/api/resources", filter);
  const teachers = useList<Teacher>("/api/teachers", { limit: 100 });
  const search = useCallback((q: string) => setFilter((f) => ({ ...f, q, page: 1 })), []);
  const owner = (id: string) =>
    id ? (teachers.data?.items.find((t) => t.id === id)?.name ?? "…") : "The school";
  return (
    <>
      <PageHeader
        title="Resources"
        about="Lesson plans, worksheets, videos and tests that teachers share."
        action={
          can("resources.write.own") || can("resources.write.all") ? (
            <Button look="main" onClick={() => setEditing("new")}>
              Add resource
            </Button>
          ) : null
        }
      />
      <div className="mb-4 grid gap-2 sm:flex">
        <Search label="Search the library" onSearch={search} />
        <Select
          aria-label="Type"
          className="sm:w-44"
          value={filter.type}
          onChange={(e) => setFilter({ ...filter, type: e.target.value, page: 1 })}
          options={[["", "All types"], ...types.map((t) => [t, words(t)] as const)]}
        />
      </div>
      <Problem error={error ?? teachers.error} />
      {!data ? (
        error ? null : (
          <Waiting />
        )
      ) : data.items.length === 0 ? (
        <Nothing>No resource matches.</Nothing>
      ) : (
        <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {data.items.map((r) => (
            <li key={r.id}>
              <Card className="flex h-full flex-col p-4 text-sm">
                <div className="mb-2">
                  <Tag value={r.type} />
                </div>
                <h2 className="text-base font-semibold">
                  {r.url ? (
                    <a
                      href={r.url}
                      target="_blank"
                      rel="noreferrer"
                      className="underline decoration-line underline-offset-4 hover:decoration-board"
                    >
                      {r.title}
                    </a>
                  ) : (
                    r.title
                  )}
                </h2>
                <p className="mt-1 flex-1">{r.description}</p>
                <p className="mt-3 text-xs text-soft">
                  {[r.subject, `Grade ${r.grade}`, owner(r.teacherId)].filter(Boolean).join(", ")}
                </p>
                {r.tags.length ? (
                  <p className="mt-1 text-xs text-soft">Tags: {r.tags.join(", ")}</p>
                ) : null}
                {r.canEdit ? (
                  <Button
                    className="mt-3 self-start"
                    aria-label={`Edit ${r.title}`}
                    onClick={() => setEditing(r)}
                  >
                    Edit
                  </Button>
                ) : null}
              </Card>
            </li>
          ))}
        </ul>
      )}
      {data ? <Pager {...data} onPage={(page) => setFilter({ ...filter, page })} /> : null}
      {editing ? (
        <ResourceDialog
          resource={editing === "new" ? undefined : editing}
          onClose={() => setEditing(null)}
        />
      ) : null}
    </>
  );
}

function ResourceDialog(props: { resource: Resource | undefined; onClose: () => void }) {
  const r = props.resource;
  return (
    <EditDialog
      title={r?.title ?? "New resource"}
      path="/api/resources"
      id={r?.id}
      mayDelete
      onClose={props.onClose}
      read={(form) => ({
        title: text(form, "title"),
        description: text(form, "description"),
        subject: text(form, "subject"),
        grade: text(form, "grade"),
        type: text(form, "type"),
        url: text(form, "url"),
        tags: list(form, "tags"),
      })}
    >
      <Field label="Title">
        <Input name="title" defaultValue={r?.title} required />
      </Field>
      <Field label="Description">
        <TextArea name="description" defaultValue={r?.description} />
      </Field>
      <Pair>
        <Field label="Type">
          <Select
            name="type"
            defaultValue={r?.type}
            options={types.map((t) => [t, words(t)] as const)}
          />
        </Field>
        <Field label="Grade">
          <Select
            name="grade"
            defaultValue={r?.grade}
            options={GRADES.map((g) => [g, `Grade ${g}`] as const)}
          />
        </Field>
        <Field label="Subject">
          <Input name="subject" defaultValue={r?.subject} />
        </Field>
        <Field label="Web address">
          <Input type="url" name="url" defaultValue={r?.url} placeholder="https://" />
        </Field>
      </Pair>
      <Field label="Tags, with commas between them">
        <Input name="tags" defaultValue={r?.tags.join(", ")} />
      </Field>
    </EditDialog>
  );
}
