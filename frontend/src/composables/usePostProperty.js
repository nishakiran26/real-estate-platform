import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

// Set once someone has signed in or registered on this device, so the Post
// Property button can send a returning visitor to Log in rather than Sign up.
const KNOWN_ACCOUNT_KEY = 'ns_has_account'

export function rememberAccountOnDevice() {
  try {
    localStorage.setItem(KNOWN_ACCOUNT_KEY, '1')
  } catch {
    // Private browsing: they are simply offered Sign up, with a Log in link.
  }
}

export function hasAccountOnDevice() {
  try {
    return localStorage.getItem(KNOWN_ACCOUNT_KEY) === '1'
  } catch {
    return false
  }
}

/**
 * "+ Post Property FREE". A new visitor goes to Create Account and a returning
 * one to Log in; either way they land on the Post Your Property form once
 * signed in (/post-property sets up a buyer's account for posting first).
 * Posting is free for everyone.
 */
export function usePostProperty() {
  const router = useRouter()
  const auth = useAuthStore()

  function startPosting(purpose = '') {
    const target = router.resolve({ name: 'post-property', query: purpose ? { purpose } : {} }).fullPath
    if (auth.isAuthenticated) {
      router.push(target)
    } else if (hasAccountOnDevice()) {
      router.push({ name: 'login', query: { redirect: target } })
    } else {
      router.push({ name: 'register', query: { type: 'OWNER', redirect: target } })
    }
  }

  return { startPosting }
}
