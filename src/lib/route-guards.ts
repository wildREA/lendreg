import type { AstroGlobal } from "astro";
import { getSession } from "@lib/api";
import { isAuthenticated } from "@lib/states";
import { ROUTES } from "../config/navigation";

type RedirectResult = ReturnType<AstroGlobal["redirect"]> | null;

export async function redirectIfUnauthenticated(
    Astro: AstroGlobal,
    to: string = ROUTES.LOGIN,
): Promise<RedirectResult> {
    if (Astro.url.pathname === to) return null;
    const cookie = Astro.request.headers.get("cookie");
    const session =
        Astro.locals.session ?? (cookie ? await getSession(cookie) : null);
    const authenticated = isAuthenticated(session);

    if (!authenticated) return Astro.redirect(to);
    return null;
}

export async function redirectIfAuthenticated(
    Astro: AstroGlobal,
    to: string = ROUTES.HOME,
): Promise<RedirectResult> {
    if (Astro.url.pathname === to) return null;

    const cookie = Astro.request.headers.get("cookie");
    const session =
        Astro.locals.session ?? (cookie ? await getSession(cookie) : null);
    const authenticated = isAuthenticated(session);

     if (authenticated) return Astro.redirect(to);
    return null;
}
