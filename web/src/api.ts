// The shapes that the Go server sends, and one function to talk to it.
// Fields that a teacher may not see are missing from what the server sends.

export interface Guardian {
  name: string;
  relation: string;
  email?: string;
  phone?: string;
}

export interface Student {
  id: string;
  firstName: string;
  lastName: string;
  grade: string;
  status: string;
  guardians: Guardian[];
  classIds: string[];
  notes?: string;
}

export interface Teacher {
  id: string;
  name: string;
  email: string;
  phone?: string;
  subjects: string[];
  status: string;
  bio?: string;
}

export interface SchoolClass {
  id: string;
  name: string;
  subject: string;
  grade: string;
  teacherId: string;
  room: string;
  schedule: string;
  capacity: number;
  enrolled: number;
}

export interface Lead {
  id: string;
  studentName: string;
  gradeApplying: string;
  guardianName: string;
  email: string;
  phone: string;
  source: string;
  stage: string;
  notes: string;
  activities: { at: string; actor: string; note: string }[];
}

export interface Resource {
  id: string;
  title: string;
  description: string;
  subject: string;
  grade: string;
  type: string;
  url: string;
  tags: string[];
  teacherId: string;
  canEdit: boolean;
}

export interface Dashboard {
  students: number;
  teachers: number;
  classes: number;
  admissions?: {
    openLeads: number;
    stages: { stage: string; count: number }[];
    recentLeads: Lead[];
  };
  recentResources: Resource[];
}

export interface Page<T> {
  items: T[];
  page: number;
  limit: number;
  total: number;
}

export interface User {
  id: string;
  name: string;
  role: string;
  teacherId?: string;
}

export interface Session {
  user: User;
  can: string[];
  /** A line of text for every page. */
  notice?: string;
  /** The address that ends the session. */
  signOut?: string;
}

export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
  }
}

export async function api<T>(
  method: "GET" | "POST" | "PATCH" | "DELETE",
  path: string,
  body?: unknown,
): Promise<T> {
  let res: Response;
  try {
    res = await fetch(path, {
      method,
      headers: body === undefined ? {} : { "Content-Type": "application/json" },
      body: body === undefined ? null : JSON.stringify(body),
    });
  } catch {
    throw new ApiError("The server does not answer. Is it running?", 0);
  }
  if (res.status === 204) return undefined as T;
  const data: unknown = await res.json().catch(() => null);
  if (!res.ok || data === null) {
    const message = (data as { error?: string } | null)?.error;
    throw new ApiError(message ?? `The server sent status ${res.status}`, res.status);
  }
  return data as T;
}

/** Builds an address and leaves out the filters that are empty. */
export function withQuery(path: string, query: Record<string, string | number>): string {
  const params = new URLSearchParams();
  for (const [name, value] of Object.entries(query)) {
    if (value !== "") params.set(name, String(value));
  }
  return params.size ? `${path}?${params}` : path;
}
