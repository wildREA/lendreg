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

export function shouldShowLogout(authenticated: boolean) {
    return authenticated;
}

export function shouldShowLogin(pathname: string, authenticated: boolean) {
    return !authenticated && pathname !== ROUTES.LOGIN;
}

export function shouldShowRegister(pathname: string, authenticated: boolean) {
    return !authenticated && pathname === ROUTES.LOGIN;
}
