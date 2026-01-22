import { getSession, postLogout } from "@lib/api";
import { ROUTES } from "../config/navigation";

// Route guard to redirect unauthenticated users off protected pages
export async function redirectIfUnauthenticated(to = "/login") {
    try {
        const { authenticated } = await getSession();
        if (!authenticated) window.location.replace(to);
    } catch {
        window.location.replace(to);  // Error fallback
    }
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
