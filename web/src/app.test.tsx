import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import App from "./app";

interface Sent {
  method: string;
  path: string;
  body: unknown;
}

/** Runs the app against canned answers, and records what it sends. */
function start(hash: string, answers: Record<string, unknown>): Sent[] {
  const sent: Sent[] = [];
  vi.stubGlobal("fetch", async (path: string, init: RequestInit) => {
    const method = init.method ?? "GET";
    if (method !== "GET") {
      sent.push({ method, path, body: init.body ? JSON.parse(String(init.body)) : null });
    }
    const answer = await answers[`${method} ${path.split("?")[0]}`];
    if (answer instanceof Response) return answer.clone();
    return answer === undefined
      ? Response.json({ error: "not found" }, { status: 404 })
      : Response.json(answer);
  });
  window.location.hash = hash;
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <App />
    </QueryClientProvider>,
  );
  return sent;
}

const page = (items: unknown[]) => ({ items, page: 1, limit: 50, total: items.length });

const office = {
  user: { id: "2", name: "Office", role: "office" },
  can: [
    "students.read.all",
    "students.write",
    "leads.read",
    "leads.write",
    "directory.read",
    "classes.write",
  ],
  notice: "Demo only",
  signOut: "/api/demo/sign-out",
};
const teacher = {
  user: { id: "3", name: "Teacher", role: "teacher", teacherId: "t1" },
  can: ["students.read.own", "directory.read", "resources.read", "resources.write.own"],
};
const ava = {
  id: "s1",
  firstName: "Ava",
  lastName: "Johnson",
  grade: "11",
  status: "active",
  guardians: [
    { name: "Marcus", relation: "Father", email: "m@family.example", phone: "555-0110" },
    { name: "Denise", relation: "Mother", email: "d@family.example", phone: "555-0111" },
  ],
  classIds: ["c1"],
  notes: "Office only",
};
const biology = {
  id: "c1",
  name: "Biology",
  grade: "11",
  teacherId: "t1",
  capacity: 20,
  enrolled: 1,
};

test("an edit keeps every guardian, the classes and the notes", async () => {
  const sent = start("#/students", {
    "GET /api/session": office,
    "GET /api/students": page([ava]),
    "GET /api/classes": page([biology]),
    "PATCH /api/students/s1": ava,
  });
  await userEvent.click(await screen.findByRole("button", { name: "Edit Ava Johnson" }));
  const dialog = screen.getByRole("dialog");
  await userEvent.selectOptions(within(dialog).getByLabelText("Grade"), "12");
  await userEvent.click(within(dialog).getByRole("button", { name: "Save" }));
  await waitFor(() => expect(sent).toHaveLength(1));
  expect(sent[0]).toEqual({
    method: "PATCH",
    path: "/api/students/s1",
    body: {
      firstName: "Ava",
      lastName: "Johnson",
      grade: "12",
      status: "active",
      guardians: ava.guardians,
      addClassIds: [],
      removeClassIds: [],
      notes: "Office only",
    },
  });
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
});

test("removing the first guardian keeps the second one", async () => {
  const sent = start("#/students", {
    "GET /api/session": office,
    "GET /api/students": page([ava]),
    "GET /api/classes": page([biology]),
    "PATCH /api/students/s1": ava,
  });
  await userEvent.click(await screen.findByRole("button", { name: "Edit Ava Johnson" }));
  await userEvent.click(screen.getByRole("button", { name: "Remove guardian 1" }));
  await userEvent.click(screen.getByRole("button", { name: "Save" }));
  await waitFor(() => expect(sent).toHaveLength(1));
  expect(sent[0]?.body).toMatchObject({ guardians: [ava.guardians[1]] });
});

const failed = () => Response.json({ error: "The list broke" }, { status: 500 });

/** Opens the form of Ava, changes the grade, saves, and returns what was sent. */
async function saveAva(classes: unknown): Promise<unknown> {
  const sent = start("#/students", {
    "GET /api/session": office,
    "GET /api/students": page([ava]),
    "GET /api/classes": classes,
    "PATCH /api/students/s1": ava,
  });
  await userEvent.click(await screen.findByRole("button", { name: "Edit Ava Johnson" }));
  const dialog = screen.getByRole("dialog");
  if (classes instanceof Response) {
    expect((await within(dialog).findByRole("alert")).textContent).toContain("The list broke");
  }
  await userEvent.selectOptions(within(dialog).getByLabelText("Grade"), "12");
  await userEvent.click(within(dialog).getByRole("button", { name: "Save" }));
  await waitFor(() => expect(sent).toHaveLength(1));
  return sent[0]?.body;
}

test("a student keeps their classes when the class list fails, waits or is incomplete", async () => {
  const kept = { grade: "12", addClassIds: [], removeClassIds: [] };
  expect(await saveAva(failed())).toMatchObject(kept);
  cleanup();
  expect(await saveAva(new Promise(() => {}))).toMatchObject(kept);
  cleanup();
  expect(await saveAva(page([{ ...biology, id: "c2", name: "Chemistry" }]))).toMatchObject(kept);
});

test("the student form says when a class is not in its list", async () => {
  start("#/students", {
    "GET /api/session": office,
    "GET /api/students": page([ava]),
    "GET /api/classes": page([{ ...biology, id: "c2", name: "Chemistry" }]),
  });
  await userEvent.click(await screen.findByRole("button", { name: "Edit Ava Johnson" }));
  expect(screen.getByText(/1 more class .* stays/)).toBeTruthy();
});

test("ticking and unticking a class sends only those two changes", async () => {
  const sent = start("#/students", {
    "GET /api/session": office,
    "GET /api/students": page([{ ...ava, classIds: ["c1", "c9"] }]),
    "GET /api/classes": page([biology, { ...biology, id: "c2", name: "Chemistry" }]),
    "PATCH /api/students/s1": ava,
  });
  await userEvent.click(await screen.findByRole("button", { name: "Edit Ava Johnson" }));
  await userEvent.click(await screen.findByRole("checkbox", { name: /Biology/ }));
  await userEvent.click(screen.getByRole("checkbox", { name: /Chemistry/ }));
  await userEvent.click(screen.getByRole("button", { name: "Save" }));
  await waitFor(() => expect(sent).toHaveLength(1));
  expect(sent[0]?.body).toMatchObject({ addClassIds: ["c2"], removeClassIds: ["c1"] });
});

/** Opens the form of Biology, lets `edit` change it, saves, and returns what was sent. */
async function saveBiology(teachers: unknown, edit?: () => Promise<void>): Promise<unknown> {
  const sent = start("#/classes", {
    "GET /api/session": office,
    "GET /api/classes": page([biology]),
    "GET /api/teachers": teachers,
    "PATCH /api/classes/c1": biology,
  });
  await userEvent.click(await screen.findByRole("button", { name: "Edit Biology" }));
  if (teachers instanceof Response) {
    const dialog = screen.getByRole("dialog");
    expect((await within(dialog).findByRole("alert")).textContent).toContain("The list broke");
  }
  await edit?.();
  await userEvent.click(screen.getByRole("button", { name: "Save" }));
  await waitFor(() => expect(sent).toHaveLength(1));
  return sent[0]?.body;
}

test("a class keeps its teacher when the teacher list fails, waits or is incomplete", async () => {
  for (const teachers of [failed(), new Promise(() => {}), page([{ id: "t2", name: "Bo" }])]) {
    const body = await saveBiology(teachers, async () => {
      expect(screen.getByLabelText<HTMLSelectElement>("Teacher").selectedOptions[0]?.text).toBe(
        "The current teacher",
      );
    });
    expect(body).toMatchObject({ name: "Biology" });
    expect(body).not.toHaveProperty("teacherId");
    expect(body).not.toHaveProperty("removeTeacher");
    cleanup();
  }
});

test("a class changes or loses its teacher when the person chooses so", async () => {
  const teachers = page([
    { id: "t1", name: "Ada" },
    { id: "t2", name: "Bo" },
  ]);
  const choose = (name: string) => async () => {
    await screen.findByRole("option", { name: "Bo" });
    await userEvent.selectOptions(screen.getByLabelText("Teacher"), name);
  };
  const changed = await saveBiology(teachers, choose("Bo"));
  expect(changed).toMatchObject({ teacherId: "t2" });
  expect(changed).not.toHaveProperty("removeTeacher");
  cleanup();
  const removed = await saveBiology(teachers, choose("No teacher"));
  expect(removed).toMatchObject({ removeTeacher: true });
  expect(removed).not.toHaveProperty("teacherId");
});

test("the notice and the sign-out address come from the server", async () => {
  const dashboard = { students: 1, teachers: 1, classes: 1, recentResources: [] };
  const sent = start("", {
    "GET /api/session": { ...office, notice: "Autumn term", signOut: "/own/sign-out" },
    "GET /api/dashboard": dashboard,
    "POST /own/sign-out": Response.json({ error: "Sign-out broke" }, { status: 500 }),
  });
  expect(await screen.findByText("Autumn term")).toBeTruthy();
  expect(screen.queryByText(/invented/)).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Sign out" }));
  expect((await screen.findByRole("alert")).textContent).toBe("Sign-out broke");
  expect(sent[0]?.path).toBe("/own/sign-out");
  cleanup();

  const plain = { user: office.user, can: office.can };
  start("", { "GET /api/session": plain, "GET /api/dashboard": dashboard });
  expect(await screen.findByRole("heading", { name: "Dashboard" })).toBeTruthy();
  expect(screen.queryByRole("button", { name: "Sign out" })).toBeNull();
});

test("a refused change shows the reason and keeps the form open", async () => {
  start("#/students", {
    "GET /api/session": office,
    "GET /api/students": page([ava]),
    "GET /api/classes": page([biology]),
    "PATCH /api/students/s1": Response.json({ error: "Biology is full" }, { status: 409 }),
  });
  await userEvent.click(await screen.findByRole("button", { name: "Edit Ava Johnson" }));
  await userEvent.click(screen.getByRole("button", { name: "Save" }));
  expect((await screen.findByRole("alert")).textContent).toBe("Biology is full");
  expect(screen.getByRole("dialog")).toBeTruthy();
});

test("a teacher gets no admissions page and no edit button", async () => {
  start("#/admissions", {
    "GET /api/session": teacher,
    "GET /api/dashboard": { students: 1, teachers: 1, classes: 1, recentResources: [] },
    "GET /api/students": page([ava]),
    "GET /api/classes": page([biology]),
  });
  // The address of a page they may not open shows the dashboard.
  expect(await screen.findByRole("heading", { name: "Dashboard" })).toBeTruthy();
  expect(screen.queryByRole("link", { name: "Admissions" })).toBeNull();
  await userEvent.click(screen.getByRole("link", { name: "Students" }));
  expect(await screen.findByText("Johnson, Ava")).toBeTruthy();
  expect(screen.queryByRole("button", { name: /Edit|Add/ })).toBeNull();
});

test("moving a lead sends the new stage", async () => {
  const lead = {
    id: "l1",
    studentName: "Pia",
    gradeApplying: "9",
    guardianName: "Ravi",
    stage: "inquiry",
    notes: "",
    activities: [],
  };
  const sent = start("#/admissions", {
    "GET /api/session": office,
    "GET /api/leads": [
      { stage: "inquiry", leads: [lead] },
      { stage: "tour", leads: [] },
    ],
    "POST /api/leads/l1/stage": lead,
  });
  await userEvent.selectOptions(await screen.findByLabelText("Stage of Pia"), "tour");
  await waitFor(() =>
    expect(sent).toEqual([
      { method: "POST", path: "/api/leads/l1/stage", body: { stage: "tour" } },
    ]),
  );
});

test("a build without a sign-in says so and offers no account", async () => {
  start("", {
    "GET /api/session": Response.json({ error: "Sign in first" }, { status: 401 }),
  });
  expect(await screen.findByText(/no way to sign in/)).toBeTruthy();
  expect(screen.queryByRole("button")).toBeNull();
});
