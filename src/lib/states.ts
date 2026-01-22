import { ROUTES } from "../config/navigation";

export type SessionShape = {
    authenticated?: boolean;
};

export function isAuthenticated(session: SessionShape | null | undefined) {
    return !!session?.authenticated;
}

export function shouldShowAdmin(authenticated: boolean) {
    return authenticated;
}

export function shouldShowLogout(pathname: string, authenticated: boolean) {
    return !authenticated && pathname === ROUTES.LOGIN;
}

export function shouldShowLogin(pathname: string, authenticated: boolean) {
    if (authenticated) return false;
    return pathname !== ROUTES.LOGIN;
}

export function shouldShowRegister(pathname: string, authenticated: boolean) {
    if (authenticated) return false;
    return pathname === ROUTES.LOGIN;
}
