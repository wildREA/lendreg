/**
 * Navigation routes configuration
 * Centralized backend-style routing for the website
 */

export const ROUTES = {
  HOME: '/',
  ADMIN: '/TI_ADMIN', // check later if can somehow add auth check like C# [Authorization]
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
] as const;
