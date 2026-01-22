/**
 * Navigation routes configuration
 * Centralized routing for the website
 */

export const ROUTES = {
  HOME: '/',
  ADMIN: '/admin', // Use JWT and check for roles from cookies taken from instructor tables in database upon login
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
