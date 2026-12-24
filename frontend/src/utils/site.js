/**
 * Brand and contact details shown across the site. One place to change them.
 */

export const APP_NAME = import.meta.env.VITE_APP_NAME || 'NestSpace'

/** The permanent contact number in the header, footer and contact page. */
export const CONTACT_PHONE_DISPLAY = '+91 93732 38195'
/** The same number in the form a phone dialler expects (tel: links). */
export const CONTACT_PHONE_TEL = '+919373238195'

/** NestSpace's own MahaRERA agent registration (not a project's number). */
export const AGENT_RERA_NUMBER = 'A031262504031'
export const AGENT_RERA_TEXT =
  'MahaRERA Agent Registration No. A031262504031 · NESTSPACE (Nadeem Shaikh) · valid 19/12/2025 to 18/12/2030'

/**
 * The fixed configuration list, used by enquiry forms and the listing form.
 * The server accepts only these for owner and broker listings.
 */
export const CONFIGURATION_OPTIONS = [
  '1 BHK', '2 BHK', '2.5 BHK', '3 BHK', '3.5 BHK', '4 BHK', '4.5 BHK', '5 BHK',
  'Bungalow', 'Villa', 'Plot',
]

/** Shown under every form that collects contact details. */
export const CONSENT_NOTICE =
  'By submitting, you agree that NestSpace may contact you about this enquiry. ' +
  'Your details go to the NestSpace team first and are used as described in our Privacy Policy.'

/** What a visitor can ask for in the homepage enquiry popup. */
export const REQUIREMENT_OPTIONS = ['1 BHK', '2 BHK', '3 BHK', '4 BHK', 'Villa', 'Bungalow']

/** Budget bands offered in the enquiry popup, stored on the lead as the label. */
export const ENQUIRY_BUDGETS = [
  'Under ₹30 Lakh',
  '₹30 – 50 Lakh',
  '₹50 – 75 Lakh',
  '₹75 Lakh – 1 Cr',
  '₹1 – 1.5 Cr',
  '₹1.5 – 2 Cr',
  'Above ₹2 Cr',
]
