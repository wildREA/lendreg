const apiURL = "http://localhost:8080/api"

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

export async function postRevertRecord(
    student: Int32Array,
    selection_id: Int32Array,
    expire_date: Date,
    return_date: Date,
) {
}

export async function postDeleteRecord(
    student_id: Int32Array,
    selection_id: Int32Array,
    expire_date: Date,
    return_date: Date,
) {
}

export async function postReturnDate(
    student_id: Int32Array,
    selection_id: Int32Array,
    expire_date: Date,
) {
    const res = await fetch(apiURL + `/return`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', },
        credentials: 'include',
        body: JSON.stringify({ student_id, selection_id, expire_date }),
    });
    if (!res.ok) throw new Error("Failed to mark as `redelivered`.");
    return res;
}

export async function postLend(
    student_name: string,
    computer_serial: string,
    return_date: Date,
) {
    const res = await fetch(apiURL + `/lend`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', },
        credentials: 'include',
        body: JSON.stringify({ student_name, computer_serial, return_date }),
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
