import { useCallback, useState } from "react";
import type { SchoolClass, Teacher } from "../api";
import { useList, useSession } from "../hooks";
import {
  Button,
  Card,
  EditDialog,
  Field,
  GRADES,
  Input,
  Nothing,
  PageHeader,
  Pager,
  Pair,
  Problem,
  Search,
  Select,
  text,
  Waiting,
} from "../ui";

const columns = "md:grid md:grid-cols-[1.4fr_1fr_1.2fr_5rem_5rem_4.5rem] md:gap-4 md:items-center";

export default function ClassesPage() {
  const { can } = useSession();
  const [filter, setFilter] = useState({ q: "", page: 1 });
  const [editing, setEditing] = useState<SchoolClass | "new" | null>(null);
  const { data, error } = useList<SchoolClass>("/api/classes", filter);
  const teachers = useList<Teacher>("/api/teachers", { limit: 100 });
  const search = useCallback((q: string) => setFilter({ q, page: 1 }), []);
  const teacherName = (id: string) =>
    id ? (teachers.data?.items.find((t) => t.id === id)?.name ?? "…") : "No teacher";
  return (
    <>
      <PageHeader
        title="Classes"
        about="Who teaches what, where and when. The teacher of a class sees its students."
        action={
          can("classes.write") ? (
            <Button look="main" onClick={() => setEditing("new")}>
              Add class
            </Button>
          ) : null
        }
      />
      <div className="mb-4">
        <Search label="Search classes" onSearch={search} />
      </div>
      <Problem error={error ?? teachers.error} />
      {!data ? (
        error ? null : (
          <Waiting />
        )
      ) : data.items.length === 0 ? (
        <Nothing>No class matches.</Nothing>
      ) : (
        <Card>
          <div
            aria-hidden
            className={`hidden border-b border-line px-4 py-3 text-xs font-semibold text-soft ${columns}`}
          >
            <span>Class</span>
            <span>Teacher</span>
            <span>Schedule</span>
            <span>Room</span>
            <span>Students</span>
          </div>
          <ul className="divide-y divide-line text-sm">
            {data.items.map((c) => (
              <li key={c.id} className={`space-y-1 px-4 py-3 md:space-y-0 ${columns}`}>
                <span className="block font-semibold">
                  {c.name}
                  <span className="block text-xs font-normal text-soft">
                    {[c.subject, `Grade ${c.grade}`].filter(Boolean).join(", ")}
                  </span>
                </span>
                <span className="block">{teacherName(c.teacherId)}</span>
                <span className="block">{c.schedule}</span>
                <span className="block">{c.room}</span>
                <span className="block tabular-nums">
                  {c.enrolled} of {c.capacity}
                  <span className="md:hidden"> students</span>
                </span>
                {can("classes.write") ? (
                  <Button aria-label={`Edit ${c.name}`} onClick={() => setEditing(c)}>
                    Edit
                  </Button>
                ) : null}
              </li>
            ))}
          </ul>
        </Card>
      )}
      {data ? <Pager {...data} onPage={(page) => setFilter({ ...filter, page })} /> : null}
      {editing ? (
        <ClassDialog
          cls={editing === "new" ? undefined : editing}
          teachers={teachers.data?.items ?? []}
          teachersError={teachers.error}
          onClose={() => setEditing(null)}
        />
      ) : null}
    </>
  );
}

function ClassDialog(props: {
  cls: SchoolClass | undefined;
  /** Empty until the list has loaded. It may not hold every teacher. */
  teachers: Teacher[];
  teachersError: Error | null;
  onClose: () => void;
}) {
  const c = props.cls;
  const current = c?.teacherId ?? "";
  // Kept here and not read from the form: a select falls back to its first
  // option when the chosen one is missing, and that would be "No teacher".
  const [teacherId, setTeacherId] = useState(current);
  const isListed = !current || props.teachers.some((t) => t.id === current);
  const { can } = useSession();
  return (
    <EditDialog
      title={c?.name ?? "New class"}
      path="/api/classes"
      id={c?.id}
      mayDelete={can("classes.delete")}
      onClose={props.onClose}
      read={(form) => ({
        name: text(form, "name"),
        subject: text(form, "subject"),
        grade: text(form, "grade"),
        ...(teacherId === current ? {} : teacherId ? { teacherId } : { removeTeacher: true }),
        room: text(form, "room"),
        schedule: text(form, "schedule"),
        capacity: Number(text(form, "capacity")),
      })}
    >
      <Pair>
        <Field label="Name">
          <Input name="name" defaultValue={c?.name} required />
        </Field>
        <Field label="Subject">
          <Input name="subject" defaultValue={c?.subject} />
        </Field>
        <Field label="Grade">
          <Select
            name="grade"
            defaultValue={c?.grade}
            options={GRADES.map((g) => [g, `Grade ${g}`] as const)}
          />
        </Field>
        <Field label="Teacher">
          <Select
            value={teacherId}
            onChange={(e) => setTeacherId(e.target.value)}
            options={[
              ["", "No teacher"],
              ...(isListed ? [] : [[current, "The current teacher"] as const]),
              ...props.teachers.map((t) => [t.id, t.name] as const),
            ]}
          />
        </Field>
        <Field label="Schedule">
          <Input name="schedule" defaultValue={c?.schedule} />
        </Field>
        <Field label="Room">
          <Input name="room" defaultValue={c?.room} />
        </Field>
        <Field label="Places">
          <Input
            type="number"
            name="capacity"
            min={1}
            max={500}
            defaultValue={c?.capacity ?? 25}
            required
          />
        </Field>
      </Pair>
      <Problem error={props.teachersError} />
    </EditDialog>
  );
}
