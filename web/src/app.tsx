import { useSyncExternalStore, type ComponentType } from "react";
import { ApiError, type Session, type User } from "./api";
import { SessionContext, useChange, useGet } from "./hooks";
import AdmissionsPage from "./pages/admissions";
import ClassesPage from "./pages/classes";
import DashboardPage from "./pages/dashboard";
import ResourcesPage from "./pages/resources";
import StudentsPage from "./pages/students";
import TeachersPage from "./pages/teachers";
import { Button, Problem, Waiting, words } from "./ui";

const pages: { hash: string; label: string; needs?: string; page: ComponentType }[] = [
  { hash: "#/", label: "Dashboard", page: DashboardPage },
  { hash: "#/admissions", label: "Admissions", needs: "leads.read", page: AdmissionsPage },
  { hash: "#/students", label: "Students", page: StudentsPage },
  { hash: "#/teachers", label: "Teachers", page: TeachersPage },
  { hash: "#/classes", label: "Classes", page: ClassesPage },
  { hash: "#/resources", label: "Resources", page: ResourcesPage },
];

function useHash(): string {
  return useSyncExternalStore(
    (changed) => {
      window.addEventListener("hashchange", changed);
      return () => window.removeEventListener("hashchange", changed);
    },
    () => window.location.hash || "#/",
  );
}

export default function App() {
  const session = useGet<Session>("/api/session");
  if (session.isPending) return <Waiting />;
  if (session.error instanceof ApiError && session.error.status === 401) return <SignIn />;
  if (session.error) {
    return (
      <main className="mx-auto max-w-md p-6">
        <Problem error={session.error} />
      </main>
    );
  }
  return (
    <SessionContext value={session.data}>
      <Shell session={session.data} />
    </SessionContext>
  );
}

function Shell({ session }: { session: Session }) {
  const hash = useHash();
  const open = pages.filter((p) => !p.needs || session.can.includes(p.needs));
  const current = open.find((p) => p.hash === hash) ?? open[0]!;
  // A full load drops every record that this page still holds in memory.
  const signOut = useChange(() => window.location.reload());
  const signOutPath = session.signOut;
  return (
    <div className="min-h-dvh md:flex">
      <div className="bg-board text-white md:sticky md:top-0 md:flex md:h-dvh md:w-56 md:flex-none md:flex-col">
        <div className="flex items-center justify-between gap-3 px-4 py-3 md:block md:px-5 md:py-6">
          <p className="font-bold">School CRM</p>
          <div className="flex items-center gap-3 text-right text-xs md:mt-4 md:block md:text-left">
            <p>
              <span className="block font-medium">{session.user.name}</span>
              <span className="text-white/75">{words(session.user.role)}</span>
            </p>
            {signOutPath ? (
              <button
                type="button"
                disabled={signOut.isPending}
                onClick={() => signOut.mutate({ method: "POST", path: signOutPath })}
                className="min-h-10 rounded-md border border-white/30 px-3 hover:bg-white/10 md:mt-3"
              >
                Sign out
              </button>
            ) : null}
          </div>
        </div>
        <nav aria-label="Main" className="flex flex-wrap gap-x-1 px-2 pb-2 md:block md:px-3">
          {open.map((p) => (
            <a
              key={p.hash}
              href={p.hash}
              aria-current={p === current ? "page" : undefined}
              className="block rounded-md px-3 py-2.5 text-sm text-white/85 hover:bg-white/10 aria-[current=page]:font-semibold aria-[current=page]:text-chalk md:mb-1"
            >
              {p.label}
            </a>
          ))}
        </nav>
        {session.notice ? (
          <p className="bg-board-dark px-4 py-2 text-xs text-white/80 md:mt-auto md:px-5 md:py-4">
            {session.notice}
          </p>
        ) : null}
      </div>
      <main className="min-w-0 flex-1 px-4 py-6 md:px-8 md:py-8">
        <div className="mx-auto max-w-6xl">
          <Problem error={signOut.error} />
          <current.page />
        </div>
      </main>
    </div>
  );
}

const roleAbout: Record<string, string> = {
  admin: "Reads and changes everything",
  office: "Runs admissions and student records",
  teacher: "Sees only the students in their own classes",
};

function SignIn() {
  const accounts = useGet<User[]>("/api/demo/accounts");
  const signIn = useChange(() => window.location.reload());
  if (accounts.isPending) return <Waiting />;
  return (
    <main className="mx-auto max-w-md px-4 py-12">
      <h1 className="text-2xl font-bold tracking-tight">School CRM</h1>
      {accounts.data ? (
        <>
          <p className="mt-2 text-sm text-soft">
            This is a demo with an invented school. Choose a person to see what the server shows
            them. There is no password.
          </p>
          <ul className="mt-6 space-y-2">
            {accounts.data.map((a) => (
              <li key={a.id}>
                <Button
                  className="w-full py-3 text-left"
                  disabled={signIn.isPending}
                  onClick={() =>
                    signIn.mutate({
                      method: "POST",
                      path: "/api/demo/sign-in",
                      body: { account: a.id },
                    })
                  }
                >
                  <span className="block font-semibold">
                    {a.name}, {a.role}
                  </span>
                  <span className="block font-normal text-soft">{roleAbout[a.role]}</span>
                </Button>
              </li>
            ))}
          </ul>
          <Problem error={signIn.error} />
        </>
      ) : (
        <p className="mt-2 text-sm text-soft">
          This build has no way to sign in, so it shows no records. To try the app with an invented
          school, start it with <code className="font-mono">go run -tags demo .</code>
        </p>
      )}
    </main>
  );
}
