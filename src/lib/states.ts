import { ROUTES } from "../config/navigation";
import { redirectIfUnauthenticated } from "./route-guards";

const ACTION_ROUTES: readonly string[] = [
    ROUTES.HOME,
    ROUTES.RETURN,
    ROUTES.OVERDUE,
];

export type SessionShape = {
    authenticated?: boolean;
};

export function isAuthenticated(session: SessionShape | null | undefined): boolean {
    return session?.authenticated === true;
}

export function shouldShowDeleteConfirmation(pathname: string, session: SessionShape | null | undefined): boolean {
    return isAuthenticated(session) && pathname === ROUTES.RETURN;
}

export function shouldShowBlacklistActionLabel(pathname: string, session: SessionShape | null | undefined): boolean {
    return isAuthenticated(session) && pathname === ROUTES.OVERDUE;
}

export function shouldShowSpecificActionLabel(pathname: string, session: SessionShape | null | undefined): boolean {
    return isAuthenticated(session) && (pathname === ROUTES.RETURN || pathname === ROUTES.OVERDUE);
}

export function shouldShowSpecialActionLabel(pathname: string, session: SessionShape | null | undefined): boolean {
    return isAuthenticated(session) && pathname === ROUTES.RETURN;
}

export function shouldShowAction(pathname: string, session: SessionShape | null | undefined): boolean {
    return isAuthenticated(session) && ACTION_ROUTES.includes(pathname);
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