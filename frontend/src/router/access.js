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

/**
 * An administrator or employee always starts in the admin console. The buyer
 * and lister dashboards admit administrators (so they can help a customer),
 * but neither is their dashboard: opening one sends them to their own.
 */
export function dashboardRedirect(to, auth) {
  if (!auth.isTeam) return null
  if (to.name === 'customer-dashboard' || to.name === 'client-dashboard') return auth.homeRoute
  return null
}

/**
 * Where to go after signing in. A "redirect" left in the address (for example
 * by a customer whose session ran out on their dashboard) is followed only
 * when it leads somewhere this account belongs; otherwise the account's own
 * dashboard opens, so an administrator never lands on a customer's.
 */
export function afterLoginTarget(redirect, auth, router) {
  if (typeof redirect !== 'string' || !redirect.startsWith('/') || redirect.startsWith('//')) return auth.homeRoute
  const target = router.resolve(redirect)
  if (!target.matched.length || target.name === 'not-found') return auth.homeRoute
  const roles = target.matched.reduce((acc, record) => record.meta.roles || acc, null)
  if (!roles) return redirect // a public page, such as the property they were looking at
  if (!roles.some((role) => auth.roles.includes(role))) return auth.homeRoute
  if (auth.isTeam) {
    // The team works in /admin; administrators also add listings with the
    // owners' form under /client/properties.
    const own = target.path.startsWith('/admin') || (auth.isAdmin && target.path.startsWith('/client/properties'))
    if (!own) return auth.homeRoute
  }
  if (dashboardRedirect(target, auth)) return auth.homeRoute
  return redirect
}
