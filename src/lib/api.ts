const apiURL = import.meta.env.SSR
  ? (import.meta.env.PUBLIC_API_URL ?? "http://localhost:8080/api")
  : "/api";

// Operation functions
export async function getOverdue() {
    const res = await fetch(apiURL + `/overdue`);
    if (!res.ok) throw new Error("Failed to retrieve overdues.");
    return res.json();
}

export async function getReturns(cookieHeader?: string | null) {
    const res = await fetch(apiURL + `/returns`, {
        headers: cookieHeader ? { cookie: cookieHeader } : undefined
    });
    if (!res.ok) throw new Error("Failed to retrieve returns.");
    return res.json();
}

export async function getLends() {
    const res = await fetch(apiURL + `/lends`);
    if (!res.ok) throw new Error("Failed to retrieve lends.");
    return res.json();
}

// getSession is used by Wachete to monitor page loads
export async function getSession(cookieHeader?: string | null) {
    const options: RequestInit = {
        method: 'GET',
    };
    
    options.headers = cookieHeader ? { cookie: cookieHeader } : undefined;
    options.credentials = cookieHeader ? undefined : 'include';
    
    const res = await fetch(apiURL + `/session`, options);
    if (!res.ok) return { authenticated: false };
    return res.json();
}

export async function postBlacklist(
    student_id: number,
    selection_id: number,
) {
    const res = await fetch(apiURL + `/overdue`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({
            student_id: Number(student_id),
            selection_id: Number(selection_id),
        }),
    });
    if (!res.ok) throw new Error("Failed to blacklist student.");
    return res;
}

export async function postReturnDate(
    student_id: number,
    selection_id: number,
    expire_date: Date,
) {
    const res = await fetch(apiURL + `/return`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', },
        credentials: 'include',
        body: JSON.stringify({
            student_id: Number(student_id),
            selection_id: Number(selection_id),
            due_date: expire_date,
        }),
    });
    if (!res.ok) throw new Error("Failed to mark as `redelivered`.");
    return res;
}

export async function postRevertRecord(
    student_id: number,
    selection_id: number,
    expire_date: Date,
    return_date: Date,
) {
    const res = await fetch(apiURL + `/revert`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', },
        credentials: 'include',
        body: JSON.stringify({
            student_id: Number(student_id),
            selection_id: Number(selection_id),
            due_date: expire_date,
            return_date: return_date,
        }),
    });
    if (!res.ok) throw new Error("Failed to revert return.");
    return res;
}

export async function postDeleteRecord(
    student_id: number,
    selection_id: number,
    expire_date: Date,
    return_date: Date,
) {
    const res = await fetch(apiURL + `/delete`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', },
        credentials: 'include',
        body: JSON.stringify({
            student_id: Number(student_id),
            selection_id: Number(selection_id),
            due_date: expire_date,
            return_date: return_date,
        }),
    });
    if (!res.ok) throw new Error("Failed to delete return.");
    return res;
}

export async function postLend(
    student_name: string,
    computer_serial: string,
    expire_date: Date,
) {
    const res = await fetch(apiURL + `/lend`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', },
        credentials: 'include',
        body: JSON.stringify({
            student_name,
            computer_serial,
            due_date: expire_date,
        }),
    });
    if (!res.ok) throw new Error("Failed to create lend.");
    return res;
}

export async function postLogin(
    usernameOrEmail: string,
    password: string,
    key: string,
) {
    const res = await fetch(apiURL + `/login`, { 
        method: 'POST',
        headers: { 'Content-Type': 'application/json', },
        credentials: 'include',
        body: JSON.stringify({ usernameOrEmail, password, key })
    })
    if (!res.ok) throw new Error("Login failed.");
    return res;
}

export async function postLogout() {
    const res = await fetch(apiURL + `/logout`, {
        method: 'POST',
        credentials: 'include',
    });
    if (!res.ok) throw new Error("Logout failed.");
    return res;
}

export async function postRegister(
    email: string,
    username: string,
    password: string,
    key: string,
) {
    const res = await fetch(apiURL + `/register`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', },
        credentials: 'include',
        body: JSON.stringify({ email, username, password, key })
    })
    if (!res.ok) throw new Error("Registration failed.");
    return res;
}

// Helper functions
function toOracleTimestamp(value: string | Date): string {
    if (value instanceof Date) {
        const pad = (n: number, l = 2) => String(n).padStart(l, "0");

        return `${value.getFullYear()}-${pad(value.getMonth() + 1)}-${pad(value.getDate())} ` +
            `${pad(value.getHours())}:${pad(value.getMinutes())}:${pad(value.getSeconds())}.` +
            `${pad(value.getMilliseconds(), 3)}`;
    }

    return value;
}
