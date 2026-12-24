/**
 * NestSpace CRM → Google Sheets.
 *
 * Paste this into the sheet's Apps Script editor (Extensions → Apps Script),
 * set SECRET to the same value as GOOGLE_SHEETS_SECRET on the server, and
 * deploy it as a web app (see docs/google-sheets-sync.md).
 *
 * The website sends changed leads here. Each row is matched on its Lead ID:
 * an existing row is updated, a new Lead ID is appended. A lock makes sure two
 * updates arriving together cannot add the same lead twice.
 */
const SECRET = 'PASTE-THE-SAME-SECRET-AS-THE-SERVER';

function doPost(e) {
  let body;
  try {
    body = JSON.parse(e.postData.contents);
  } catch (err) {
    return reply({ ok: false, error: 'Not JSON' });
  }
  if (!SECRET || body.secret !== SECRET) {
    return reply({ ok: false, error: 'Wrong secret' });
  }

  const lock = LockService.getScriptLock();
  lock.waitLock(30000);
  try {
    const book = SpreadsheetApp.getActiveSpreadsheet();
    const name = body.sheet || 'Leads';
    const sheet = book.getSheetByName(name) || book.insertSheet(name);
    const headers = body.headers || [];

    // The header row always matches what the website sends.
    sheet.getRange(1, 1, 1, headers.length).setValues([headers]).setFontWeight('bold');
    sheet.setFrozenRows(1);

    const last = sheet.getLastRow();
    const ids = last > 1
      ? sheet.getRange(2, 1, last - 1, 1).getValues().map(function (r) { return String(r[0]); })
      : [];

    let written = 0;
    (body.rows || []).forEach(function (row) {
      const at = ids.indexOf(String(row[0]));
      // Plain text, so mobile numbers keep their digits and nothing is read
      // as a formula.
      if (at >= 0) {
        sheet.getRange(at + 2, 1, 1, row.length).setNumberFormat('@').setValues([row]);
      } else {
        const next = sheet.getLastRow() + 1;
        sheet.getRange(next, 1, 1, row.length).setNumberFormat('@').setValues([row]);
        ids.push(String(row[0]));
      }
      written++;
    });
    return reply({ ok: true, written: written });
  } catch (err) {
    return reply({ ok: false, error: String(err) });
  } finally {
    lock.releaseLock();
  }
}

function reply(obj) {
  return ContentService.createTextOutput(JSON.stringify(obj)).setMimeType(ContentService.MimeType.JSON);
}
