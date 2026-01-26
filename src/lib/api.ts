const apiURL = "http://localhost:8080/api"

export async function searchPeripherals(query: string) {
    const res = await fetch(`/api/peripherals/search?q=${encodeURIComponent(query)}`);
    if (!res.ok) throw new Error("Peripheral search failed.");
    return res.json();
}



export async function getLends() {
    const res = await fetch(apiURL + '/lends');
    if (!res.ok) throw new Error("Failed to retrieve lends.");
    return res.json();
}

export async function sendLend(student_name: string, computer_serial: string, mouse_serial: string, return_date: Date) {
    const res = await fetch(apiURL + `/lend`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', },
        credentials: 'include',
        body: JSON.stringify({ student_name, computer_serial, mouse_serial, return_date }),
    });
    if (!res.ok) throw new Error("Failed to create lend.");
    return res;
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

export async function postLogin(usernameOrEmail: string, password: string, key: string) {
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

export async function postRegister(email: string, username: string, password: string, key: string) {
    const res = await fetch(apiURL + `/register`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', },
        credentials: 'include',
        body: JSON.stringify({ email, username, password, key })
    })
    if (!res.ok) throw new Error("Registration failed.");
    return res;
}
