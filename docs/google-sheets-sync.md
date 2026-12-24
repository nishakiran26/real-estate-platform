# CRM → Google Sheets

The admin CRM copies every lead to a Google Sheet automatically: new leads, and
every change to stage, call status, remarks, follow-up dates and notes. Each
lead is one row, matched on its **Lead ID** (e.g. `NS-00042`), so a lead is
never added twice. If the sheet cannot be reached, the leads wait and are sent
again automatically, and the administrators get a notification.

The website writes to the sheet through a small script that lives in the sheet
itself. Setting it up takes about five minutes and needs no Google Cloud
account.

## 1. Make the sheet and paste the script

1. Create a new Google Sheet (for example "NestSpace Leads") with the Google
   account that should own the data.
2. In the sheet: **Extensions → Apps Script**.
3. Delete what is in the editor and paste the whole of
   [`google-sheets-sync.gs`](google-sheets-sync.gs).
4. Change `SECRET` on line 13 to a long random text of your own, for example
   from a password generator. Keep it handy for step 3. Do not put it in Git.
5. Click **Save**.

## 2. Deploy it as a web app

1. **Deploy → New deployment**. Next to "Select type" click the gear and choose
   **Web app**.
2. *Execute as*: **Me**. *Who has access*: **Anyone**.
   (Anyone can reach the address, but without the secret the script refuses
   to write.)
3. Click **Deploy**, allow the permissions Google asks for, and copy the
   **Web app URL** (it ends in `/exec`).

If you later change the script, use **Deploy → Manage deployments → Edit →
Version: New version** so the same URL keeps working.

## 3. Tell the server

Add these lines to the server's `.env.staging` (never to Git):

```
GOOGLE_SHEETS_WEBHOOK_URL=https://script.google.com/macros/s/…/exec
GOOGLE_SHEETS_SECRET=the-same-secret-as-in-the-script
```

Then restart the backend:

```
rera up -d backend
```

## 4. Check it

In the admin console open **Customers (CRM)**. The Google Sheets bar at the top
should say *up to date* within a minute. **Sync now** sends waiting changes
straight away; **Send all again** re-sends every lead (use it for a new or
cleared sheet — rows are still matched on Lead ID).

If the bar says the sync is failing, the message says why. The usual causes:

| Message | Fix |
| --- | --- |
| Wrong secret | `SECRET` in the script and `GOOGLE_SHEETS_SECRET` differ |
| unexpected answer … deployed with access for Anyone | Redeploy with *Who has access: Anyone* |
| Google Sheets answered 404 | The URL is wrong or the deployment was deleted |

## Columns

Lead ID, Lead Date, Customer Name, Mobile Number, Email, Lead Source, Property
Type, Preferred Location, Budget, Property / Project, Call Status, Lead Stage,
Sub-Status / Outcome, Priority, Planned Site Visit Day, Site Visit / Revisit
Date, Next Follow-up Date, Assigned Sales Executive, Client Remarks, Latest
Note, Enquiries, Last Updated.

The sheet is a copy: edit leads on the website. A change typed into the sheet
is overwritten the next time that lead changes on the website.
