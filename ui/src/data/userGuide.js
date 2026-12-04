// The user guide (pages/user-guide.vue): one entry per page of the app, grouped
// like the nav drawer. Keep entries short and in plain words: what the page is
// for, then what you can do on it. Screenshots will come later -- a `figure`
// block can be added to an entry's blocks when they do.
//
// Text is rendered with v-html so <b> and <code> work; never put user data here.

import { t } from '@/i18n'

// Block builders for the longer entries.
const h = text => ({ kind: 'heading', text })
const steps = items => ({ kind: 'steps', items })
const bullets = items => ({ kind: 'list', items })

// An entry: `what` is one or two sentences, `can` a short list, `more` extra
// blocks (a heading, steps, a list) after it, and `tip` an optional note.
function entry (id, group, title, what, can = [], tip = '', more = []) {
  const blocks = [{ kind: 'p', text: what }]
  if (can.length > 0) {blocks.push({ kind: 'list', items: can })}
  blocks.push(...more)
  if (tip) {blocks.push({ kind: 'tip', text: tip })}
  return { id, group, title, blocks }
}

export const guideSections = () => [
  // ---------------------------------------------------------------- Basics
  entry('how-kashi-works', 'Start here', t('How Kashi works'),
    t('Kashi Cloud is the office side of your shops. Each branch has one or more <b>tills</b> (registers) running the POS app. The two sides keep each other up to date.'),
    [
      t('<b>Tills to Cloud:</b> sales, shifts, expenses, door-counter visits and new clients.'),
      t('<b>Cloud to tills:</b> products, prices, clients, settings and app updates.'),
      t('Pages refresh live when a branch sends something new.'),
    ],
    t('If a till is offline, nothing is lost. It sends everything when it is back online.'),
    [
      h(t('Who sees what')),
      bullets([
        t('Your <b>role</b> decides which pages you see. A page can be hidden, <b>view only</b>, or <b>editable</b>.'),
        t('With view only you can look and search, but there are no Add, Edit or Delete buttons.'),
        t('Admins also see Users and Roles in Settings.'),
      ]),
      h(t('Tips for every page')),
      bullets([
        t('Most lists have a <b>search box</b> and a <b>branch filter</b> at the top. If a number looks wrong, check these first.'),
        t('Money is in dollars unless a currency is shown next to it.'),
        t('Branches switched off under <b>In reports</b> are left out of every report.'),
      ]),
    ]),

  entry('glossary', 'Start here', t('Words used in Kashi'),
    t('A short list of the words you will see on many pages.'),
    [],
    '',
    [
      bullets([
        t('<b>Branch:</b> a shop. It can have several tills.'),
        t('<b>Till / register:</b> one POS computer. Each has a short code like CT or CT2.'),
        t('<b>Cashbox:</b> the drawer and money accounts a till uses.'),
        t('<b>Shift:</b> the time between a cashier opening and closing the till. Closing it counts the cash.'),
        t('<b>Inventory:</b> a place that holds stock, such as a shop or a warehouse.'),
        t('<b>Product and variant:</b> a product comes in variants, one per color and size. Each variant has its own barcode and stock. Also called an <b>SKU</b>.'),
        t('<b>Invoice kinds:</b> a <b>sale</b>, a <b>return</b> (customer gives goods back) or an <b>exchange</b>.'),
        t('<b>Client tier:</b> a level (like Silver or Gold) based on how much a client has spent in total.'),
        t('<b>Target:</b> a sales goal for a branch and a period.'),
        t('<b>Command:</b> an instruction sent from the office to a till.'),
        t('<b>Conflict:</b> something from a branch that does not match the Cloud and needs your decision.'),
      ]),
    ]),

  // ------------------------------------------------------------- Workflows
  entry('wf-new-product', 'Workflows', t('Add a product and put it on sale'),
    t('From a new item to something a cashier can sell.'),
    [],
    t('Tills pick up new products and prices by themselves. You do not need to send anything.'),
    [
      steps([
        t('Make sure its <b>colors</b> and <b>sizes</b> exist in <b>Colors &amp; Sizes</b>, and its brand or similar details in <b>Attributes</b>.'),
        t('Open <b>Products</b> and click <b>Add Product</b>.'),
        t('Enter the <b>code</b> and <b>name</b>. Choose the colors and sizes: you get one variant for every color and size combination.'),
        t('Add a <b>barcode</b> (optional) and a <b>price</b>. The price goes into the price list you choose, usually the default one.'),
        t('Click <b>Add Product</b>, or <b>Save &amp; Add Another</b> to keep going.'),
        t('Bring in stock with a <b>Purchase Invoice</b> (see the next workflow).'),
        t('Print labels from <b>Barcodes</b> if you need them.'),
      ]),
      h(t('Many products at once')),
      bullets([
        t('Use <b>Import CSV</b> on the Products page: columns <code>code</code>, <code>name</code>, <code>price</code> and an optional description.'),
        t('If one row is wrong, nothing is imported. Codes that already exist are skipped.'),
      ]),
    ]),

  entry('wf-buy-stock', 'Workflows', t('Buy stock from a supplier'),
    t('Record what you bought and add it to your stock.'),
    [],
    t('Receiving also updates each item\'s average cost, which feeds profit numbers.'),
    [
      steps([
        t('Add the company in <b>Suppliers</b> if it is new.'),
        t('Open <b>Purchase Invoices</b> and click <b>Add Purchase</b>.'),
        t('Choose the <b>supplier</b>, the <b>inventory</b> the goods go to, and the date.'),
        t('Add each item: search by SKU or barcode, then enter the <b>quantity</b> and <b>unit cost</b>.'),
        t('Click <b>Receive</b>. The stock now shows in that inventory.'),
        t('Optional: in <b>Batches</b>, add a batch from this purchase to track what it earns.'),
      ]),
      bullets([t('A purchase stays a <b>draft</b> until you click Receive, so you can fix it before then.')]),
    ]),

  entry('wf-transfer', 'Workflows', t('Move stock between places'),
    t('Send stock from one inventory to another, for example warehouse to branch.'),
    [],
    '',
    [
      h(t('From the office')),
      steps([
        t('Open <b>Transfers</b> and click <b>Add Transfer</b>.'),
        t('Choose <b>From inventory</b> and <b>To inventory</b>, and add the items and quantities.'),
        t('Click <b>Dispatch</b> when the goods leave. The stock is taken from the source and is "in transit".'),
        t('Click <b>Receive</b> when they arrive. The stock lands in the destination.'),
      ]),
      h(t('When a branch asks for stock')),
      bullets([
        t('A branch can propose a transfer from its till. It shows as <b>Requested</b>.'),
        t('<b>Approve</b> does the dispatch and the receive in one step. <b>Reject</b> turns it down.'),
      ]),
    ]),

  entry('wf-count', 'Workflows', t('Count your stock'),
    t('Compare what is on the shelf with what the system says, and fix the difference.'),
    [],
    t('Count when the shop is quiet, so sales do not change the numbers while you count.'),
    [
      steps([
        t('Open <b>Inventory</b> and click <b>Start Count</b> on the place you will count. Or use <b>Stock Counts</b> and <b>New Count</b>.'),
        t('The sheet starts with the system quantity for every item.'),
        t('Change the <b>counted</b> quantity wherever the shelf is different.'),
        t('Click <b>Save Draft</b> to stop and continue later.'),
        t('Click <b>Post</b> when done. Every difference becomes a stock movement you can see in <b>Stock Movements</b>.'),
      ]),
    ]),

  entry('wf-new-till', 'Workflows', t('Connect a new till'),
    t('Link a POS computer to Kashi Cloud.'),
    [],
    t('The code is also the start of that till\'s invoice numbers, so it cannot be changed once the till is in use.'),
    [
      steps([
        t('Open <b>Branches</b>. For a new shop click <b>Add Branch</b>. For another till in an existing shop open its <b>Registers</b> and click <b>Add Register</b>.'),
        t('Give the till a short <b>code</b> of 1 to 8 letters or digits, like CT2, and optionally a name.'),
        t('Kashi shows the <b>API key</b> <b>once</b>. Copy it now.'),
        t('On the till, open the kashi-pos settings and enter the <b>code</b> and the <b>key</b>.'),
        t('Back on the Registers list, the till shows <b>Online</b> when it connects.'),
        t('Check its behaviour in <b>Branch Settings</b>, and its app version in <b>App Updates</b>.'),
      ]),
      bullets([t('Lost the key? Use <b>Rotate Key</b> to make a new one. The old key stops working.')]),
    ]),

  entry('wf-day-end', 'Workflows', t('Check the day'),
    t('A simple end-of-day routine.'),
    [],
    '',
    [
      steps([
        t('Open <b>Shifts</b> and check that every shift that should be closed is closed.'),
        t('Open <b>Daily Income</b> and click the day. Look at the totals against last week, the payments and the hour-by-hour chart.'),
        t('Check <b>Expenses</b> for the day.'),
        t('Click <b>Email</b> to send the day\'s report to the people who need it. You can also set a <b>Schedule</b> in Emails to do this by itself.'),
        t('Look at <b>Conflicts</b> and <b>Commands</b> for anything waiting or failed.'),
      ]),
    ]),

  entry('wf-return', 'Workflows', t('Return or exchange a sale from the office'),
    t('Take goods back, or swap them, for a sale made at a till.'),
    [],
    t('If nothing happens, check <b>Commands</b>. The till may be offline, and the command runs when it is back.'),
    [
      steps([
        t('Open <b>Invoices</b> and find the sale. Search or filter by branch.'),
        t('Open it and click <b>Return</b> or <b>Exchange</b>.'),
        t('Choose the lines and quantities coming back. For an exchange, add the items you give instead.'),
        t('Add a reason if you like, then queue it.'),
        t('The request is sent to the till. The return or exchange shows in Invoices once the branch has processed it.'),
      ]),
      bullets([t('To cancel a sale completely, use <b>Cancel invoice</b> in the same dialog.')]),
    ]),

  entry('wf-campaign', 'Workflows', t('Make a customer list for a campaign'),
    t('Get phone numbers of the people who bought at a branch.'),
    [],
    t('Send each file from its own channel. Because of No duplicates, nobody is in two files.'),
    [
      steps([
        t('Open <b>Clients</b> and choose the <b>Retail</b> or <b>Wholesale</b> tab.'),
        t('Click <b>Export CSV</b>.'),
        t('Tick <b>Name</b>, <b>Phone</b> and <b>Phone check (Lebanese)</b>.'),
        t('Choose the branches, and a date range if you only want recent buyers.'),
        t('Tick <b>No duplicates</b> if the same person should not get two messages.'),
        t('Click <b>Export</b>. Open the file and remove the rows marked <b>Invalid</b>.'),
      ]),
    ]),

  entry('wf-loyalty-coupon', 'Workflows', t('Reward customers with tiers and coupons'),
    t('Two ways to keep customers coming back.'),
    [],
    '',
    [
      h(t('Tiers (automatic)')),
      bullets([
        t('A client\'s tier depends on how much they have spent in total.'),
        t('Change the tier names and limits with the cog on the <b>Clients</b> page.'),
        t('See how many people are in each tier on <b>Loyalty</b>.'),
      ]),
      h(t('Coupons')),
      steps([
        t('Open <b>Coupons</b>, then the <b>Types</b> tab, and add a type: its value, its currency, and whether it applies by itself or needs the code typed.'),
        t('Go to the <b>Coupons</b> tab and click <b>Add Coupon</b>. Choose the code, the type, and optionally one client and an end date.'),
        t('For many codes at once, use <b>Generate List</b>.'),
        t('Click <b>Deactivate</b> to stop a coupon.'),
      ]),
    ]),

  entry('wf-targets', 'Workflows', t('Set a sales target'),
    t('Give a branch a goal and watch it.'),
    [],
    '',
    [
      steps([
        t('Open <b>Branches</b> and the <b>Targets</b> of the branch.'),
        t('For a single goal click <b>Add Target</b>: choose <b>From</b>, <b>To</b> and the amount in dollars.'),
        t('For a goal that repeats, use <b>Add Recurring Target</b>: the day each period starts, and repeat every 1 month, 3 months for a quarter, and so on.'),
        t('Watch progress on the <b>Targets</b> page.'),
      ]),
      bullets([t('You can pause a recurring target. Targets it already made are kept.')]),
    ]),

  entry('wf-settings', 'Workflows', t('Change a till setting'),
    t('Settings live in two places.'),
    [],
    t('Money settings here are in dollars.'),
    [
      h(t('One branch')),
      steps([
        t('Open <b>Branch Settings</b> and choose the branch.'),
        t('Pick the section, change the values, and click <b>Save</b>. Only what you changed is sent.'),
      ]),
      h(t('Every branch')),
      steps([
        t('Open <b>Default Settings</b>.'),
        t('Set only the values you want to push. Leave the others on <b>Leave as is</b>.'),
        t('Click <b>Apply to all branches</b>.'),
      ]),
    ]),

  entry('wf-money', 'Workflows', t('Record an expense or a loan payment'),
    t('Keep the money going out in one place.'),
    [],
    t('Pick the right tab first. A branch expense is one the till can see, and a central one stays in the office.'),
    [
      h(t('Expense')),
      steps([
        t('Open <b>Expenses</b> and choose <b>Central</b> or <b>Branch</b>.'),
        t('Make sure the category exists in the left list. Use <b>Add Category</b> if not.'),
        t('Click <b>Add Expense</b> and fill in the description, category and amount.'),
        t('For rent or salaries that repeat, use <b>Add Recurring</b> with the first due date and how often.'),
      ]),
      h(t('Loan payment')),
      steps([
        t('Open <b>Loans</b> and find the loan.'),
        t('Open its payments and click <b>Add Payment</b>.'),
        t('The loan shows what is still remaining.'),
      ]),
    ]),

  entry('wf-user', 'Workflows', t('Add a user and limit what they can see'),
    t('Admins only.'),
    [],
    t('A new role starts with nothing switched on, so turn on what the person needs.'),
    [
      steps([
        t('Open <b>Settings</b> and the <b>Roles</b> tab. Click <b>Add role</b>.'),
        t('Turn each section <b>On</b> or <b>Off</b>. Inside a section, set each page to <b>None</b>, <b>View</b> or <b>Edit</b>.'),
        t('Save the role.'),
        t('Open the <b>Users</b> tab, add the person, and choose the role.'),
      ]),
      bullets([
        t('You can change a person\'s role, name or password later, or switch them off.'),
        t('A role that still has users cannot be deleted. Move its users first.'),
      ]),
    ]),

  entry('wf-attendance', 'Workflows', t('Fix attendance'),
    t('Get a branch\'s clock-in times right.'),
    [],
    '',
    [
      steps([
        t('Open <b>Attendance</b> and choose the branch.'),
        t('Click <b>Sync from POS</b> to pull the latest punches. For a branch with no clock-in device, use <b>Import CSV</b> instead.'),
        t('Open <b>Requests</b> and approve or reject changes asked for on the till.'),
        t('Fix a wrong punch with <b>Edit</b>, or delete it.'),
        t('Check the <b>Monthly grid</b> to see the result.'),
      ]),
      bullets([t('Staff are set up per branch in <b>Branches</b> under <b>Staff</b>, with their attendance ID from the clock-in device.')]),
    ]),

  entry('wf-conflicts', 'Workflows', t('Resolve a conflict'),
    t('Deal with things from the branches that need a decision.'),
    [],
    '',
    [
      h(t('A client name or phone does not match')),
      steps([
        t('Open <b>Conflicts</b>.'),
        t('Look at what the branch says and what Kashi has.'),
        t('Choose: keep Kashi\'s name, use the branch\'s name, <b>merge</b> into an existing client, or <b>create a new client</b> with a phone number.'),
        t('Click <b>Resolve</b>, or <b>Dismiss</b> if it does not matter.'),
      ]),
      h(t('Oversold stock')),
      bullets([
        t('A till sold more than the system had. Correct it with a stock adjustment, a transfer or a stock count.'),
      ]),
    ]),

  entry('home', 'Start here', t('Home'),
    t('A quick look at what is happening right now. Open it first thing in the day.'),
    [
      t('<b>Recent activity</b> lists what the branches just did, newest first: sales, shifts closed, new clients and more. Click a row to see the details.'),
      t('Items marked <b>pinned</b> stay at the top until someone clicks <b>Mark resolved</b>.'),
      t('<b>Latest attachments</b> shows the newest photos, like receipts. <b>Show more</b> loads older ones.'),
    ],
    t('The counts on this page cover the last week.')),

  // ----------------------------------------------------------------- Sales
  entry('daily-income', 'Sales', t('Daily Income'),
    t('A grid of every day\'s income, branch by branch. It is the quickest way to see how a day or a month went.'),
    [
      t('Pick one or more branches with the chips at the top, or <b>All branches</b>. Your choice stays in the address, so you can bookmark it.'),
      t('Click a day to open it.'),
    ],
    t('Branches switched off under <b>In reports</b> do not appear here.'),
    [
      h(t('Inside a day')),
      bullets([
        t('Totals compared with the same weekday last week.'),
        t('<b>Payments</b>: how much came in by each payment method.'),
        t('<b>Best sellers</b> and <b>salespeople</b> for the day.'),
        t('An hour-by-hour chart of net income and customers.'),
        t('Tabs for <b>Invoices</b> and for <b>Shifts &amp; Expenses</b>. A closed shift can be reprinted on the till that closed it.'),
        t('<b>Email</b> sends this day\'s report. The arrows move to the previous or next day.'),
      ]),
    ]),

  entry('invoices', 'Sales', t('Invoices'),
    t('All sales, in two tabs: <b>Retail</b> and <b>Wholesale</b>. Sales made at the tills show here with their branch.'),
    [
      t('Search by number or name, and filter by branch.'),
      t('Open an invoice to see its items, discounts, loyalty points and how it was paid.'),
    ],
    t('To return or exchange a sale, see the workflow <b>Return or exchange a sale from the office</b>.'),
    [
      h(t('Add a sale from the office')),
      steps([
        t('Click <b>Add Invoice</b>.'),
        t('Choose the <b>cashbox</b>, the <b>shift</b>, the <b>inventory</b> the goods come from and the <b>client</b>. A salesperson and a price list are optional.'),
        t('Click <b>Add Line</b> and search by SKU or barcode. Set quantity, price and any discount.'),
        t('Add an invoice discount if needed, check the totals, and click <b>Create Invoice</b>.'),
      ]),
      h(t('Good to know')),
      bullets([
        t('A cancelled till invoice is marked <b>Cancelled</b> and no longer counts in reports.'),
        t('A return shows its <b>Original Sale</b>, so you can trace it back.'),
      ]),
    ]),

  entry('shifts', 'Sales', t('Shifts'),
    t('Every cashier shift. A shift starts when a cashier opens the till and ends when they close it and count the cash.'),
    [
      t('Filter by status, cashbox or branch, or search a cashbox name or shift number.'),
      t('Branch shifts are opened and closed on the till. The page shows what each one reported.'),
      t('<b>Open Shift</b> and <b>Close</b> are for shifts in the office.'),
    ],
    '',
    [
      h(t('Close-shift receipt')),
      bullets([
        t('A closed branch shift can have a <b>photo of its receipt</b>. You can rotate or replace it.'),
        t('Click the print button to ask the till that closed it to <b>reprint</b> the report.'),
      ]),
      h(t('Visitors tab')),
      bullets([t('Shows how many people the door counter counted each day, per branch. It updates live.')]),
    ]),

  entry('whatsapp', 'Sales', t('WhatsApp & Reviews'),
    t('Kashi can send a thank-you message on WhatsApp after a sale. This page shows what was sent, what it cost and how it went.'),
    [
      t('<b>Dashboard</b>: totals, cost and review results.'),
      t('<b>Messages</b>: each message, who got it and its status. Open one to see the chat.'),
      t('<b>Replies</b>: what customers answered.'),
      t('<b>Rules</b>: decide who gets which message.'),
      t('<b>Health</b>: warns you when a sending number is at risk or paused. A red dot on the tab means look here.'),
    ],
    t('The account details and the default message are in <b>Settings &gt; WhatsApp</b>. Costs only show when you send through Meta.'),
    [
      h(t('Good to know')),
      bullets([
        t('The top of the page shows whether sending is <b>on</b>.'),
        t('If a till fails to send, it is told to retry temporary failures.'),
        t('Use the <b>From / To</b> dates and <b>Refresh</b> to look at a period.'),
      ]),
    ]),

  entry('emails', 'Sales', t('Emails'),
    t('Invoice reports sent by email.'),
    [
      t('<b>Send report</b>: choose a day, a date range or a shift, choose <b>CSV</b> or <b>Excel</b>, pick the registers, add who to send to and an optional note.'),
      t('<b>Schedules</b>: reports sent by themselves at a set time (Beirut time). Use <b>New schedule</b>, <b>Send now</b> or <b>Edit</b>.'),
      t('<b>One file per register</b>: attach a separate file for each register instead of one for everything. The default is in <b>Settings &gt; Email</b>; each send and each schedule can switch it.'),
      t('<b>History</b>: everything sent, and whether it worked.'),
    ],
    t('Email needs its key set once in <b>Settings &gt; Email</b>. Until then the page says it is not set up.')),

  // -------------------------------------------------------------- Analysis
  entry('dashboard', 'Analysis', t('Dashboard'),
    t('The big picture for <b>this month</b>, <b>last month</b> or <b>this year</b>, with a branch filter.'),
    [
      t('<b>Overview</b>: revenue, expenses, profit, profit margin and your financial position.'),
      t('<b>Sales</b>: items sold, new clients, invoices, due loans, purchases, targets, average invoice and revenue per client.'),
      t('<b>Financials</b>: sales with a forecast, by branch and by payment method.'),
      t('<b>Demand</b>: slow movers and reordering suggestions.'),
      t('<b>Alerts</b> and <b>Health</b>: low and out-of-stock products, overstock, and how fast stock turns over.'),
    ],
    t('Profit only counts items that have a cost. Items without a cost make profit look higher. The page tells you how much is covered.'),
    [
      h(t('How the main numbers work')),
      bullets([
        t('<b>Profit</b> = revenue minus the cost of goods sold minus expenses.'),
        t('<b>Financial position</b> = revenue minus expenses minus purchases. Purchases are office-only, so under a single branch they count as zero.'),
      ]),
    ]),

  entry('targets', 'Analysis', t('Targets'),
    t('A scoreboard of the sales targets set for each branch.'),
    [
      t('Each target shows its goal, what was achieved and a status: <b>met</b>, <b>missed</b> or still running.'),
      t('Filter by branch or month, and see earlier months.'),
    ],
    t('Targets are created on the <b>Branches</b> page.')),

  entry('footfall', 'Analysis', t('Footfall'),
    t('How many customers came in, counted by the door counters.'),
    [
      t('Daily chart, average per weekday, month over month, and a comparison between branches.'),
      t('Changes when you pick a different range of months or branches.'),
    ]),

  entry('reports', 'Analysis', t('Reports'),
    t('End-of-month (or any period) reports on A4, to print or save as PDF, in English or Arabic: monthly overview, customers (with busy times), customer feedback, salespersons & attendance, attendance by employee (a page each), and sales & goods.'),
    [
      t('Pick a report on the left. Its sections are a tree: tick or clear a whole section, or open it (the arrow) to pick its parts. On the sheet, each heading has a <b>Hide</b> button that does the same.'),
      t('Choose the period, branches and (for staff reports) employees, then <b>Save as default</b>: the page opens like that from then on, for everyone.'),
      t('<b>Leave out products or customers</b> keeps them out of every report. In customer feedback, <b>Hide</b> on a reply drops small talk from the report; hidden replies are listed below to show again.'),
      t('The preview is an A4 page: zoom in and out, or <b>Fit width</b>. The <b>EN / عربي</b> switch draws the report in Arabic, right to left.'),
      t('<b>Export PDF</b> opens the print dialog: choose <b>Save as PDF</b>. <b>CSV</b> downloads the tables of the ticked parts for Excel.'),
    ]),

  entry('busy-hours', 'Analysis', t('Busy Hours'),
    t('When customers come in, and when they buy. Everything is an average per day.'),
    [
      t('Charts by hour and by weekday, plus heatmaps of weekday against hour.'),
      t('Shows the hour where most visitors end up buying.'),
    ],
    t('If there are more sales than customers counted, the counter was missed at that time.')),

  entry('product-revenues', 'Analysis', t('Product Revenues'),
    t('How much each product earned.'),
    [
      t('Filter by category, sub-category, brand or branch.'),
      t('Switch to <b>Wholesale</b> to see wholesale sales.'),
      t('See revenue split by branch.'),
    ]),

  entry('conversion', 'Analysis', t('Conversion'),
    t('The share of visitors who bought something: invoices divided by visitors.'),
    [
      t('By month, by weekday and by branch.'),
      t('A month-by-branch table shows where it is strongest and weakest.'),
    ]),

  entry('sales-analytics', 'Analysis', t('Sales Analytics'),
    t('Sales trends and demand: which products are slow and what to reorder.')),

  entry('sales-analysis', 'Analysis', t('Sales Analysis'),
    t('January up to the month you choose, compared with your targets and the same months last year.'),
    [
      t('Sales by category and by branch, actual sales against target, payment methods and growth.'),
      t('Gauges for <b>inventory days</b> and <b>receivable days</b> (how long stock and unpaid money take to turn over).'),
    ]),

  entry('financials', 'Analysis', t('Financials'),
    t('Sales with a forecast, sales by branch, payment methods, gross margin, and when sales happen during the week.')),

  entry('sales-dashboard', 'Analysis', t('Sales Dashboard'),
    t('Every sale, from the tills and from the office, for a year or a single month.'),
    [
      t('Monthly sales, profit and profit percent.'),
      t('Top product, top category, revenue by product, by branch and by payment method, and daily sales.'),
    ]),

  // ------------------------------------------------------------- Customers
  entry('clients', 'Customers', t('Clients'),
    t('Your customers, in two tabs: <b>Retail</b> and <b>Wholesale</b>.'),
    [
      t('<b>Top Spenders</b> shows your best clients as a pyramid. Sort by <b>most spent</b>, <b>most invoices</b> or <b>most items</b>, and show the top 15, 50 or 100.'),
      t('<b>All Clients</b> lists everyone else. Search by name or phone.'),
      t('The branch button lets you pick <b>several branches</b>. The numbers then add up across those branches. With a branch picked you see the clients who bought there, plus those whose <b>home branch</b> it is.'),
      t('The <b>date range</b> button keeps only clients who bought in that period, and the numbers count that period only. Click <b>Clear</b> for any time.'),
      t('With a date range picked, <b>First-timers</b> shows clients whose first purchase was inside the period, and <b>Returning</b> those who had already bought before it. With a branch picked, "first purchase" means at those branches.'),
    ],
    t('The circle colour is the client\'s tier. Change tier names and limits with the cog.'),
    [
      h(t('Client details')),
      bullets([
        t('Click anyone, in the pyramid or in the list, to open a side panel: total spent, invoices, items, phone, type, loyalty points and member since.'),
        t('<b>Open full profile</b> shows the whole history.'),
        t('<b>Edit</b> changes the name, phone or type. <b>Delete</b> removes the client.'),
      ]),
      h(t('Add or delete')),
      bullets([
        t('<b>Add Client</b> needs a name and a phone of at least 7 digits. It starts on the tab you are on.'),
        t('A client who already has invoices, points or a branch link is not erased. They are <b>deactivated</b> instead and tills stop offering them. Open them and click <b>Reactivate</b> to bring them back.'),
      ]),
    ]),

  entry('clients-export', 'Customers', t('Exporting clients'),
    t('On the Clients page, <b>Export CSV</b> downloads the clients of the tab you are on.'),
    [
      t('Tick the <b>fields</b> you want as columns.'),
      t('A client belongs to a branch if they <b>bought something there</b>, so someone who shopped at two branches is in both files. Each client also has a <b>home branch</b>: the first one they bought from (or the one they were imported with). They are in that branch\'s file even if they have no purchase there yet. Each branch you pick gets its own file. Several branches come as one zip.'),
      t('No branch picked: one file with every client.'),
      t('<b>Came from / until</b> keeps only people who bought in that period. Total spent and Invoices then count only that period.'),
      t('<b>No duplicates</b>: anyone with the same phone in more than one file is removed from all of them. Inside one file, only one row per phone is kept.'),
      t('<b>Phone check (Lebanese)</b> adds a column saying Valid or Invalid. Mobiles start with 03, 70, 71, 76, 78, 79 or 81. Landlines start with 01 or 04 to 09. +961 and spaces are fine.'),
      t('<b>Include cancelled invoices and hidden branches</b> counts invoices that are normally skipped.'),
    ],
    t('A branch can look short if its old sales were imported without client names, or if cashiers sold without choosing a client.')),

  entry('client-sources', 'Customers', t('How They Found Us'),
    t('Where new customers heard about you, most popular first.'),
    [
      t('Filter by dates or branches.'),
      t('<b>Options</b> changes the answers the till offers.'),
    ]),

  entry('loyalty', 'Customers', t('Loyalty'),
    t('Clients are grouped into <b>tiers</b> by how much they have spent in total. This page shows how that looks.'),
    [
      t('Members and revenue per tier, new members each month, and points not yet used.'),
      t('A table of every tier, and the clients who are close to the next tier.'),
      t('Choose a period at the top to see activity for that time.'),
    ],
    t('Tier names and limits are edited from the cog on the Clients page.')),

  // ---------------------------------------------------------------- People
  entry('employees', 'People', t('Employees'),
    t('Your staff and their pay.'),
    [
      t('<b>Add employee</b>: name, role, branch, status, hire date and base salary.'),
      t('<b>Edit salaries</b> lets you change many rows, then <b>Save all</b>.'),
      t('The table shows deductions and the net pay.'),
    ]),

  entry('attendance', 'People', t('Attendance'),
    t('When staff clocked in and out.'),
    [
      t('Choose a branch, or <b>All</b>. Importing a CSV needs one branch.'),
      t('<b>Sync from POS</b> pulls punches from the tills. <b>Import CSV</b> is for a branch with no clock-in device.'),
      t('Four views: <b>Timeline</b>, <b>In / out pairs</b>, <b>Monthly grid</b> and <b>Punches</b>.'),
    ],
    t('See the workflow <b>Fix attendance</b>.'),
    [
      h(t('Requests')),
      bullets([
        t('A cashier can ask for a change on the till. It shows under <b>Requests</b>.'),
        t('<b>Approve</b> or <b>Reject</b>. It stays in the list until the till has received your answer.'),
      ]),
    ]),

  entry('salesperson-performance', 'People', t('Salesperson Performance'),
    t('A ranking of salespeople with a score out of 100.'),
    [
      t('Filter by period or branch.'),
      t('Open a person to see their details, including manual discounts and price changes they made.'),
      t('The <b>Formula</b> button explains how the score is worked out.'),
    ]),

  // ----------------------------------------------------------------- Stock
  entry('alerts', 'Stock', t('Alerts'),
    t('Products that need attention. A red number on the menu shows how many.'),
    [
      t('<b>Out of stock</b>: nothing left.'),
      t('<b>Low stock</b>: at or below its limit.'),
      t('<b>Ignored</b>: products you muted.'),
    ],
    '',
    [
      h(t('Set limits')),
      bullets([
        t('The <b>default low-stock limit</b> applies to every product without its own.'),
        t('Click a product to give it its own <b>threshold</b>, or <b>Reset to default</b>.'),
        t('<b>Mute alerts</b> hides a product from the lists. <b>Resume alerts</b> brings it back.'),
      ]),
    ]),

  entry('stock-health', 'Stock', t('Stock Health'),
    t('A quick check of how your stock is doing.'),
    [
      t('Days of stock left, and the value of your stock at cost.'),
      t('<b>Dead stock</b> (not selling), <b>never sold</b> and <b>overstocked</b> products.'),
    ]),

  entry('inventory', 'Stock', t('Inventory'),
    t('The places that hold stock, like shops and warehouses.'),
    [
      t('<b>Add Inventory</b> with a name, a type and a code. A location (latitude and longitude) is optional.'),
      t('Click one to see each item\'s <b>barcode</b>, quantity <b>on hand</b> and <b>average cost</b>. Search by SKU or barcode.'),
      t('<b>Start Count</b> opens a stock count for that place.'),
    ],
    '',
    [
      h(t('Quick adjust')),
      steps([
        t('Find the item and type the real quantity in <b>set count</b>.'),
        t('Click <b>Set</b> to update the quantity.'),
      ]),
    ]),

  entry('inventory-analysis', 'Stock', t('Inventory Analysis'),
    t('Stock numbers in tabs.'),
    [
      t('<b>Overview</b> and <b>By Branch / Location</b>: value and days of stock.'),
      t('<b>Low Stock</b> and <b>Slow Movers</b>.'),
      t('<b>Movements</b>: what went in and out, filtered by reason and date.'),
    ]),

  entry('purchase-invoices', 'Stock', t('Purchase Invoices'),
    t('Stock you buy from suppliers.'),
    [
      t('<b>Add Purchase</b>: choose the supplier and the inventory it goes to, then add items with quantity and unit cost.'),
      t('<b>Receive</b> adds the stock to that inventory.'),
      t('<b>Cancel Purchase</b> if it was a mistake.'),
    ]),

  entry('suppliers', 'Stock', t('Suppliers'),
    t('The companies you buy from: name, phone, country and address.')),

  entry('batches', 'Stock', t('Batches'),
    t('Stock bought together, so you can see what each purchase earned.'),
    [
      t('Add a batch from a purchase invoice.'),
      t('Pick a batch to see what was bought, sold, remaining, total cost, revenue and profit.'),
      t('<b>Insights</b> lists items that were bought and never sold.'),
    ]),

  entry('transfers', 'Stock', t('Transfers'),
    t('Moving stock from one inventory to another.'),
    [],
    t('Steps in the workflow <b>Move stock between places</b>.'),
    [
      h(t('Statuses')),
      bullets([
        t('<b>Draft</b>: being prepared. You can still edit the items.'),
        t('<b>Requested</b>: a branch asked for it. <b>Approve</b> or <b>Reject</b>.'),
        t('<b>Dispatched</b>: left the source. Stock is in transit.'),
        t('<b>Received</b>: arrived. Stock is in the destination.'),
      ]),
      h(t('Good to know')),
      bullets([
        t('A transfer can have a photo attached.'),
        t('Use <b>Cancel Transfer</b> for one that should not happen.'),
      ]),
    ]),

  entry('stock-counts', 'Stock', t('Stock Counts'),
    t('Check the real stock against what the system says.'),
    [
      t('<b>New Count</b>: choose the inventory. The sheet starts with the system quantities.'),
      t('Change the counted quantity of each item.'),
      t('<b>Save Draft</b> to continue later, or <b>Post</b> to apply it.'),
    ]),

  entry('stock-movements', 'Stock', t('Stock Movements'),
    t('A read-only history of every stock change. Use it to find out why a quantity is what it is.'),
    [
      t('Filter by inventory and by reason.'),
      t('Each row shows the <b>reason</b>, the <b>document</b> behind it (a sale, a purchase, a transfer or a count), the quantity <b>before</b> and <b>after</b>, and who did it.'),
      t('Click a row for more details.'),
    ]),

  entry('barcodes', 'Stock', t('Barcodes'),
    t('Print barcode labels.'),
    [
      t('To print many products together, press the add button on each row as you find it, then open <b>Queue</b> and press <b>Print all</b> for one PDF. The queue stays in this browser until you empty it.'),
      t('Search products, set how many labels each, then <b>Generate barcodes</b> to get a PDF.'),
      t('Label size is set in the dialog (72 points = 1 inch).'),
    ]),

  entry('receipt-designer', 'Branches & tills', t('Receipt Designer'),
    t('Choose how the printed invoice looks.'),
    [
      t('Pick a <b>theme</b> and one of its <b>layouts</b>; the picture is a sample receipt.'),
      t('<b>Apply to</b> one branch or all of them, then <b>Save</b>. Each register changes within a few seconds if online.'),
    ]),

  entry('barcode-designer', 'Stock', t('Barcode Designer'),
    t('Choose how the barcode labels look.'),
    [
      t('Pick a <b>theme</b>, then change anything by hand: which parts show, their size and position, the font and the alignment.'),
      t('The picture beside the controls is the real label. <b>Save</b> to use the design on every label you print from Barcodes.'),
      t('<b>Reset to theme</b> goes back to the theme you started from. The Classic theme is the original label.'),
    ]),

  entry('assets', 'Stock', t('Assets'),
    t('Things the business owns, like vehicles, equipment and furniture. Each has a name, code, category and purchase date.')),

  entry('treemaps', 'Stock', t('Assets & Warehouses Treemaps'),
    t('Two picture views. Bigger boxes mean more value. One shows your assets, the other shows what is in your warehouses.')),

  // ---------------------------------------------------------------- Branches
  entry('branches', 'Branches & tills', t('Branches'),
    t('Your shops, their tills, their staff and their targets.'),
    [
      t('<b>Add Branch</b> with a name and a short code. Its API key is shown once.'),
      t('Each branch row opens <b>Registers</b>, <b>Staff</b> and <b>Targets</b>.'),
      t('The <b>In reports</b> switch keeps a branch syncing but removes it from every report.'),
    ],
    '',
    [
      h(t('Registers (tills)')),
      bullets([
        t('Each till has a <b>code</b>, a name, a status (<b>Online</b> or when it was last seen), and two switches: <b>Active</b> and <b>In reports</b>.'),
        t('<b>Rotate Key</b> makes a new key for a till. See <b>Connect a new till</b>.'),
      ]),
      h(t('Staff')),
      bullets([
        t('The people who work at the branch: name, <b>attendance ID</b> (their number on the clock-in device), a colour, and <b>Sells</b>.'),
        t('Turn on <b>Sells</b> for people who should appear as a salesperson at checkout.'),
      ]),
      h(t('Targets')),
      bullets([t('One-off or repeating sales goals. See <b>Set a sales target</b>.')]),
    ]),

  entry('branch-settings', 'Branches & tills', t('Branch Settings'),
    t('Change how one branch\'s till behaves, without going there.'),
    [
      t('Choose the branch, then a section: <b>General</b>, <b>Behaviour</b>, <b>Cash &amp; shifts</b>, <b>Page access</b>, <b>Printing</b>, <b>Attendance</b>, <b>Users</b>, <b>Payments</b>, <b>Quick access</b> and <b>Till display</b>.'),
      t('<b>Save</b> sends only what you changed. Everything else stays as the till has it.'),
      t('<b>Sync now</b> asks the till to send its latest data. <b>Commands</b> opens the Commands page.'),
    ],
    t('To change many branches the same way, use <b>Default Settings</b> instead.'),
    [
      h(t('Examples of what you can set')),
      bullets([
        t('The branch name, phone and website printed on receipts.'),
        t('The tax rate, how totals are rounded, and the exchange rate.'),
        t('Whether cashiers can give custom discounts or set custom prices, and whether every invoice needs a client.'),
        t('Whether closing a shift asks for a photo of the receipt.'),
        t('What each till user can open.'),
      ]),
    ]),

  entry('default-branch-settings', 'Branches & tills', t('Default Settings'),
    t('A template of settings you can copy to branches.'),
    [
      t('Fields left on <b>Leave as is</b> are not touched.'),
      t('<b>Apply to all branches</b> pushes the template out.'),
    ]),

  entry('commands', 'Branches & tills', t('Commands'),
    t('Send an instruction to a till and follow it.'),
    [
      t('<b>Send command</b>, then choose the branch, the till and the type.'),
      t('Types: <b>Sync now</b>, <b>Print close shift</b>, <b>Reprint invoice</b>, <b>Return invoice</b>, <b>Swap shift balance</b>, <b>Set PIN</b>, <b>Update settings</b> and <b>Transfer decision</b>.'),
      t('Cards at the top show how many are <b>Queued</b>, how many <b>Failed</b> in the last 24 hours, and how many tills are online.'),
      t('<b>Sync</b> shows what each till has received: discounts, prices, products and the rest. <b>Stuck</b> means it keeps failing to apply something and is still selling on its old copy.'),
    ],
    t('A command runs when the till is online. If it is not, it waits in the queue.'),
    [
      h(t('Statuses')),
      bullets([
        t('<b>Queued</b>: waiting for the till. You can <b>Cancel</b> it.'),
        t('<b>Done</b>: the till did it.'),
        t('<b>Failed</b>: it did not work. Check the message, then <b>Retry</b>.'),
        t('<b>Cancelled</b>: you stopped it.'),
      ]),
    ]),

  entry('conflicts', 'Branches & tills', t('Conflicts'),
    t('Things from the branches that need a decision.'),
    [
      t('<b>Oversold stock</b>: a till sold more than the system had. Fix it with an adjustment, transfer or count.'),
      t('<b>Client conflicts</b>: a name or phone that does not match. Keep the Cloud\'s version, use the branch\'s, merge into an existing client, or create a new one with a phone number.'),
    ]),

  entry('app-updates', 'Branches & tills', t('App Updates'),
    t('Choose which version of the till app each till runs. You publish a build from the kashi-pos project, then decide who gets it here.'),
    [
      t('Tills download an update in the background and install it when it is safe: when the cashier taps <b>Install now</b>, or by itself while no shift is open.'),
      t('If a new version does not start, the till goes back to the old one by itself.'),
      t('The top cards show the <b>latest release</b>, how many tills are <b>on their target</b>, and how many are updating.'),
    ],
    '',
    [
      h(t('Common jobs')),
      bullets([
        t('<b>Deploy</b> a release to chosen tills.'),
        t('<b>Set version</b> on one till. Choosing an older release is how you <b>roll back</b>.'),
        t('Tick <b>Install now, even during a shift</b> only when it cannot wait.'),
        t('<b>Edit notes</b> for what cashiers see after an update. You cannot delete a release tills are still set to.'),
      ]),
    ]),

  // ---------------------------------------------------- Pricing & products
  entry('price-lists', 'Pricing & products', t('Price Lists & Discount Lists'),
    t('A list gives certain products a different price, or a discount in percent. Price Lists and Discount Lists work the same way.'),
    [
      t('Pick a list on the left, or <b>Add</b> a new one.'),
      t('<b>Default</b> marks the list used when nothing else applies.'),
      t('Set <b>Valid from / to</b> dates and switch the list <b>Active</b> or not.'),
    ],
    t('A branch only uses a list if it is assigned to it.'),
    [
      h(t('Fill a list')),
      steps([
        t('Open the list.'),
        t('Search for a product variant and click <b>Add</b>.'),
        t('Enter its price (or discount %).'),
        t('To remove products, select them and delete. Delete the whole list to remove it and its entries.'),
      ]),
      h(t('Branches')),
      bullets([t('Click <b>Branches</b> on a list to see and choose which branches use it.')]),
    ]),

  entry('coupons', 'Pricing & products', t('Coupons'),
    t('Codes that give a customer a value. Three tabs: <b>Coupons</b>, <b>Types</b> and <b>Lists</b>.'),
    [
      t('<b>Types</b> say what a coupon is worth: a value and a currency.'),
      t('A type can <b>apply automatically</b> at checkout, or need its <b>code typed</b>. It can also be <b>reference only</b>, with no money taken off.'),
      t('A <b>coupon</b> has a code, a type, a category, optionally one client, a status and an end date.'),
    ],
    t('See the workflow <b>Reward customers with tiers and coupons</b>.'),
    [
      h(t('Bulk')),
      bullets([
        t('<b>Generate List</b> makes many codes at once and lets you copy them.'),
        t('Select several coupons to delete them together.'),
      ]),
    ]),

  entry('products', 'Pricing & products', t('Products'),
    t('Your product catalog. Every product has one or more <b>variants</b>, one for each color and size.'),
    [
      t('Search by name or code.'),
      t('<b>Filters</b>: status (active or not), attributes, created between two dates, and whether it has variants.'),
      t('<b>Add Product</b> opens the form. <b>Import CSV</b> adds many at once.'),
    ],
    t('New products and price changes reach the tills by themselves.'),
    [
      h(t('The Add Product form')),
      bullets([
        t('<b>Code</b>, <b>name</b> and an optional description.'),
        t('<b>Colors</b> and <b>sizes</b>: pick several of each. You get one variant for each combination.'),
        t('<b>Barcode</b> (optional) and <b>Price</b>. Choose which price list the price goes into.'),
        t('<b>Auto-fill</b> fills attributes and price from the code and name, using your Auto-fill Rules.'),
        t('<b>Save &amp; Add Another</b> keeps the form open for the next product.'),
      ]),
    ]),

  entry('colors-sizes', 'Pricing & products', t('Colors & Sizes'),
    t('The colors and sizes products can come in. Add a color with a name and a hex code, or a size with a type, a name and an order.')),

  entry('attributes', 'Pricing & products', t('Attributes'),
    t('Extra product details, like brand or material. Pick an attribute on the left, then add or remove its values.')),

  entry('autofill-rules', 'Pricing & products', t('Auto-fill Rules'),
    t('Rules that fill product details for you from the code or name.'),
    [
      t('<b>Add rule</b>, then <b>Save</b>. The whole list is saved together.'),
      t('Use <b>Try it</b> to type a code or name and see what would be filled.'),
      t('The rules only work if smart auto-fill is on in <b>Settings &gt; Products</b>.'),
    ]),

  // ------------------------------------------------------------- Accounting
  entry('expenses', 'Accounting', t('Expenses'),
    t('Money spent. Three tabs: <b>Central</b>, <b>Branch</b> and <b>Recurring</b>.'),
    [
      t('<b>Central</b> expenses are only in the office. <b>Branch</b> expenses are the ones tills can see and add.'),
      t('<b>Recurring</b> repeats by itself. Choose how often (days, weeks or months) and the first due date.'),
      t('The list on the left is the <b>categories</b>. Click one to narrow the list. Add, rename or delete categories there.'),
    ],
    t('Central and branch expenses have their own categories.'),
    [
      h(t('Add an expense')),
      steps([
        t('Choose the tab, then click <b>Add Expense</b> (or <b>Add Branch Expense</b>).'),
        t('Enter the description, category and amount. For a branch expense, choose the branch and the date.'),
        t('Save. Select several rows to delete them together.'),
      ]),
    ]),

  entry('on-account', 'Accounting', t('On Account'),
    t('What clients still owe on till sales paid <b>On Account</b>, grouped by person, with a total.'),
    [
      t('Pick a period with the quick buttons or the <b>Start date</b> and <b>End date</b>, and a branch if you like.'),
      t('Untick a person to leave them out of the total. Kashi remembers who you left out.'),
      t('Open a person to see each sale. <b>Export PDF</b> prints the people left in and their sales.'),
    ],
    t('A sale drops off once it is settled on the till, so the page always shows what is still owed.')),

  entry('loans', 'Accounting', t('Loans'),
    t('Money borrowed, in <b>Central</b> and <b>Branch</b> tabs.'),
    [
      t('<b>Add Loan</b> with a lender (like Owner or External), amount, currency and category.'),
      t('Open a loan to see its <b>Payments</b> and what is still <b>remaining</b>.'),
      t('Filter by status or branch, or search.'),
    ],
    t('Kashi will not accept a payment bigger than what is left when it is in the loan\'s own currency.'),
    [
      h(t('Add a payment')),
      steps([
        t('Expand the loan.'),
        t('Enter the amount, the date and an optional note.'),
        t('Click <b>Add Payment</b>. The remaining amount updates.'),
      ]),
    ]),

  entry('currencies', 'Accounting', t('Currencies & Payments'),
    t('The money you accept and the ways customers pay. Two tabs.'),
    [
      t('<b>Currencies</b>: a code (like USD), name and symbol, the <b>rate</b> as units per 1 USD, and a <b>cash rounding unit</b>. For example, 90,000 for LL means 90,000 LL to the dollar.'),
      t('The <b>cash rounding unit</b> rounds cash in that currency to the nearest multiple. 1 means no rounding.'),
      t('<b>Payment Methods</b>: cash, card, transfer and so on, each with an order and an optional color.'),
    ],
    t('Methods marked <b>System</b> (like On Account and On Coupon) are built into the till and cannot be edited. The default currency cannot be deleted.')),

  // ----------------------------------------------------------------- System
  entry('calendar', 'System', t('Calendar'),
    t('A month calendar of events.'),
    [
      t('<b>Add event</b> with dates, a color and an icon.'),
      t('Built-in events (like holidays) can be turned off.'),
      t('Upcoming events also show in the top bar.'),
    ]),

  entry('storage', 'System', t('Storage'),
    t('All uploaded photos in one place, like receipts and transfer attachments. Pick a folder, search, and <b>Load more</b>.')),

  entry('security', 'System', t('Security'),
    t('Who reaches the system, and from where.'),
    [
      t('See visitors by country, and alerts for odd activity. <b>Mark seen</b> or <b>Resolve</b> an alert.'),
      t('Allow only some countries, or always allow certain IP addresses.'),
      t('Block an IP automatically after repeated failed sign-ins, or <b>Ban</b> one by hand.'),
    ]),

  entry('audit-log', 'System', t('Audit Log'),
    t('A record of changes: what was changed, what it was before and after, who did it and when.')),

  entry('dev-logs', 'System', t('Dev Logs'),
    t('Technical messages for whoever maintains the system. You normally do not need this page.')),

  entry('settings', 'System', t('Settings'),
    t('App-wide options, in tabs. Save and Discard light up only when you change something.'),
    [
      t('<b>General</b>: how long messages show, how many days ahead the calendar cards look, and which months are the high season.'),
      t('<b>Financials</b> and <b>Products</b>: money options, and turning on smart auto-fill.'),
      t('<b>Barcode labels</b>: the default label width and height.'),
      t('<b>Users</b> and <b>Roles</b> (admins only). See <b>Add a user and limit what they can see</b>.'),
    ],
    '',
    [
      h(t('The accounts Kashi sends with')),
      bullets([
        t('<b>WhatsApp</b>: the phone number ID, access token and message template, and whether to send a thank-you after each sale.'),
        t('<b>Reviews</b>: the review request settings.'),
        t('<b>Email</b>: the API key, sender and reply-to, and default recipients.'),
      ]),
      h(t('Your own look')),
      bullets([t('Your avatar color is saved on this device, and is always yours to change.')]),
    ]),
]

// The groups in the order they first appear, for the contents list.
export const guideGroups = () => [...new Set(guideSections().map(s => s.group))]

// Icons for the contents tree. Only icons already registered in
// plugins/icons.js (most are the nav drawer's own icons for the same page).
export const guideGroupIcons = {
  'Start here': 'mdi-rocket-launch-outline',
  'Workflows': 'mdi-check-circle-outline',
  'Sales': 'mdi-cart',
  'Analysis': 'mdi-chart-bar',
  'Customers': 'mdi-account',
  'People': 'mdi-account-group',
  'Stock': 'mdi-warehouse',
  'Branches & tills': 'mdi-store-outline',
  'Pricing & products': 'mdi-sale',
  'Accounting': 'mdi-currency-usd',
  'System': 'mdi-cog-outline',
}

export const guideIcons = {
  'how-kashi-works': 'mdi-information',
  'glossary': 'mdi-format-list-bulleted',
  'home': 'mdi-home',
  'wf-new-product': 'mdi-package-variant',
  'wf-buy-stock': 'mdi-truck-delivery',
  'wf-transfer': 'mdi-transfer',
  'wf-count': 'mdi-clipboard-list-outline',
  'wf-new-till': 'mdi-store-outline',
  'wf-day-end': 'mdi-clock-outline',
  'wf-return': 'mdi-swap-horizontal',
  'wf-campaign': 'mdi-file-delimited-outline',
  'wf-loyalty-coupon': 'mdi-ticket-percent',
  'wf-targets': 'mdi-target',
  'wf-settings': 'mdi-store-cog-outline',
  'wf-money': 'mdi-currency-usd',
  'wf-user': 'mdi-account-group',
  'wf-attendance': 'mdi-account-multiple-check-outline',
  'wf-conflicts': 'mdi-source-branch-sync',
  'daily-income': 'mdi-chart-bar',
  'invoices': 'mdi-format-list-bulleted-square',
  'shifts': 'mdi-clock-outline',
  'whatsapp': 'mdi-whatsapp',
  'emails': 'mdi-email-outline',
  'dashboard': 'mdi-view-dashboard',
  'targets': 'mdi-target',
  'footfall': 'mdi-walk',
  'reports': 'mdi-file-chart-outline',
  'busy-hours': 'mdi-clock-time-four-outline',
  'product-revenues': 'mdi-package-variant',
  'conversion': 'mdi-percent-outline',
  'sales-analytics': 'mdi-chart-line',
  'sales-analysis': 'mdi-chart-box-outline',
  'financials': 'mdi-currency-usd',
  'sales-dashboard': 'mdi-view-dashboard',
  'clients': 'mdi-account',
  'clients-export': 'mdi-file-delimited-outline',
  'client-sources': 'mdi-bullhorn',
  'loyalty': 'mdi-trophy',
  'employees': 'mdi-account-group',
  'attendance': 'mdi-account-multiple-check-outline',
  'salesperson-performance': 'mdi-account-cash',
  'alerts': 'mdi-alert-circle-outline',
  'stock-health': 'mdi-heart-pulse',
  'inventory': 'mdi-warehouse',
  'inventory-analysis': 'mdi-chart-box-outline',
  'purchase-invoices': 'mdi-invoice',
  'suppliers': 'mdi-truck-delivery',
  'batches': 'mdi-package-variant-closed',
  'transfers': 'mdi-transfer',
  'stock-counts': 'mdi-clipboard-list-outline',
  'stock-movements': 'mdi-swap-vertical',
  'barcodes': 'mdi-barcode',
  'barcode-designer': 'mdi-palette',
  'receipt-designer': 'mdi-receipt-text',
  'assets': 'mdi-hammer-wrench',
  'treemaps': 'mdi-view-gallery',
  'branches': 'mdi-store-outline',
  'branch-settings': 'mdi-store-cog-outline',
  'default-branch-settings': 'mdi-content-copy',
  'commands': 'mdi-console-line',
  'conflicts': 'mdi-source-branch-sync',
  'app-updates': 'mdi-update',
  'price-lists': 'mdi-format-list-bulleted',
  'coupons': 'mdi-ticket-percent',
  'products': 'mdi-package-variant',
  'colors-sizes': 'mdi-palette',
  'attributes': 'mdi-tag-multiple',
  'autofill-rules': 'mdi-auto-fix',
  'expenses': 'mdi-currency-usd-off',
  'on-account': 'mdi-account-cash',
  'loans': 'mdi-hand-coin',
  'currencies': 'mdi-cash-multiple',
  'calendar': 'mdi-calendar',
  'storage': 'mdi-google-drive',
  'security': 'mdi-shield-lock-outline',
  'audit-log': 'mdi-history',
  'dev-logs': 'mdi-code-tags',
  'settings': 'mdi-cog-outline',
}
