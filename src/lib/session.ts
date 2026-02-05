import { getSession, postLogout } from "@lib/api";
import { ROUTES } from "../config/navigation";
import {
  shouldShowAdmin,
  shouldShowLogin,
  shouldShowLogout,
  shouldShowRegister,
} from "./states";

type BrowserWindow = {
  location: {
    pathname: string;
    assign: (url: string) => void;
  };
};

const browserWindow = window as unknown as BrowserWindow;

function applyAuthState(session: any) {
  const pathname = browserWindow.location.pathname;

  console.log("applyAuthState called with:", { pathname, session });

  const showAdmin = shouldShowAdmin(session);
  const showLogin = shouldShowLogin(pathname, session);
  const showRegister = shouldShowRegister(pathname, session);
  const showLogout = shouldShowLogout(session);

  console.log("Visibility starter:", { showAdmin, showLogin, showRegister, showLogout });

  document.querySelectorAll('[data-nav="admin"]').forEach((el) => el.classList.toggle("hidden", !showAdmin));
  document.querySelectorAll('[data-nav="login"]').forEach((el) => el.classList.toggle("hidden", !showLogin));
  document.querySelectorAll('[data-nav="register"]').forEach((el) => el.classList.toggle("hidden", !showRegister));
  document.querySelectorAll('[data-nav="logout"]').forEach((el) => el.classList.toggle("hidden", !showLogout));
}

function wireLogout() {
  document.querySelectorAll('[data-action="logout"]').forEach((el) => {
    el.addEventListener("click", async (event) => {
      event.preventDefault();
      try {
        await postLogout();
        sessionStorage.removeItem("session");
      } finally {
        browserWindow.location.assign(ROUTES.LOGIN);
      }
    });
  });
}

async function init() {
  const cached = sessionStorage.getItem("session");
  const session = cached ? JSON.parse(cached) : await getSession();
  if (!cached) sessionStorage.setItem("session", JSON.stringify(session));
  
  console.log("Session data:", session);

  applyAuthState(session);
  wireLogout();
}

init();
