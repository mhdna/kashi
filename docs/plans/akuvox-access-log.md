# Plan: attendance machine access log in kashi, and staff photos from punches

Two features on top of what shipped on 2026-12-10 (kashi migration 265 staff
photos, kashi-pos v1.1.198 `attendance_staff.go` writing staff to the machine):

1. **Access log in kashi.** Every entry the Akuvox records (staff punches,
   visitors, refused faces) with its camera snapshot, synced by the till and
   viewable per branch in kashi.
2. **Staff photos from punches.** A person's latest successful punch snapshot
   becomes their staff photo in kashi when nobody uploaded one.

Branches: `akuvox-access-log` in kashi and in kashi-pos (kashi-pos in a
scratchpad worktree: `wails dev` is live in the main folder). One commit per
step, strong tests each (both repos' CLAUDE.md). Recheck the latest migration
number on master before adding one.

## What we know about the machine (checked, do not re-derive)

Centro: Akuvox **E16C V2.0**, firmware 216.30.10.36, `192.168.0.110`; till
`192.168.0.113`.

| Thing | How |
| --- | --- |
| Users, add/edit | `/api/user/get\|add\|set\|del`, no panel login needed (already used by `attendance_staff.go`). |
| Panel login | `POST /web` `{"target":"login","action":"set","data":{"password":"rBd3mQ68jfEGo3K3"+password},"session":"","web":"1"}` returns `data.encrypt`; then `{"target":"login","action":"login","data":{"userName":"admin","password":encrypt},...}` returns `data.token`. Every panel call then carries `session=<token>&web=1`. Logout: `{"target":"login","action":"logout","session":token,"web":"1"}`. 3 wrong passwords lock the login for 3 minutes (retcode -3). |
| Access log | `GET /web/accesslog/get?page=N&search=&logstatus=3&starttime=YYYY-MM-DD&endtime=YYYY-MM-DD&session=..&web=1`. 15 entries a page, newest first, `data.sum` = total. `logstatus` 3 all, 0 success, 1 failed. |
| Entry | `{"id":16822,"userID":"9","name":"Mahdi A.","code":"-","relay":"A","type":4,"date":"2026-12-10","time":"18:00:38","status":0,"picture":"2026-12-10_18-0-38.jpg"}`. Visitor: `userID "-"`, `name "Visitor"`, `relay ""`, `status 1`. `type` 4 = face (0 DTMF, 1 QR, 2 PIN, 3 card, 5 cloud, 6 HTTP, 14 body temp, 15/16 card+PIN, 17 motion, 18 face+PIN, 19 face+card). `id` grows. |
| Picture | **Not** at `/DoorPicture/<picture>` (404 with and without session). The panel shows it with `<img src="../Image/DoorPicture/<picture>">`, so `http://<ip>/Image/DoorPicture/<picture>`. **Unproven**: try without session, then with `?session=..&web=1`; log clearly if both fail. |
| Enrolled faces | The machine keeps no photo of them (its user export has only face templates), so old faces can't be imported as pictures. |

## Step 1, kashi-pos: panel login and reading the log

- Attendance settings get an **admin panel password** (stored like
  `akuvox_password`, never synced up, never logged). Migration: add
  `akuvox_panel_password` and `access_log_last_id` to `attendance_config`.
- `akuvox_panel.go`: `panelLogin`, `panelLogout`, `listAccessLog(start, end,
  page)`, `fetchAccessPicture(name)`. One login per pass; a refused login
  stops the pass (don't burn the 3-try lockout: after a failure, wait 15 min
  or until the password changes).
- Tests: a fake panel (`httptest`) built from the real answers above,
  including the lockout and the picture 404 path.

## Step 2, kashi: store the access log

- Migration: `attendance_access_log` (branch_id, register_id, device_entry_id,
  device_user_id, name, salesperson_id nullable, method (type), door, status,
  happened_at, picture_path, picture_sha, created_at), unique
  (branch_id, device_entry_id). Pictures on disk in a new
  `ACCESS_LOG_STORAGE_DIR` (same pattern as expense images), not in the DB:
  a day can be hundreds of snapshots.
- `POST /branch/access_log` (branch auth): a batch of entries as JSON, then
  `PUT /branch/access_log/:device_entry_id/picture` (multipart) per picture.
  Repeats are no-ops (unique key), so a till can resend safely.
- Retention job: delete entries and pictures older than N days (see open
  questions).
- Tests: auth, repeats, another branch's entry id, bad pictures, retention.

## Step 3, kashi-pos: sync the log to kashi

- After each punch ping (existing `runAttendancePushSync`) and every 15
  minutes: read pages newest first until `id <= access_log_last_id`, send the
  new entries oldest first, then their pictures, then save the new last id.
  First run: only the last 2 days (no flood of months of history).
- Kept in an outbox table so an offline till sends later, same as invoices.
- Map `userID` to a salesperson by attendance ID when sending.
- Tests: paging across the last id, offline then online, repeats, a picture
  that fails, a randomized run over hundreds of entries checking every entry
  arrives exactly once in order.

## Step 4, kashi: Access log page

- Per branch, by day: time, name (or "Visitor"), method, door, success or
  refused, picture thumbnail that opens full size. Filters: staff only,
  visitors only, refused only.
- Plain module for the rows and filters (exhaustively tested), mounted
  component test, Go test writes a real API answer to a UI fixture.
- Page access like the Attendance page.

## Step 5, staff photos from punches

- When kashi stores a successful face punch of a known salesperson who has no
  uploaded photo, it uses that snapshot as their photo (`salesperson_photos`
  with a `source` column: `upload` or `punch`). An uploaded photo always
  wins and is never replaced by a punch. A punch photo refreshes at most once
  a week.
- The till then sends it to the machine like any photo. Guard: a `punch`
  photo is **not** sent back to the machine (it already knows that face, and
  a low-quality snapshot could make recognition worse).
- Staff dialog shows "from a punch" under such a photo.

## Order and release

Steps 1 and 3 ship in one till release; steps 2, 4 and 5 deploy kashi first
(a till sending to an old kashi gets 404 and keeps its outbox). Test at
Centro with the panel password set: punch once, check the entry and picture
in kashi within a minute.

## Open questions for the user

1. **Keep how long?** Recommended: 90 days of entries and pictures.
2. **Visitors and refused faces too?** Recommended: yes, they're the point
   for security; the page can hide them by default.
3. **Panel password set where?** Recommended: on the till's Attendance
   settings only (it never leaves the shop network). Alternative: in kashi's
   Branch Settings, sent down like the till language.
4. **Other branches** without an Akuvox: nothing changes for them.
