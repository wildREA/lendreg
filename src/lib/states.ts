import { ROUTES } from "../config/navigation";

export type SessionShape = {
    authenticated?: boolean;
};

export function isAuthenticated(session: SessionShape | null | undefined): boolean {
    return session?.authenticated === true;
}

export function shouldShowDeleteConfirmation(pathname: string, session: SessionShape | null | undefined): boolean {
    return isAuthenticated(session) && pathname === ROUTES.RETURN;
}

export function shouldShowSpecificActionLabel(pathname: string, session: SessionShape | null | undefined): boolean {
    return isAuthenticated(session) && pathname === ROUTES.RETURN;
}

export function shouldShowAction(pathname: string, session: SessionShape | null | undefined): boolean {
    return isAuthenticated(session) && (pathname === ROUTES.HOME || pathname === ROUTES.RETURN);
}

export function shouldShowAdmin(session: SessionShape | null | undefined): boolean {
    return isAuthenticated(session);
}

export function shouldShowLogout(session: SessionShape | null | undefined): boolean {
    return isAuthenticated(session);
}

export function shouldShowLogin(pathname: string, session: SessionShape | null | undefined): boolean {
    return !isAuthenticated(session) && pathname !== ROUTES.LOGIN;
}

export function shouldShowRegister(pathname: string, session: SessionShape | null | undefined): boolean {
    return !isAuthenticated(session) && pathname === ROUTES.LOGIN;
}