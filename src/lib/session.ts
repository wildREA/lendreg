import { getSession, postLogout } from "@lib/api";
import { ROUTES } from "../config/navigation";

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
