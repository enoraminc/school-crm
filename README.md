# School CRM

An office app for a small school: admissions, students and guardians, teachers, classes, and a
shared library of teaching resources. The server is Go with no dependencies outside the standard
library. The web app is React and TypeScript.

The records are about children, so start with who can read what. The answer is one table in
[`internal/school/access.go`](internal/school/access.go), the server checks it on every request, and
the tests check it over HTTP.

![A teacher sees four students and no contact details; the office sees all of them](docs/students.png)

*The same page for a teacher and for the office. Every person is invented.*

## Run it

You need Go 1.26 or newer and Node 24.

```sh
npm run setup --prefix web
go run -tags demo .
```

Open <http://localhost:8080> and choose a person. Sign in as the office first and then as Amara Osei,
who teaches two classes, and compare the student list. Nothing is saved: a restart brings back the
invented school.

## Who can do what

<!-- A test compares this table with the policy in the code. -->

| | Admin | Office | Teacher |
| --- | :-: | :-: | :-: |
| Read every student, with guardian contacts and office notes | yes | yes | - |
| Read the students in their own classes, without guardian contacts or office notes | - | - | yes |
| Add and change students, and choose their classes | yes | yes | - |
| Delete students | yes | - | - |
| Read the admissions pipeline | yes | yes | - |
| Add leads, change them and move them between stages | yes | yes | - |
| Delete leads | yes | - | - |
| Read the faculty directory and the class list | yes | yes | yes |
| Add and change classes, and choose their teacher | yes | yes | - |
| Delete classes | yes | - | - |
| Add, change and delete teachers | yes | - | - |
| Read the resource library | yes | yes | yes |
| Add resources, and change or delete their own | - | - | yes |
| Add, change and delete any resource | yes | - | - |

Some details that a table does not show:

- A student whom a teacher may not see gives the same "not found" as one who does not exist.
- Search, filters, totals and the dashboard run on what the caller may see. A teacher cannot test a
  phone number by searching for it.
- Access follows the class list at once. A teacher who gives up a class, goes on leave or leaves the
  school loses its students on the next request. On leave, they cannot change the library either.
- Access does not follow the status of the student. A teacher still sees a student who is inactive or
  has graduated, and that student still takes a place in the class, until the office takes them out
  of it.
- Whoever chooses the teacher of a class also decides who sees its students. That is the office.
- The request log has the route, the status and the time taken. It never has a search, a body or a student id.

## How the tests prove it

[`internal/httpapi/access_test.go`](internal/httpapi/access_test.go) has the main ones:

- Every route is called by seven kinds of caller: nobody, an admin, the office, a teacher, a teacher
  on leave, a teacher with no record, and a role that does not exist. A new route without a row in
  that matrix fails the tests.
- One test reads everything that a teacher can read, and looks in the answers for each guardian
  contact, office note, lead, and student of another class.
- The table above is compared with the policy in the code.

[`internal/httpapi/links_test.go`](internal/httpapi/links_test.go) makes sure that no client can drop
a class from a student, or a teacher from a class, by sending an incomplete list. A change names the
classes to add and to remove, and a class loses its teacher only through `removeTeacher`.

```sh
go test -race ./... && go test -race -tags demo .
cd web && npm run lint && npm run typecheck && npm test
```

## The demo sign-in

The demo has no password, so it must never run for real. It is in a package that only
`-tags demo` compiles. A normal `go build` does not contain it, and a test checks that. The demo
build also refuses to listen on anything but this computer.

A normal build has no sign-in at all, so it answers every request for a record with 401.

## How it is built

```
main.go              starts the server
signin_*.go          chooses the demo sign-in or none, by build tag
internal/school      the records, the access policy and the rules
internal/httpapi     the routes, the security headers and the web files
internal/demo        the demo sign-in and the invented school
web                  the React app
```

Every exported method in `internal/school` that touches a record takes the caller as its first argument, and
a student leaves the package through one function, `studentFor`. One lock covers all records, so a
rule such as "this class is full" holds when two people save at the same time.

## What it does not do

- **It does not keep data.** Records live in memory. Real use needs a database behind
  `internal/school`.
- **It has no real sign-in.** Real use needs an `httpapi.Authenticator` that checks your own. It also
  gives the web app its notice and its sign-out address. The sign-in page in `web/src/app.tsx` knows
  only the demo, so replace it too.
- It has no accounts for parents or students.
- It does not record who read a student. A school may be required to keep such a record.
- When two people edit the same record, the last save wins for the fields in the form. There are two
  exceptions. A student's classes change only where one was ticked or unticked, and a class's teacher
  changes only when another choice was made.
- Moving a lead to "enrolled" does not create the student.
- The lists of classes and teachers in the forms show the first 100. A link to one after that is kept,
  but it shows without its name. The form cannot choose a class or a teacher after the first 100, or
  take a student out of such a class. The class filter on the Students page has the same limit.

It was not reviewed for FERPA, COPPA or GDPR, and this is not a claim that it meets them.

## License

Apache-2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
