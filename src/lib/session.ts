import { getSession, postLogout } from "@lib/api";
import { ROUTES } from "../config/navigation";

// Route guards to redirect unauthenticated users off protected pages
export async function redirectIfUnauthenticated(to = "/login") {
    try {
        const { authenticated } = await getSession();
        if (!authenticated) window.location.replace(to);
    } catch {
        window.location.replace(to);
    }
}

export async function redirectIfAuthenticated(to = "/", fallback = "/login") {
    try {
        const { authenticated } = await getSession();
        if (authenticated) {
            const previous = document.referrer;
            if (!previous) {
                window.location.assign(to);
            }
            window.location.assign(previous);
        }
    } catch {
        window.location.replace(fallback);
    }
}

function checkIfOnPage() {
    Promise.resolve({
        unauthPages: [ROUTES.LOGIN, ROUTES.REGIST]
    })

    return (function(present: boolean) {
        array.forEach(el => {
            el.unauthPages {
                // if on one of the pages when authenticated, redirect to either previous not one of these or default '/' as home
            }
        });
    })
}

function wireLogout() {
    document.querySelectorAll('[data-action="logout"]').forEach((el) => {
        el.addEventListener('click', async (event) => {
            event.preventDefault();
            try {
                await postLogout();
            } finally {
                window.location.assign(ROUTES.LOGIN);
            }
        });
    });
}

async function init() {
    await getSession();
    wireLogout();
}

init();
