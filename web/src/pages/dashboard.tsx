import type { Dashboard } from "../api";
import { useGet, useSession } from "../hooks";
import { Card, PageHeader, Problem, Tag, Waiting, words } from "../ui";

export default function DashboardPage() {
  const { can } = useSession();
  const { data, error } = useGet<Dashboard>("/api/dashboard");
  if (error) return <Problem error={error} />;
  if (!data) return <Waiting />;
  const all = can("students.read.all");
  const { admissions } = data;
  const numbers: [string, number, string][] = [
    [all ? "Active students" : "Your active students", data.students, "#/students"],
    [all ? "Classes" : "Your classes", data.classes, "#/classes"],
    ["Active teachers", data.teachers, "#/teachers"],
  ];
  if (admissions) numbers.push(["Open leads", admissions.openLeads, "#/admissions"]);
  const most = Math.max(1, ...(admissions?.stages.map((s) => s.count) ?? []));

  return (
    <>
      <PageHeader
        title="Dashboard"
        about={
          all ? "Students, classes and admissions today." : "Your classes and the resource library."
        }
      />
      <ul className="grid grid-cols-2 gap-3 lg:grid-cols-4">
        {numbers.map(([label, value, href]) => (
          <li key={label}>
            <a
              href={href}
              className="block rounded-lg border border-line bg-white p-4 hover:border-board"
            >
              <span className="block text-3xl font-bold tabular-nums">{value}</span>
              <span className="text-sm text-soft">{label}</span>
            </a>
          </li>
        ))}
      </ul>

      {admissions ? (
        <div className="mt-4 grid gap-4 lg:grid-cols-2">
          <Card className="p-5">
            <h2 className="mb-4 font-semibold">Leads in each stage</h2>
            <ul className="space-y-3 text-sm">
              {admissions.stages.map((s) => (
                <li key={s.stage} className="grid grid-cols-[6rem_1fr_2rem] items-center gap-3">
                  {words(s.stage)}
                  <span className="h-2 rounded-sm bg-page">
                    <span
                      className="block h-full rounded-sm bg-board"
                      style={{ width: `${(s.count / most) * 100}%` }}
                    />
                  </span>
                  <span className="text-right tabular-nums">{s.count}</span>
                </li>
              ))}
            </ul>
          </Card>
          <Card className="p-5">
            <h2 className="mb-2 font-semibold">Newest leads</h2>
            <ul className="divide-y divide-line text-sm">
              {admissions.recentLeads.map((l) => (
                <li key={l.id} className="flex items-center justify-between gap-3 py-2.5">
                  <span>
                    {l.studentName}
                    <span className="block text-xs text-soft">
                      Grade {l.gradeApplying}
                      {l.source ? `, ${l.source}` : ""}
                    </span>
                  </span>
                  <Tag value={l.stage} />
                </li>
              ))}
            </ul>
          </Card>
        </div>
      ) : null}

      <Card className="mt-4 p-5">
        <h2 className="mb-2 font-semibold">Newest resources</h2>
        <ul className="divide-y divide-line text-sm">
          {data.recentResources.map((r) => (
            <li key={r.id} className="flex items-center justify-between gap-3 py-2.5">
              <span>
                {r.title}
                <span className="block text-xs text-soft">
                  {[r.subject, `Grade ${r.grade}`].filter(Boolean).join(", ")}
                </span>
              </span>
              <Tag value={r.type} />
            </li>
          ))}
        </ul>
      </Card>
    </>
  );
}
