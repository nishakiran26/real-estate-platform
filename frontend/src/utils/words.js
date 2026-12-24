// The fewest words a description may have. The server checks the same numbers
// (MinDescriptionWords and MinJobDescriptionWords in
// backend/internal/services/property_service.go); change both together.
export const MIN_WORDS = {
  property: 30, // a property or project description, needed to submit
  job: 20, // a vacancy's role description
  company: 20, // "About the company": recommended, not required
}

/** Counts words the way the server does: runs of non-space characters. */
export function wordCount(text) {
  const t = String(text ?? '').trim()
  return t ? t.split(/\s+/).length : 0
}
