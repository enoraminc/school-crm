import { useCallback, useState } from "react";
import type { Guardian, SchoolClass, Student } from "../api";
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
  Tag,
  text,
  TextArea,
  Waiting,
  words,
} from "../ui";

const statuses = ["active", "inactive", "graduated"];
const columns = "md:grid md:grid-cols-[1.3fr_4rem_6rem_1.5fr_1.5fr_4.5rem] md:gap-4 md:items-start";

export default function StudentsPage() {
  const { can } = useSession();
  const [filter, setFilter] = useState({ q: "", grade: "", status: "", classId: "", page: 1 });
  const [editing, setEditing] = useState<Student | "new" | null>(null);
  const students = useList<Student>("/api/students", filter);
  const classes = useList<SchoolClass>("/api/classes", { limit: 100 });
  const search = useCallback((q: string) => setFilter((f) => ({ ...f, q, page: 1 })), []);
  const className = (id: string) => classes.data?.items.find((c) => c.id === id)?.name ?? "…";
  const all = can("students.read.all");

  return (
    <>
      <PageHeader
        title="Students"
        about={
          all
            ? "Records, guardians and classes."
            : "The students in your classes. The office keeps guardian contacts and notes."
        }
        action={
          can("students.write") ? (
            <Button look="main" onClick={() => setEditing("new")}>
              Add student
            </Button>
          ) : null
        }
      />
      <div className="mb-4 grid gap-2 sm:flex">
        <Search label="Search students or guardians" onSearch={search} />
        <Select
          aria-label="Grade"
          className="sm:w-36"
          value={filter.grade}
          onChange={(e) => setFilter({ ...filter, grade: e.target.value, page: 1 })}
          options={[["", "All grades"], ...GRADES.map((g) => [g, `Grade ${g}`] as const)]}
        />
        <Select
          aria-label="Status"
          className="sm:w-40"
          value={filter.status}
          onChange={(e) => setFilter({ ...filter, status: e.target.value, page: 1 })}
          options={[["", "All statuses"], ...statuses.map((s) => [s, words(s)] as const)]}
        />
        <Select
          aria-label="Class"
          className="sm:w-52"
          value={filter.classId}
          onChange={(e) => setFilter({ ...filter, classId: e.target.value, page: 1 })}
          options={[
            ["", "All classes"],
            ...(classes.data?.items ?? []).map((c) => [c.id, c.name] as const),
          ]}
        />
      </div>
      <Problem error={students.error ?? classes.error} />
      {!students.data ? (
        students.error ? null : (
          <Waiting />
        )
      ) : students.data.items.length === 0 ? (
        <Nothing>No student matches.</Nothing>
      ) : (
        <Card>
          <div
            aria-hidden
            className={`hidden border-b border-line px-4 py-3 text-xs font-semibold text-soft ${columns}`}
          >
            <span>Student</span>
            <span>Grade</span>
            <span>Status</span>
            <span>Guardians</span>
            <span>Classes</span>
          </div>
          <ul className="divide-y divide-line text-sm">
            {students.data.items.map((s) => (
              <li key={s.id} className={`space-y-2 px-4 py-3 md:space-y-0 ${columns}`}>
                <span className="block font-semibold">
                  {s.lastName}, {s.firstName}
                </span>
                <span className="mr-2">
                  <span className="md:hidden">Grade </span>
                  {s.grade}
                </span>
                <span>
                  <Tag value={s.status} />
                </span>
                <ul className="space-y-1">
                  {s.guardians.map((g, i) => (
                    <li key={i}>
                      {g.name}
                      {g.relation ? <span className="text-soft">, {g.relation}</span> : null}
                      {g.phone ? <span className="block text-xs text-soft">{g.phone}</span> : null}
                    </li>
                  ))}
                </ul>
                <span className="block text-soft">{s.classIds.map(className).join(", ")}</span>
                {can("students.write") ? (
                  <Button
                    aria-label={`Edit ${s.firstName} ${s.lastName}`}
                    onClick={() => setEditing(s)}
                  >
                    Edit
                  </Button>
                ) : null}
              </li>
            ))}
          </ul>
        </Card>
      )}
      {students.data ? (
        <Pager {...students.data} onPage={(page) => setFilter({ ...filter, page })} />
      ) : null}
      {editing ? (
        <StudentDialog
          student={editing === "new" ? undefined : editing}
          classes={classes.data?.items}
          classesError={classes.error}
          onClose={() => setEditing(null)}
        />
      ) : null}
    </>
  );
}

function StudentDialog(props: {
  student: Student | undefined;
  /** Undefined until the list has loaded. It may not hold every class. */
  classes: SchoolClass[] | undefined;
  classesError: Error | null;
  onClose: () => void;
}) {
  const s = props.student;
  const enrolled = s?.classIds ?? [];
  const shown = (props.classes ?? []).map((c) => c.id);
  const notShown = enrolled.filter((id) => !shown.includes(id)).length;
  const { can } = useSession();
  // Each row keeps its key, so removing one does not mix up the others.
  const [rows, setRows] = useState(() =>
    (s?.guardians ?? []).map((guardian, key) => ({ key, guardian })),
  );
  const addRow = () =>
    setRows([
      ...rows,
      { key: Math.max(-1, ...rows.map((r) => r.key)) + 1, guardian: { name: "", relation: "" } },
    ]);
  return (
    <EditDialog
      title={s ? `${s.firstName} ${s.lastName}` : "New student"}
      path="/api/students"
      id={s?.id}
      mayDelete={can("students.delete")}
      onClose={props.onClose}
      read={(form) => {
        const ticked = form.getAll("classIds").map(String);
        return {
          firstName: text(form, "firstName"),
          lastName: text(form, "lastName"),
          grade: text(form, "grade"),
          status: text(form, "status"),
          notes: text(form, "notes"),
          // Only a class that the person could see and untick is removed.
          addClassIds: ticked.filter((id) => !enrolled.includes(id)),
          removeClassIds: enrolled.filter((id) => shown.includes(id) && !ticked.includes(id)),
          guardians: rows.map(({ key }): Guardian => ({
            name: text(form, `guardian-${key}-name`),
            relation: text(form, `guardian-${key}-relation`),
            email: text(form, `guardian-${key}-email`),
            phone: text(form, `guardian-${key}-phone`),
          })),
        };
      }}
    >
      <Pair>
        <Field label="First name">
          <Input name="firstName" defaultValue={s?.firstName} required />
        </Field>
        <Field label="Last name">
          <Input name="lastName" defaultValue={s?.lastName} required />
        </Field>
        <Field label="Grade">
          <Select
            name="grade"
            defaultValue={s?.grade}
            options={GRADES.map((g) => [g, `Grade ${g}`] as const)}
          />
        </Field>
        <Field label="Status">
          <Select
            name="status"
            defaultValue={s?.status}
            options={statuses.map((v) => [v, words(v)] as const)}
          />
        </Field>
      </Pair>
      {rows.map(({ key, guardian }, i) => (
        <fieldset key={key} className="rounded-md border border-line p-3">
          <legend className="px-1 text-sm font-semibold">Guardian {i + 1}</legend>
          <Pair>
            <Field label="Name">
              <Input name={`guardian-${key}-name`} defaultValue={guardian.name} required />
            </Field>
            <Field label="Relation">
              <Input name={`guardian-${key}-relation`} defaultValue={guardian.relation} />
            </Field>
            <Field label="Email">
              <Input
                type="email"
                name={`guardian-${key}-email`}
                defaultValue={guardian.email ?? ""}
              />
            </Field>
            <Field label="Phone">
              <Input
                type="tel"
                name={`guardian-${key}-phone`}
                defaultValue={guardian.phone ?? ""}
              />
            </Field>
          </Pair>
          <Button
            look="danger"
            className="mt-2 -ml-2"
            onClick={() => setRows(rows.filter((r) => r.key !== key))}
          >
            Remove guardian {i + 1}
          </Button>
        </fieldset>
      ))}
      <Button onClick={addRow}>Add guardian</Button>
      <fieldset>
        <legend className="mb-1 text-sm font-medium">Classes</legend>
        <Problem error={props.classesError} />
        {!props.classes && !props.classesError ? (
          <p className="text-sm text-soft">Loading the classes…</p>
        ) : null}
        <div className="grid gap-x-4 sm:grid-cols-2">
          {props.classes?.map((c) => (
            <label key={c.id} className="flex min-h-9 items-center gap-2 text-sm">
              <input
                type="checkbox"
                name="classIds"
                value={c.id}
                defaultChecked={enrolled.includes(c.id)}
                className="size-4 accent-board"
              />
              {c.name}
              <span className="text-soft">grade {c.grade}</span>
            </label>
          ))}
        </div>
        {notShown ? (
          <p className="mt-1 text-sm text-soft">
            {notShown === 1
              ? "1 more class is not in this list and stays as it is."
              : `${notShown} more classes are not in this list and stay as they are.`}
          </p>
        ) : null}
      </fieldset>
      <Field label="Office notes (teachers do not see these)">
        <TextArea name="notes" defaultValue={s?.notes} />
      </Field>
    </EditDialog>
  );
}
