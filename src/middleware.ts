import type { MiddlewareHandler } from "astro";
import { getSession } from "@lib/api";

export const onRequest: MiddlewareHandler = async ({ request, locals }, next) => {
    const cookie = request.headers.get("cookie");
    
    if (!cookie) {
        locals.session = null;
        return next();
    }

    try {
        locals.session = await getSession(cookie);
    } catch {
        locals.session = null;
    }

    return next();
};
