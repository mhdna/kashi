# Fixed bugs

One entry per bug fixed in kashi, newest first: what went wrong, why, and
what changed. Add an entry in the same commit as the fix.

## 2026-12-31: Hours switched off, but a salesperson with no clock-in still had no target

**Symptom:** with "Rank only people with at least 40 hours worked" unticked,
Ahmad (Centro, $10,187 net) showed Target "None" and scored 66.8 C, his sales
counting for nothing.

**Cause:** the checkbox only dropped the 40 hours needed to be ranked. The
branch target was still split by hours worked, so with others at Centro
clocked in his share was 0, and sales per hour was left out for him alone.

**Fix:** unticked now means hours count nowhere (rule `useHours: false`): each
branch target is split evenly between its sellers and sales per hour is left
out for everyone. The box reads "Count hours worked (at least 40 to be
ranked)". `ui/src/utils/salespersonScore.js`,
`ui/src/pages/salesperson-performance.vue`; tests "hours switched off" in
`salespersonScore.test.js`.

## 2026-12-27: Live sale in the top bar written over the sync time, in black

**Symptom:** a sale in the top bar ("Centro 31.56 USD") was drawn on top of
"now", in black on navy.

**Cause:** message and time shared one spot, and the class meant to hide the
time (`status--dim`) had no style. The flat card also set its own dark text,
unreadable since the bar became navy.

**Fix:** the message and the time take turns in one fade, and the pill takes
the bar's text colour (`ui/src/components/SyncCard.vue`, `SyncCard.test.js`).

## 2026-12-27: A backslash in the French menu ("Vue d\'ensemble")

**Symptom:** in French the Overview section showed a backslash before the
apostrophe.

**Cause:** the text in `r3-kb16.js` was escaped twice.

**Fix:** escaped once; `frText.test.js` checks no French text holds a backslash.

## 2026-12-27: Branch colours swapped in the Arabic attendance report

**Symptom:** in Arabic, the line naming the branch colours put Centro's square
beside Hara and Hara's beside Centro.

**Cause:** two Latin names in a row are laid out left to right as one run, so
they changed places while the first square stayed on the right.

**Fix:** each legend item is an inline-block, laid out on its own
(`ui/src/styles/report-sheet.css`, `AttendanceReport.test.js`).

## 2026-12-25: Any signed-in user could read three keys

**Symptom:** `GET /app_settings`, which every signed-in user may call, answered
with the Resend, Google Places and WhatsApp bridge keys.

**Cause:** `withoutSecrets` blanks a hand-kept list, and these came later.

**Fix:** they are blanked (`api/app_settings.go`), and
`TestWithoutSecretsBlanksEveryKey` walks the settings row, so the next key added
fails the test until it is blanked. The three keys should be replaced.

## 2026-12-25: Till PINs and passwords could be read in the command history

**Symptom:** a PIN or password sent to a till stayed in `branch_commands` in
plain text, and anyone who may view branches could read it.

**Cause:** the command row kept its payload for ever and both lists returned it.

**Fix:** the lists show the secret as empty at all times, and the database
clears it when the command finishes or is cancelled (migration 273, which also
clears old rows; `api/command_secrets.go`). The till still gets it. Such a
command can't be retried: set the PIN or password again. Tests:
`api/access_holes_test.go`, `db/sqlc/access_holes_test.go`.

## 2026-12-25: Making a user inactive changed nothing

**Symptom:** a user with Active off could still sign in and work. Deleting one
who had sent a till command failed with a server error, and a new password left
open sessions working.

**Cause:** nothing on the server read the switch, and no code ended a session.

**Fix:** an inactive user can't sign in, renew, call anything or keep the live
connection. A new password, Active off or a delete ends the user's sessions. The
last active admin can't be made inactive. A user with records can't be deleted,
and the answer says to turn Active off. (`api/user.go`, `db/query/role.sql`,
`db/query/sessions.sql`; same tests.)

## 2026-12-24: Changing a target, and applying or cancelling a stock count, never worked

**Symptom:** saving a change to a branch target or a repeating target answered
"Field validation for 'DateFrom' failed", whatever was typed. Applying or
cancelling a stock count answered a server error and left the count a draft.
Found while adding both to kashi-mobile.

**Cause:** the target's id and body shared one struct, so reading the id from
the address already demanded the body's fields. The stock count query used its
status parameter as an enum and as text, which Postgres refuses.

**Fix:** the id is bound on its own (`api/branch_target.go`,
`api/branch_target_series.go`) and the query says the parameter's type
(`db/query/stock_count.sql`). Tests: `api/branch_target_update_test.go`,
`db/sqlc/tx_stock_count_test.go`.

## 2026-12-24: A sale pulled back onto a fresh till was refunded at the shelf price

**Symptom:** after a till was set up again and pulled its history, returning an
item sold on a deal or with an invoice discount credited its shelf price: a $30
item sold at $10 came back as $30, and a free item as its full price.

**Cause:** the history sent each line's price, percent and total, but not the
deal, its amount or the invoice discount. The till works out a return from
those, not from the total.

**Fix:** the history carries all of them and what the line was sold as
(`api/branch_history_sync.go`); the till stores them (kashi-pos
`sync_branch_history.go`). Tests: `TestHistoryLinesCarryWhatCameOff`, kashi-pos
`TestImportedSaleReturnsWhatWasPaid`.

## 2026-12-24: A remote return or live cart change hit the wrong line of a product

**Symptom:** one barcode sold twice on a sale at different discounts (a summer
and a winter unit): returning the second from kashi made the till return the
first, at its money. Changing one line from the live cart changed both.

**Cause:** the return named a line by product and shelf price only, and a live
cart change by barcode only.

**Fix:** both also say what the line was sold as, and the return its percent
(`ui/src/utils/remoteReturnPayload.js`, `ui/src/utils/liveCart.js`,
`api/live_cart.go`; kashi-pos `commands.go`, `live_cart.go`). Needs the till
version that reads them; an older one behaves as before. Tests:
`remoteReturnPayload.test.js`, `liveCart.test.js`, `TestSetLiveCartOverride`,
kashi-pos `TestRemoteReturnPicksTheStand`, `TestLiveCartOverrideNamesTheStand`.

## 2026-12-12: Door camera flipped to "No picture yet" between frames

**Symptom:** At Centro the Door camera showed the shop, then kept switching to a dimmed picture with the red "No picture yet. Is the till at this branch on...?", even though the till was sending. The camera's landscape picture also sat small in a tall portrait box.

**Cause:** The shop's uplink brings about one frame a second, with gaps of several seconds. kashi stopped serving a frame once it was 3 s old (202), and the page treated any wait after its first 15 s as "no picture", whatever it had already shown. The box had a fixed 9:16 shape.

**Fix:** kashi serves the newest frame for 20 s (`doorCameraServe`, `api/door_camera.go`); the page counts only new frames (by `X-Frame-At`), says Live for 5 s after one and then "Paused", never the red message once a frame came (`ui/src/utils/doorCamera.js`); the box takes the picture's own shape (`ui/src/pages/door-camera.vue`). Tests: `TestDoorCameraOverHTTP`, `ui/src/utils/doorCamera.test.js`, `ui/src/pages/door-camera.test.js`.

## 2026-12-11: Access log said the panel password was missing when it was saved

**Symptom:** with the panel password saved on the Centro till, the empty Access
log page still said the till sends the log "once its panel password is saved".

**Cause:** that line was fixed text shown on every empty day; kashi does not
know whether the till has the password.

**Fix:** the empty day now says when the till reads the machine and that the
till's Attendance settings show its last error (`ui/src/pages/access-log.vue`,
`ui/src/pages/access-log.test.js`).

## 2026-12-07: A returned on-account sale still showed on the On Account page

**Symptom:** SA/CT/2026/03022 was returned but the On Account page still listed
it as owed, next to the new sale that rebilled the same items.

**Cause:** the report summed On Account lines per invoice and never looked at
returns. Tills since kashi-pos 09c18cf0 refund an on-account sale as a negative
On Account line on the return, which showed as its own row or not at all. This
return (2026-11-09, older till) was also refunded as Cash.

**Fix:** `db/query/on_account_report.sql` nets a return's On Account lines into
its sale's row, so a fully returned sale drops out. The 03022 return's refund
was changed to On Account on prod. Test: `TestOnAccountReportNetsReturns` in
`db/sqlc/on_account_report_test.go`.

## 2026-11-29: Salesperson performance showed amounts as "9 603,19 $US"

**Symptom:** in a browser set to French, salesperson performance wrote every
amount as "9 603,19 $US". Stock health and the home page did the same.

**Cause:** those three pages formatted dollars in the browser's own locale.

**Fix:** they use `formatUSD` (`ui/src/utils/money.js`), always "$9,603.19".
Test: `ui/src/pages/salesperson-performance.test.js`.

## 2026-11-19: A salesperson showed twice in the reports, once with only returns

**Symptom:** the salesperson ranking listed "Ahmad Robaie" twice: once with
his sales, once with 0 invoices and -$274.46.

**Cause:** reports credited a return or exchange to the salesperson on the
return itself. Returns made from kashi carry the till's default salesperson
(Ahmad), sometimes only as a typed name with no id, so they landed on him,
or on a second, name-only "Ahmad Robaie", instead of on whoever sold the
items.

**Fix:** every report that groups by salesperson takes a return's or
exchange's salesperson from the sale it came back from (`related_client_ref`;
`db/query/reports.sql`, `ListDaySalesBySalesperson` in
`db/query/branch_day_summary.sql`), and the return's own only when kashi
doesn't have that sale. Test: `TestReturnsCountForTheOriginalSeller`
(`db/sqlc/return_credit_test.go`, against Postgres).

## 2026-11-19: A new customer's receipt printed no referral code (a reprint did)

**Symptom:** a customer added at a till's checkout got a receipt without
their referral code; a reprint a little later showed it.

**Cause:** central makes every client's code (the column's default), and
the till only learned it on its next sync, after the receipt had printed.

**Fix:** the till makes the code at the first sale, offline, and sends it
with the client; `keepTillReferralCode` (`api/branch_client.go`, query
`SetNewClientReferralCode`) keeps it for a client that push creates, unless
another client has it. Test: `TestBranchClientKeepsTillReferralCode`.

## 2026-11-19: The policy cut down to "Exchanges accepted within 3 days." went back to the long one

**Symptom:** in the Receipt Designer, Centro's exchange policy ("Exchanges
accepted within 3 days. Items must be unworn, ...") typed down to just
"Exchanges accepted within 3 days." kept coming back in full.

**Cause:** the designer treats a line's default typed back as no change and
clears the line's words. The short sentence is the policy line's default, but
without words of its own the line prints the shop's policy (Shop details),
not the default, so clearing it brought the long policy back.

**Fix:** the policy line keeps the default when it is typed
(`ui/src/components/Receipt/ReceiptLivePaper.vue`, `shopFallback`). Test:
"the reported case: the shop's long policy cut down to the default sticks"
in `ReceiptLivePaper.test.js`.

## 2026-11-19: Words typed over a receipt line were lost when clicking away

**Symptom:** in the Receipt Designer, cutting part of the policy line and clicking outside it left the receipt as it was; the box stayed open with the old words.

**Cause:** the words were saved only when the typing box lost focus; a click that doesn't move the focus (on the page around the receipt, say) left it open and unsaved, and closing the toolbar threw the words away.

**Fix:** a click anywhere outside the box saves the words, and closing the toolbar saves them too; only Esc drops them (`ui/src/components/Receipt/ReceiptLivePaper.vue`). Tests: "cut part of the policy, click anywhere outside, and it is kept" and "closing the toolbar keeps typed words; Esc drops them" in `ReceiptLivePaper.test.js`.

## 2026-11-19: The Receipt Designer showed a blank design for "All branches"

**Symptom:** with "Apply to: All branches", the designer showed the plain receipt, none of what the branches had (their Arabic lines, banners), so it looked as if nothing had been applied. Each deal also showed twice in the views when two branches had one with the same name.

**Cause:** "All branches" started from whatever was on screen (blank on opening) instead of any saved design; the deal views were one per deal row, not per name.

**Fix:** "All branches" loads the Default Settings template's receipt (`loadAllBranchesDesign`, `ui/src/pages/receipt-designer.vue`); deal views are one per name (`dealModes`). Tests: "All branches opens with the default template's receipt" in `receipt-designer.test.js`, "two branches' deal with one name is one view" in `receiptDesign.test.js`.

## 2026-11-19: Centro's till couldn't finish fetching customer codes

**Symptom:** after the till update meant to fetch older customers' referral codes, reprints at Centro still printed no code.

**Cause:** the till's completeness check pages through every customer, and kashi took 6 to 15 seconds a page to answer because it checked "withheld from visible tills" one customer at a time. Past the till's 10-second timeout the check gave up and restarted, never reaching the customers to fetch.

**Fix:** the withheld rule runs as one set-based query per page, about 20 times faster (`db/query/client.sql`, `ListWithheldClientUIDs`). Test: `TestWithheldClientUIDsMatchesFunction` in `db/sqlc/hidden_branch_clients_test.go`.

## 2026-11-19: The Receipt Designer's tabs were cut in half

**Symptom:** the Receipt, Banners and Shop details tabs showed only the top half of their words.

**Cause:** the page is a column that fits the window; with a tall receipt below, the title and the tab bar shrank along with the body instead of keeping their height.

**Fix:** everything but the body keeps its height (`flex: 0 0 auto`); only the body shrinks and scrolls (`ui/src/pages/receipt-designer.vue`). Test: "the tabs keep their height" in `receipt-designer.test.js` (happy-dom doesn't lay out, so it checks the style).

## 2026-11-19: Saving a receipt for all branches stopped at a branch with no register

**Symptom:** in the Receipt Designer with "All branches", Save failed with "this branch hasn't reported its settings yet; connect one of its registers first", and the branches after it didn't get the design.

**Cause:** the page saved branch by branch and stopped at the first error; a branch none of whose registers has ever connected (Default, a new branch) has no settings to update, and kashi answers 409 for it.

**Fix:** for all branches, a 409 skips that branch and the rest are saved; the message names the skipped ones. Any other error still stops the save (`ui/src/pages/receipt-designer.vue`, `useBranchSettings.js` keeps the status on its errors). Tests: "saving for all branches skips one no register has connected from" and "any other failure still stops the save" in `receipt-designer.test.js`.

## 2026-11-18: Typing over a receipt line switched it to another font

**Symptom:** in the Receipt Designer, clicking a line to type over it (the store name in Belleza, say) showed the words in a bold monospace font instead of the receipt's own letters.

**Cause:** the typing box always used a fixed stand-in font (Cascadia Mono, bold); the designer didn't know which font the till drew the line in.

**Fix:** the till now says which font and weight each line is drawn in, kashi serves the till's font files (`/receipt_designer/font`), and the box loads and uses that font (`ReceiptLivePaper.vue`, `utils/receiptFonts.js`). Tests: "the typing box keeps the line's own letters" in `ReceiptLivePaper.test.js`, `TestReceiptDesignerFont`.

## 2026-11-18: The Receipt Designer's panel fell under the receipt

**Symptom:** after picking a part of the receipt, its settings showed far below the receipt instead of beside it, so changing something meant scrolling away from what it changed.

**Cause:** the theme list, the receipt (with room for the part's name beside it) and the panel sat in a row that wraps. Together they were wider than the page, so the panel wrapped to a new line under the receipt.

**Fix:** the designer is a three-column grid (themes, receipt, panel), the panel keeping beside the receipt and scrolling on its own; the Shop details tab is two columns, and narrow screens stack (`ui/src/pages/receipt-designer.vue`). Test: "the panel sits beside the receipt, not under it" in `receipt-designer.test.js` (happy-dom doesn't lay out, so it checks the columns' order and classes; the wrap was read from the CSS).

## 2026-11-18: The Receipt Designer showed the old receipt, without the socials

**Symptom:** after the deploy with the editable paper, the designer still showed the receipt without "Follow us on:" and the social icons, and the parts to click didn't line up with what was drawn.

**Cause:** the new preview pictures have the same names as the old ones (`classic-A.png`), and the site lets browsers keep them for 4 hours, so the browser drew the old picture under the new part places.

**Fix:** the till's preview generator gives every picture a version (a hash of it) in the catalog, and the designer asks for `classic-A.png?v=<version>`, so a changed picture always loads fresh (`receiptPreviewURL` in `ui/src/utils/receiptTexts.js`, `ReceiptPaper.vue`, `ReceiptLookPicker.vue`; kashi-pos `receipt_preview_test.go`). Tests: "every picture carries its version" in `receiptTexts.test.js`, "asks for the picture by its version" in `ReceiptPaper.test.js`.

## 2026-11-17 · The referrals deploy deadlocked and left the database dirty

**Symptom.** `make deploy` failed at "Migrating and restarting API" with
`deadlock detected` (the try before it timed out on the migration lock).
Migration 243 was marked dirty; nothing of it was applied.

**Cause.** 243 did everything in one transaction: it added the clients
column (an exclusive lock on clients), gave 130k clients a code one
`UPDATE` at a time with that lock held, and only at the end altered
branch_invoices. The invoice list's queries held branch_invoices and waited
for clients; the migration held clients and waited for branch_invoices.

**Fix.** Split into 243 to 248, each locking one table only briefly: the
invoice columns, the clients column and functions, the index, the tables,
the codes in one row-locking `UPDATE` (made from the id by a one-to-one
map, so there's nothing to check for repeats and readers never wait), then
the default and NOT NULL. `db/migrations/000243` to `000248`; the schema at
the end is the same, so `TestReferralCodesInTheDatabase` and
`TestReferralFlow` cover it. To recover: `migrate force 242`, deploy again.

## 2026-11-13 · "Discard your changes?" came up where nothing was edited

**Symptom.** Live cart asked "Discard your changes?" on Escape or a click
outside after only picking another branch to look at. The same happened
after typing in a dialog's search box (a product's stock, a salesperson's
adjustments), after using the Products filter dialog, after picking in
Reports' "Left out of reports" (which saves each pick at once), and in any
dialog after switching its tabs or once live rows arrived.

**Cause.** The guard snapshotted every input and every active button in the
whole dialog as one string. A view control counted as an edit, a tab is an
active button, and rows that arrived with live data (a till's cart) changed
the snapshot on their own.

**Fix.** `ui/src/composables/useDialogGuard.js` now notes each field
(Vuetify input, toggle group, chip group, date picker, bare input) on its
own when the user touches the dialog and compares only those; fields that
appear later count only once touched, and plain buttons and tabs aren't
fields. View controls are marked `data-discard-ignore` (Live cart's title
with its Branch and Online filters, the search boxes in `inventory.vue` and
`salesperson-performance.vue`); the Products filter dialog and Reports'
exclusions dialog opt out with `data-no-discard-guard`. Tests:
`ui/src/composables/useDialogGuard.test.js`, and
`ui/src/components/LiveCartButton.test.js` runs the real guard on the
mounted dialog (branch picker: no question; a typed price: asks).

## 2026-11-13 · Unknown item showed its price twice on the picture page

**Symptom.** On the phone page where the cashier takes pictures, each unknown
item read "Unknown item $25.00 $25.00". The admin Unknown items page's Waiting
tab showed the price in the title and again under it.

**Cause.** The till names each unit "Unknown item $25.00", with the price
already in the name, and both pages print the unit's price next to the name.
The till's own picture dialog shows that name with no separate price, so
the name sent to the till has to keep its price.

**Fix.** Both pages drop a trailing price from the name when it is the unit's
own price; a cashier's name or a different price is left alone.
`unknownLabel` in `api/unknown_upload_assets/upload.html` and
`ui/src/utils/unknownItems.js` (used by `ui/src/pages/unknown-items.vue`).
Tests: `ui/src/utils/unknownItems.test.js` runs the same cases on both copies
and renders the real phone page.

## 2026-11-12 · Every till kept "Updating clients" while a test branch drained its backlog

**Symptom.** Every branch's sync light kept reading "Updating · Clients · 3000
changes", then Waiting, then Updating again, for as long as Test Branch 2's till
was sending its backlog of (fake) clients.

**Cause.** Two things on central. Every client a till sent was saved again with
`updated_at = now()` even when nothing about it had changed, and every batch
broadcast `client_updated` to all tills, so each one pulled the whole batch back.
And a hidden branch's clients, though sent to visible tills as inactive, were
still sent: every till downloaded all of Test Branch 2's fake clients.

**Fix.** An unchanged client is left alone and only a real change wakes the tills
(`api/branch_client.go`, `clientEditChanges`, `notifyClientsChanged`). A hidden
branch's pushes wake only its own registers, and its clients made after it was
hidden are left out of visible tills' pull, completeness ids and fetch altogether
(`branches.hidden_since`, `client_withheld_from_visible`, migration 239;
`api/branch_catchup.go`, `api/branch_sync_ids.go`). Tests:
`api/hidden_branch_clients_test.go` ("UnchangedIsLeftAlone", "WithheldLeftOut"),
`db/sqlc/hidden_branch_clients_test.go` ("TestHiddenBranchWithheldClients").

## 2026-11-12 · App-bar pill: two messages drawn on top of each other

**Symptom.** The app bar's sync pill showed garbled text like "Centrows 5 to fix":
the old and the new message overlapped in the same spot.

**Cause.** The new one-card pill crossfaded old and new messages in the same grid
cell, so both were drawn at once during the fade. A growing group ("5 to fix" ->
"6 to fix") also got a new key on every message, so it swapped the whole card
instead of just changing the number.

**Fix.** The swap is `mode="out-in"` (the old message leaves before the new one
comes) and shorter, and a group keeps one key (`groupKey`), so its count updates in
place (`ui/src/components/SyncCard.vue`, `ui/src/utils/activityPill.js`). Tests:
`activityPill.test.js` ("a growing group keeps its key"), `SyncCard.test.js` ("a
growing conflict count updates in place").

## 2026-11-12 · Towel socks were filed as Home and got the 30% discount

**Symptom.** At the till, "Men Towel long socks" (COC5MTLSO3) showed -30%. Socks are accessories and
get no discount.

**Cause.** The auto-fill reads category from words in the name, first match wins, and the Home row
(which lists "towel") came before Socks & Tights. Five towel-sock products were saved as Home / Home,
so the China & Turkey 30% rule caught them instead of the no-discount Accessories rule.

**Fix.** On prod the five products (COC5MTLSO3, X23MTLSCK3, X23MTSCK2.5, X23KSOCKST3, X23BSOCKST2) were
moved to Accessories / Socks & Tights. In `db/tools/gen_autofill_rules.py` the socks row now comes
before Home; migration 000237 ships the regenerated rules. Covered by
`ui/src/utils/productAutofillRules.test.js` ("socks are accessories, even towel socks"; the five
cases fail against 000236).

## 2026-11-11 · Tills pulled from kashi about twice a second, all day

**Symptom.** The till's new sync light showed "Updating" every half second, even with
nothing changing. On kashi's side every connected till was re-fetching the branch list
non-stop.

**Cause.** Every request a till makes stamps its branch's `last_seen_at`
(`TouchBranchRegister`). The `sync_notify` trigger on `branches` (000109) fired for any
update, so that stamp told every connected till "branches changed, pull". The pull is a
request, which stamps `last_seen_at` again: a loop that sustained itself.

**Fix.** Migration 000234 splits the trigger: inserts and deletes notify as before, an
update notifies only when something other than `last_seen_at` changed. Covered by
`db/sqlc/branches_notify_test.go` (a stamp and `TouchBranchRegister` stay silent; rename,
deactivate, delete, insert and stamp-plus-change still notify). Breaking the trigger
makes the first test fail.

## 2026-11-11 · Failed WhatsApp rows said "poll not sent: WhatsApp is not connected"

**Symptom.** Invoices of the Sour branch showed Failed with "poll not sent: WhatsApp
bridge: WhatsApp is not connected", for three days, with no hint what to do.

**Cause.** WhatsApp logged the Sour number out (code 401) on 2026-11-08 18:19, two
seconds after a send, in the middle of a ramp-up (14, 25, 40, 81 messages a day). A
logged-out number stays down until someone scans its QR again; every send after
that failed. The log text named neither the number nor the cure, and called a
poll-only send "poll not sent" as if a message had gone.

**Fix.** `whatsAppNumberDownError` in `api/whatsapp_bridge.go` rewrites a
"not connected" failure to "<Number>'s WhatsApp is logged out or disconnected: link
it again in Settings > WhatsApp", still marked temporary so the till retries; a
poll-only failure is the send's own failure. Covered by
`TestWhatsAppNumberDownError` and the "isn't linked" case in
`api/whatsapp_bridge_test.go`.

## 2026-11-10 · Centro showed "No branches connected" while its till was syncing

**Symptom.** The Connected branches pill showed a red 0 and "No branches connected"
though Centro's till was sending invoices and syncing normally.

**Cause.** Two things. Pushes to tills and admin tabs were written while holding the
hub's lock and with no time limit, so one socket that stopped reading (a phone tab
asleep behind Cloudflare, a till on a dead network) could block a write forever and
with it every connect and the connected list, which then failed to load and showed
0. Separately, Cloudflare closes long sockets every few minutes to hours
(11m, 1h50m, 20m in the prod log); the till redials in seconds, but in between the
branch counted as gone.

**Fix.** `wsConn.writeJSON` sets a 10s write deadline and closes a socket whose write
fails (`api/ws_conn.go`); both hubs write after releasing their lock
(`api/branch_ws.go`, `api/admin_ws.go`); a register stays connected for 45s after its
socket closes, until it reconnects or the grace is swept. Tests:
`api/branch_hub_test.go` (a till or tab that never reads doesn't freeze the hub, a
timed-out write closes the socket, short gaps stay connected, the grace runs out,
a replaced socket closing late, two registers on one branch).

## 2026-11-09 · Lady jeans (EOC5/EF6) all showed $11

**Symptom.** EOC5LJE25, EOC5LJE35, EF6LJE29 and the other outlet lady jeans were
priced $11 in kashi and on the tills, though the code's last number is the price.

**Cause.** The September product import gave these items the placeholder price
1100 (cents) instead of the price in the code.

**Fix.** On production, the 8 variants were set to code number × 100 in the Default
price list and `product_variants.price` (EOC5LJE7/14/15/20/25/29/35, EF6LJE29/35);
the old values are in table `_bak_lady_jeans_price_20261109`. The sync triggers
push the change to the tills. Other codes that end in 11 (CA22…11) really are $11
and were left alone. Not a code change, so no test.

## 2026-11-09 · Auto-fill filled EF6LJE10 wrongly (category "Lady", Type "Jeans", no origin)

**Symptom.** Auto-fill on EF6LJE10 put "Lady" in Category and "Jeans" in Type and
left Sub-Category, Kind and Origin empty; older codes like CA21LSW filled nothing.

**Cause.** The rules were still in the old layout (category = audience, a Type
field), had no outlet origin, and the code layout required a price at the end of
every code.

**Fix.** Rules and layout rewritten from the production codes (migration 000232,
`db/tools/gen_autofill_rules.py`); see `doc/product-rules.md`. Tests:
`ui/src/utils/productAutofillRules.test.js`, `TestShippedAutofillRules_PassPageValidation`.

## 2026-11-07 · The rating poll showed in the Inbox as text starting with 📊

**Symptom.** In the WhatsApp Inbox, the combined rating poll ("Hi Rena, / Thank
you for shopping… / How was your visit today?" with its options) showed as a
plain text bubble starting with 📊, its options as "•" lines, instead of the
poll bubble.

**Cause.** The bridge logs a poll as "📊 question" then "• option" lines.
`whatsAppPollFromText` took only the first line as the question, so a question
over several lines (the combined poll's) didn't parse, and the raw text was shown.

**Fix.** The options are the "• " lines at the end and everything before them
is the question (`api/whatsapp_chat.go`). The poll bubble keeps the question's
line breaks (`WhatsAppInbox.vue`, `WhatsAppConversation.vue`), and the chat list
previews a poll as its last line, without 📊. Test: `TestWhatsAppPollFromText`.

## 2026-11-07 · Returning both units of a buy-1-get-1 sale failed at the till

**Symptom.** "Return remotely" on a Buy 1 Get 1 sale of two alike shoes failed
with "checkout return: item has already been returned", though nothing had been
returned. The two rows in the dialog also shared one key.

**Cause.** A deal sale keeps the paid and free units of a product as separate
lines, and the till's return code expected one line per product (see
kashi-pos's FIXED_BUGS). The dialog keyed its rows by product id, which repeats.

**Fix.** The dialog keys rows by line and sends each line's unit price
(`ui/src/pages/branch-invoices.vue`); the till spreads a request over the
product's lines (kashi-pos `commands.go`, `exchange_validation.go`). Tests are in
kashi-pos: `TestExecuteRemoteReturnInvoiceCommand_DealLinesOfOneProduct`,
`TestDealRefundOfAlikeUnitsSpansThePaidAndFreeLines`.

## 2026-11-05 · Adding a product failed with "current transaction is aborted"

**Symptom.** Adding a product failed with "pq: current transaction is aborted, commands
ignored until end of transaction block (25P02)". Pressing Add again sometimes worked.

**Cause.** Two things. The barcode sequence sat at 82 while imported products held
nearly every number up to about 10,000, so generated barcodes kept being taken. And
the retry ran inside the transaction the failed insert had already aborted, so it
could never succeed.

**Fix.** A taken barcode now just returns no row (`CreateProductVariantWithFreeBarcode`,
`db/sqlc/tx_product.go`), and the sequence moved past the imported block
(`000227_barcode_sequence_past_imports`). Test: `TestCreateProductSkipsATakenBarcode`.

## 2026-11-05 · The Barcodes page showed NaN as the price

**Symptom.** Every product with a price showed "NaN" in the Barcodes page's Price
column. The printed labels were right.

**Cause.** `GET /barcodes` sends the price as `{"Int64": 2900, "Valid": true}`, as it
can be empty, and the page treated that object as a number.

**Fix.** The page reads `Int64` when `Valid` is set (`ui/src/pages/barcodes.vue`).

## 2026-11-05 · Picking a product on a price or discount list showed its number

**Symptom.** After choosing a product in "Product variant" on a price or discount
list, the box showed a number like 4174 instead of the product's name.

**Cause.** Picking one clears the box's search, which loads the first page of
products. A product found by typing usually isn't on it, so the box had only its id
to show.

**Fix.** The box holds the picked variant itself and skips that search
(`ui/src/components/PriceDiscountListManager.vue`). The UI has no test runner, so this
was checked in Chrome with a stubbed search: the old box showed 4174, the new one the
name.

## 2026-11-05 · A till never got a list change that saved slowly, yet showed "Reached"

**Symptom.** A crocs rule at 21% was saved and Centro showed "Reached", but the till
kept selling Men Crocs at 30%.

**Cause.** The list was stamped with `now()`, when the save's transaction began
(12:50:07), and committed three minutes later (12:53:10). The till pulled at 12:52:55,
so its cursor passed the stamp before the change was visible. After the commit the
list looked older than the till's cursor and was never sent. "Reached" compares the
same cursor, so it was wrong too.

**Fix.** List stamps use `clock_timestamp()`, the cursor kept 2 minutes behind now
(`syncCursorOverlap` in `api/branch_catchup.go`), and the migration re-sends every
list to repair what was missed (`000225_list_stamps_at_write_time`). A pull that sent
nothing no longer counts towards "Reached". Tests: `TestListStampIsWriteTime`,
`TestBranchSyncCursorKeepsAnOverlap`, `TestListDeliveryState`.

## 2026-11-05 · Saving a list's rules timed out with "status 524"

**Symptom.** Saving rules spun for minutes and then failed with "Request failed
with status 524", though the save went on to work on the server.

**Cause.** Every save re-matches the rules, and that joined every candidate match
to the price table with no index: 455 million comparisons, for a price limit most
rules don't have. It took 2m30s on the server, past Cloudflare's 100s limit.

**Fix.** The price is looked up only for a rule with a limit
(`db/migrations/000224_faster_rule_refresh.up.sql`). On a copy of production's
tables, the same save went from 35s to 1s, with identical rows on every list.
Test: `TestDiscountListRuleMaxPrice`.

## 2026-11-05 · A branch moved to another discount list never got it

**Symptom.** Centro was moved from "Buy 2 Get 1" to "buy 1 get 1" in kashi, but
its till kept selling on the old deal, with no error anywhere in kashi.

**Cause.** A list the till must stop using was sent as inactive, and tills delete
such a list. Once it has sales the delete fails, because `invoice_products` points
at it. That rolled back the whole pull, so the new list was lost too, the cursor
stayed put and the till retried forever.

**Fix.** Such a list now goes as active with no items, which prices nothing and
always applies (`api/branch_sync_lists.go`). Tests:
`TestBranchSyncChanges_DiscountLists_RemovedListGoesEmpty`,
`TestBranchSyncChanges_PriceLists_InactiveListGoesEmpty`. The payload was also
run through the real till sync code against a list with sales.

## 2026-11-05 · Picking a list failed with "PageID failed on the 'min' tag"

**Symptom.** After the fix below, picking a price or discount list showed "Failed
to load data: Key: 'listPageQuery.PageID' Error:Field validation for 'PageID'
failed on the 'min' tag".

**Cause.** That fix reset the table's row count to -1 when the URL changed. The
data table works out its pages from that count, so -1 gave it no pages, it
dropped to page 0 and asked for a negative `page_id`.

**Fix.** The count resets to 0 (`ui/src/components/Tables/ServerSideTable.vue`).
The UI has no test runner, so this was checked in Chrome against a stub server
that refuses a negative `page_id`.

## 2026-11-05 · Picking a price or discount list kept showing the first list's rows

**Symptom.** On Discount Lists and Price Lists, picking another list changed the
header and rules but not the table, so the page seemed to load forever. The
"buy 1 get 1" list showed the "Buy 2 Get 1" rows.

**Cause.** `ServerSideTable` read its URL only when it fetched, and nothing
fetched when the URL changed. These are the only pages whose URL changes, so the
rows stayed until something else, like paging or a search, forced a reload.

**Fix.** A new URL now empties the table and loads page 1, and only the newest
request may fill it, so a late answer can't bring back the old list
(`ui/src/components/Tables/ServerSideTable.vue`). The UI has no test runner, so
this was checked by running the old and new table in Chrome with stubbed answers.

## 2026-11-05 · A picture taken on the phone sometimes never uploaded

**Symptom.** On the unknown items phone page, a picture was taken for an item
but the card stayed on "Needs a picture", with no thumbnail and no error, while
the items around it showed "Sent".

**Cause.** Each card built its own camera input, and the page rebuilt every card
every 2 seconds, even with nothing new. The input the camera was opened from was
usually gone from the page by the time the picture came back, and a removed input
is not reliable on phones, so the picture could be lost before any upload started.
Worked out from the code and the screen state; not reproduced on a phone.

**Fix.** One camera input now stays in the page outside the cards and remembers
which item it was opened for, and the refresh only rebuilds the cards when
something changed (`api/unknown_upload_assets/upload.html`). Covered by
`TestUnknownUploadPageKeepsCameraInputOutOfTheCards`
(`api/unknown_upload_page_test.go`).

## 2026-11-02 · Pausing a recurring target did nothing on the till, and Add Target errored without dates

**Symptom.** (1) Switching a recurring target off or on in a branch's Targets
dialog changed nothing on the till's Balance page until something else
refreshed it. (2) Pressing Add in the Add Target dialog without picking dates
showed `parsing time "T00:00:00Z" as "2006-01-02T15:04:05Z07:00"`.

**Cause.** (1) `setBranchTargetSeriesActive` only flipped the series flag: it
never touched the periods already generated and never told the branch's
tills to re-pull. (2) The dialog sent the empty dates as `T00:00:00Z`, which
the API can't parse.

**Fix.** (1) `api/branch_target_series.go`: pausing hides the periods running
or still to come, resuming restores them (and creates the current one if
missing, via `ensureCurrentPeriod` in `api/branch_target_series_scheduler.go`),
and the branch is notified with `target_updated`. New query
`SetBranchTargetsActiveBySeriesSince`; test
`TestPausingASeriesHidesItsCurrentTarget`. (2) `ui/src/pages/branches.vue`
asks for the dates before sending.

## 2026-10-31 · The report appeared dimmed, then faded in, after its animation

**Symptom.** On the Reports page, once the "Preparing your report" picture
went away the sheet appeared dimmed and only then faded to full strength,
which felt like lag.

**Cause.** The sheet is dimmed (`.reports-loading`) while `loading` is true,
meant for reloads where the old sheet stays up. On a first load the sheet
shows as soon as the figures arrive, but `loading` stays true while the staff
list loads afterwards, so the new sheet was dimmed and then faded in.

**Fix.** `ui/src/pages/reports.vue` dims the sheet only when one was already
showing when the load started (`dimSheet`). Checked with a build; no
automated test covers the page.

## 2026-10-31 · Deleting a picture in Storage reloaded the whole grid

**Symptom.** Deleting unknown-item pictures on the Storage page blanked every
thumbnail into a loading state and loaded the whole grid again, as if the
page had reloaded.

**Cause.** After a delete, `deleteSelected` in
`ui/src/components/TreeStorage.vue` called `resetAndLoad()`, which throws
away every thumbnail and fetches the grid from the first page. The server
only answered how many were deleted and kept, not which, so the page couldn't
drop just those.

**Fix.** The delete endpoint also returns `deleted_ids`
(`api/unknown_image_cleanup.go`), and the page removes just those pictures
from the grid and frees their thumbnails; the rest stay as they are. With an
older server (no `deleted_ids`) it still reloads. Test: step 6 of
`TestUnknownItemsFlow` (`api/unknown_items_flow_test.go`) checks that a
picture whose sale is waiting to be matched is kept and the other is named in
`deleted_ids`.

## 2026-10-31 · Closing the command palette asked "Discard your changes?"

**Symptom.** After typing in the command palette (Ctrl/Cmd+K), closing it with
Escape or a click outside brought up "Discard your changes? What you changed
in this window hasn't been saved.", as if it were a form.

**Cause.** The unsaved-changes guard (`ui/src/composables/useDialogGuard.js`)
watches every dialog's fields and asks before closing one whose fields
changed. The palette is a dialog whose only field is its search box, so any
search counted as an unsaved edit. Its dialog is rendered by Vuetify, so it
couldn't carry the guard's `data-no-discard-guard` opt-out.

**Fix.** The guard skips dialogs with Vuetify's `v-command-palette` class.
Checked with a build; no automated test covers the guard.

## 2026-10-31 · Report PDFs ran to the edge of the paper

**Symptom.** An exported report PDF had no margins: the title, cards and
tables touched the left, right and top edges of the A4 page.

**Cause.** The 10mm margins came only from the print page's `@page` rule,
and the print dialog throws that away when its Margins option is "None"
(Safari ignores it too). The sheet's own padding was switched off for print.

**Fix.** `ui/src/utils/reportExport.js` now prints with `@page { margin: 0 }`
and gives the sheet 10mm padding with `box-decoration-break: clone`, so every
page keeps its margins whatever the dialog says. Checked by printing a
three-page test sheet in headless Chrome: each page keeps 10mm on all sides.

## 2026-10-30 · Reports kept a salesperson's old name

**Symptom.** After renaming "Ahmad Robai" to "Ahmad Robaie", the attendance
pages and the salesperson ranking still said "Ahmad Robai", and his punches
at a second branch showed as another person.

**Cause.** The attendance reports took the name the fingerprint device sends
with each punch, which still had the old spelling. Punches at a branch where
he has no salesperson record, and till sales typed with the old name, were
matched to nobody.

**Fix.** A person's name in the reports is kashi's salesperson name. Punches
with the same device number at another branch, and typed sale names, count
for the salesperson whose kashi name starts with them ("Ahmad Robai" ->
"Ahmad Robaie") (`ui/src/components/reports/reportRows.js`,
`AttendanceReport.vue`). Checked against production data; no automated
test covers it.

## 2026-10-30 · Feedback dropped replies from customers who didn't tap an answer

**Symptom.** The feedback report and the Reviews page showed only a handful
of customer replies: in October 13 of the 42 stored ones. Written feedback
like "W sabaya wel 5edmi tamem" or "Great!" was missing.

**Cause.** The earlier small-talk fix (below) counted a reply only after the
follow-up question. The follow-up goes out after a customer taps an answer,
and most customers who wrote back never tapped one, so all their replies
were dropped.

**Fix.** A reply counts from the poll message until a day after it (or after
the follow-up, when that went out later), the first five messages with more
than punctuation (`db/query/review_link.sql`). Long chats are trimmed to
five, and the report's Hide button removes small talk by hand. Checked
against production: 22 of October's 42 replies now show, every one of the
missing feedback messages among them; no automated test covers it.

## 2026-10-30 · Turning a photo twice saved it after one turn

**Symptom.** In the photo viewer (expense, shift and unknown-item photos),
clicking "rotate right" twice saved the photo after the first turn instead
of turning it again.

**Cause.** Undo and Save appeared inside the toolbar after the first turn.
The toolbar is anchored at the bottom right, so it grew to the left: the
rotate buttons slid over and Save landed where "rotate right" had been.

**Fix.** Undo and Save sit in their own bar at the top of the photo
("Turned 90° · Undo · Save"), and the toolbar never changes size
(`ui/src/components/ZoomableImage.vue`). Checked in a browser that "rotate
right" keeps its place after a turn; no automated test covers it.

## 2026-10-30 · WhatsApp Health counted test sends and showed "usual 0"

**Symptom.** On WhatsApp > Health, "Sent today" included test messages
sent from Settings, and a number in daily use could show "15 (usual 0)".

**Cause.** The card showed the bridge's own counts. The bridge counts every
message a number sends, tests too, and works out the usual over days when
the number wasn't linked yet.

**Fix.** kashi now counts sends, failures and one-ticks per number from its
own `whatsapp_messages` log, leaving out test sends
(`WhatsAppNumberSendCounts` in `db/query/whatsapp_bridge.sql`,
`withOwnCounts` in `api/whatsapp_health.go`). The usual is averaged only over
the days of the past week when the number was already sending, and a number
with less than a day of history reads "new number". Disconnects, refusals
and the risk score still come from the bridge. The card now says "Sent, last
24 h", since that's the window, and one tick means 3 days, as on the Messages
tab (`WhatsAppHealth.vue`). Covered by `TestGetWhatsAppHealth` and
`TestWhatsAppHealthNewNumberHasNoUsual` in `api/whatsapp_health_test.go`.

## 2026-10-30 · Small talk showed up as poll feedback

**Symptom.** The Reviews page and the customer feedback report listed
"Hi", "Kifc", "." and other chat as customers' replies to the rating poll.

**Cause.** The WhatsApp bridge reports every message a client writes after
a poll, and `PollReplies` / `LowPollRatings` showed all of them, however
late and whatever they said.

**Fix.** Only answers to the follow-up question count: written after it was
sent, within 24 hours, the client's first three messages with more than
punctuation (`db/query/review_link.sql`). The messages are still stored.
Checked with throwaway rows in a rolled-back transaction against a local
database; no automated test covers it.

## 2026-10-30 · Salespersons couldn't be renamed

**Symptom.** Renaming a salesperson ("Ahmad Robai" to "Ahmad Robaie") failed
with "Field validation for 'Name' failed on the 'required' tag", from the
page and from the API alike.

**Cause.** `updateSalesperson` bound the URL and the body into one struct.
Binding the URL validates the whole struct, and the required name is only in
the body, so it refused every rename before reading the body.

**Fix.** The id is bound from the URL on its own struct, then the name from
the body (`api/salesperson.go`). Test: `TestUpdateSalesperson_Renames`.

## 2026-10-30 · Mixed carts got no free item on B2G1

**Symptom.** At the till, a boy's jeans (BOC5…) and two CA girl's jeans on
"Buy 2 get 1 free" got nothing free.

**Cause.** CA/EOC5/EF6 leftovers were to get 30% and the rest 20%, and a
deal has one fallback, so the rules put them on two deals; the till only
makes sets within one deal.

**Fix.** A rule naming a deal can give its own "Otherwise %"
(`deal_fallback_percent`, 000216), written onto its rows and sent to the
tills in its own field, so one deal pools the whole shop. Test:
`TestDealRuleFallback`. The till side is in kashi-pos's log.

## 2026-10-30 · Salespersons in one branch shared the same colour

**Symptom.** On the till's salesperson picker three people were orange and
two pink, so the colour didn't tell them apart.

**Cause.** A new salesperson's colour was a random one of 12
(`000112_salesperson_color`), which collides quickly in a branch.

**Fix.** A trigger picks the palette colour fewest of the branch's
salespersons have (`000217_salesperson_distinct_color`), so colours repeat
only past twelve people. The existing duplicates in production were
reassigned by hand. Test: `TestNewSalespersonGetsAnUnusedColor`.

## 2026-10-30 · Saving a list's rules wiped their price limits

**Symptom.** A discount rule limited to cheap products ("toys up to $1.11:
no discount") lost its limit the next time anyone saved that list's rules,
and then applied to every price.

**Cause.** Saving updates each existing rule in place
(`ReplaceDiscountListRuleGroupsTx`), and that update never passed
`MaxPrice`, so it wrote NULL (no limit). Only a newly created rule kept it.

**Fix.** The update passes `MaxPrice` (`db/sqlc/tx_discount_rules.go`).
Test: `TestDealRuleFallback` saves a rule with a limit twice, by its id.

## 2026-10-30 — `make seed` creates no branches and no branch invoices

**Symptom:** on a fresh database `make seed` logged "failed to ensure branch …:
column api_key_hash does not exist", then "no branches available, skipping
branch invoices". With branches added by hand, every invoice failed with
"null value in column register_id". The dashboard, home feed and every
branch report were empty.

**Cause:** `cmd/seed/main.go` predated the move of API keys from `branches` to
`branch_registers`: it still wrote `branches.api_key_hash` and never set
`branch_invoices.register_id`, which is now NOT NULL. Its branch codes
(`BR-SEED-01`) also contained a dash, which a till refuses as a branch code.

**Fix:** `ensureSeedBranches` creates branches with letters-only codes, a
register for every branch that has none (sharing the branch's code, like a
branch's first register), and returns branch and register pairs;
`seedBranchInvoices` sets `register_id`. Checked by running the seed against a
freshly migrated throwaway database: 5 branches and 1,000 branch invoices. No
automated test covers the seed command.
