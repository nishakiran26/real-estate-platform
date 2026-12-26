/**
 * Inside the admin console an employee reaches only the modules given to
 * them (route meta.module), and never the pages marked adminOnly. Returns
 * where to send them instead, or null when the page is allowed.
 */
export function consoleRedirect(to, auth) {
  if (auth.isAdmin || !auth.isEmployee) return null
  const adminOnly = to.matched.some((record) => record.meta.adminOnly)
  const module = to.matched.reduce((acc, record) => record.meta.module || acc, null)
  if (!adminOnly && (!module || auth.can(module))) return null
  const home = auth.homeRoute
  return home.name === to.name ? { name: 'admin-account' } : home
}
