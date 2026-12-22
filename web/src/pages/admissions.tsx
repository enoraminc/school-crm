import { useState } from "react";
import type { Lead } from "../api";
import { useChange, useGet, useSession } from "../hooks";
import {
  Button,
  EditDialog,
  Field,
  GRADES,
  Input,
  PageHeader,
  Pair,
  Problem,
  Select,
  text,
  TextArea,
  Waiting,
  words,
} from "../ui";

export default function AdmissionsPage() {
  const { can } = useSession();
  const pipeline = useGet<{ stage: string; leads: Lead[] }[]>("/api/leads");
  const [editing, setEditing] = useState<Lead | "new" | null>(null);
  const move = useChange();
  if (pipeline.error) return <Problem error={pipeline.error} />;
  if (!pipeline.data) return <Waiting />;
  const stages = pipeline.data.map((c) => [c.stage, words(c.stage)] as const);
  return (
    <>
      <PageHeader
        title="Admissions"
        about="Each family, from the first question to a place at the school."
        action={
          can("leads.write") ? (
            <Button look="main" onClick={() => setEditing("new")}>
              Add lead
            </Button>
          ) : null
        }
      />
      <Problem error={move.error} />
      <div className="gap-3 space-y-6 md:flex md:space-y-0 md:overflow-x-auto md:pb-4">
        {pipeline.data.map((column) => (
          <section
            key={column.stage}
            aria-label={words(column.stage)}
            className="md:w-60 md:flex-none"
          >
            <h2 className="mb-2 flex justify-between border-b-2 border-board pb-1.5 text-sm font-semibold">
              {words(column.stage)}
              <span className="tabular-nums">{column.leads.length}</span>
            </h2>
            <ul className="space-y-2">
              {column.leads.map((lead) => (
                <li key={lead.id} className="rounded-lg border border-line bg-white p-3 text-sm">
                  <button
                    type="button"
                    className="font-semibold underline decoration-line underline-offset-4 hover:decoration-board"
                    onClick={() => setEditing(lead)}
                  >
                    {lead.studentName}
                  </button>
                  <p className="text-xs text-soft">
                    Grade {lead.gradeApplying}, {lead.guardianName}
                  </p>
                  {lead.notes ? <p className="mt-2 line-clamp-3">{lead.notes}</p> : null}
                  <Select
                    aria-label={`Stage of ${lead.studentName}`}
                    className="mt-3"
                    value={lead.stage}
                    disabled={move.isPending}
                    onChange={(e) =>
                      move.mutate({
                        method: "POST",
                        path: `/api/leads/${lead.id}/stage`,
                        body: { stage: e.target.value },
                      })
                    }
                    options={stages}
                  />
                </li>
              ))}
            </ul>
            {column.leads.length === 0 ? <p className="text-sm text-soft">No leads</p> : null}
          </section>
        ))}
      </div>
      {editing ? (
        <LeadDialog
          lead={editing === "new" ? undefined : editing}
          onClose={() => setEditing(null)}
        />
      ) : null}
    </>
  );
}

function LeadDialog({ lead, onClose }: { lead: Lead | undefined; onClose: () => void }) {
  const { can } = useSession();
  return (
    <EditDialog
      title={lead?.studentName ?? "New lead"}
      path="/api/leads"
      id={lead?.id}
      mayDelete={can("leads.delete")}
      onClose={onClose}
      read={(form) =>
        Object.fromEntries(
          ["studentName", "gradeApplying", "guardianName", "source", "email", "phone", "notes"].map(
            (name) => [name, text(form, name)],
          ),
        )
      }
    >
      <Pair>
        <Field label="Student name">
          <Input name="studentName" defaultValue={lead?.studentName} required />
        </Field>
        <Field label="Grade">
          <Select
            name="gradeApplying"
            defaultValue={lead?.gradeApplying}
            options={GRADES.map((g) => [g, `Grade ${g}`] as const)}
          />
        </Field>
        <Field label="Guardian name">
          <Input name="guardianName" defaultValue={lead?.guardianName} required />
        </Field>
        <Field label="How they found the school">
          <Input name="source" defaultValue={lead?.source} />
        </Field>
        <Field label="Email">
          <Input type="email" name="email" defaultValue={lead?.email} />
        </Field>
        <Field label="Phone">
          <Input type="tel" name="phone" defaultValue={lead?.phone} />
        </Field>
      </Pair>
      <Field label="Notes">
        <TextArea name="notes" defaultValue={lead?.notes} />
      </Field>
      {lead ? (
        <div className="text-sm">
          <h3 className="font-medium">History</h3>
          <ol className="mt-1 space-y-1 text-soft">
            {lead.activities.map((a, i) => (
              <li key={i}>
                {new Date(a.at).toLocaleDateString()}, {a.actor}: {a.note}
              </li>
            ))}
          </ol>
        </div>
      ) : null}
    </EditDialog>
  );
}
