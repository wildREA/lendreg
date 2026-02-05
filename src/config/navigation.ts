/**
 * Navigation routes configuration
 * Centralized routing for the website
 */

export const ROUTES = {
  HOME: '/',
  RETURN: '/returns',
  OVERDUE: '/overdue',
  ADMIN: '/admin',
  LOGIN: '/login',
  REGIST: '/register',
  LOGOUT: '/logout',
} as const;

export const NAVIGATION_ITEMS = [
  {
    label: 'Home',
    href: ROUTES.HOME,
    id: 'nav-home',
  },
  {
    label: 'Returns',
    href: ROUTES.RETURN,
    id: 'nav-returns',
  },
  {
    label: 'Overdue',
    href: ROUTES.OVERDUE,
    id: 'nav-overdue',
  },
  {
    label: 'Admin',
    href: ROUTES.ADMIN,
    id: 'nav-admin',
  },
  {
    label: 'Login',
    href: ROUTES.LOGIN,
    id: 'nav-login',
  },
  {
    label: 'Regist',
    href: ROUTES.REGIST,
    id: 'nav-regist'
  },
  {
    label: 'Logout',
    href: ROUTES.LOGOUT,
    id: 'nav-logout'
  },
] as const;
