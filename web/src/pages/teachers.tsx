import { useCallback, useState } from "react";
import type { Teacher } from "../api";
import { useList, useSession } from "../hooks";
import {
  Button,
  Card,
  EditDialog,
  Field,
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

export default function TeachersPage() {
  const { can } = useSession();
  const [filter, setFilter] = useState({ q: "", page: 1 });
  const [editing, setEditing] = useState<Teacher | "new" | null>(null);
  const { data, error } = useList<Teacher>("/api/teachers", filter);
  const search = useCallback((q: string) => setFilter({ q, page: 1 }), []);
  return (
    <>
      <PageHeader
        title="Teachers"
        about="The faculty directory."
        action={
          can("teachers.write") ? (
            <Button look="main" onClick={() => setEditing("new")}>
              Add teacher
            </Button>
          ) : null
        }
      />
      <div className="mb-4">
        <Search label="Search by name or subject" onSearch={search} />
      </div>
      <Problem error={error} />
      {!data ? (
        error ? null : (
          <Waiting />
        )
      ) : data.items.length === 0 ? (
        <Nothing>No teacher matches.</Nothing>
      ) : (
        <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {data.items.map((t) => (
            <li key={t.id}>
              <Card className="flex h-full flex-col p-4 text-sm">
                <div className="flex items-start justify-between gap-2">
                  <h2 className="text-base font-semibold">{t.name}</h2>
                  <Tag value={t.status} />
                </div>
                <p className="text-soft">{t.subjects.join(", ")}</p>
                {t.bio ? <p className="mt-2">{t.bio}</p> : null}
                <p className="mt-2 break-words text-soft">
                  {t.email}
                  {t.phone ? <span className="block">{t.phone}</span> : null}
                </p>
                {can("teachers.write") ? (
                  <Button
                    className="mt-3 self-start"
                    aria-label={`Edit ${t.name}`}
                    onClick={() => setEditing(t)}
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
        <TeacherDialog
          teacher={editing === "new" ? undefined : editing}
          onClose={() => setEditing(null)}
        />
      ) : null}
    </>
  );
}

function TeacherDialog(props: { teacher: Teacher | undefined; onClose: () => void }) {
  const t = props.teacher;
  return (
    <EditDialog
      title={t?.name ?? "New teacher"}
      path="/api/teachers"
      id={t?.id}
      mayDelete
      onClose={props.onClose}
      read={(form) => ({
        name: text(form, "name"),
        email: text(form, "email"),
        phone: text(form, "phone"),
        status: text(form, "status"),
        subjects: list(form, "subjects"),
        bio: text(form, "bio"),
      })}
    >
      <Pair>
        <Field label="Name">
          <Input name="name" defaultValue={t?.name} required />
        </Field>
        <Field label="Email">
          <Input type="email" name="email" defaultValue={t?.email} required />
        </Field>
        <Field label="Phone">
          <Input type="tel" name="phone" defaultValue={t?.phone} />
        </Field>
        <Field label="Status">
          <Select
            name="status"
            defaultValue={t?.status}
            options={["active", "on-leave", "inactive"].map((s) => [s, words(s)] as const)}
          />
        </Field>
      </Pair>
      <p className="text-sm text-soft">Only an active teacher can see their students.</p>
      <Field label="Subjects, with commas between them">
        <Input name="subjects" defaultValue={t?.subjects.join(", ")} />
      </Field>
      <Field label="About">
        <TextArea name="bio" defaultValue={t?.bio} />
      </Field>
    </EditDialog>
  );
}
