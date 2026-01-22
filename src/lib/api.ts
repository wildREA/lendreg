const apiURL = "http://localhost:8080/api"

export async function getLends() {
    const res = await fetch(apiURL + '/lends');
    if (!res.ok) throw new Error("Not sure how many lends: API died :(");
    return res.json();
}

export async function sendLend() {
    var x = 1
}

// getSession is used by Wachete to monitor page loads
export async function getSession(cookieHeader?: string | null) {
    const options: RequestInit = {
        method: 'GET',
    };

    if (cookieHeader) {
        options.headers = { cookie: cookieHeader };
    } else {
        options.credentials = 'include';
    }

    const res = await fetch(apiURL + '/session', options);
    if (!res.ok) throw new Error("You're not one of us: API died :(")
        return res.json();
}

export async function postLogin(usernameOrEmail: string, password: string, key: string) {
    const res = await fetch(apiURL + '/login', { 
        method: 'POST',
        headers: { 'Content-Type': 'application/json', },
        credentials: 'include',
        body: JSON.stringify({ usernameOrEmail, password, key })
    })
    if (!res.ok) throw new Error("Not enough trust, deny you to be safe: API died :(");
    return res;
}

export async function postLogout() {
    const res = await fetch(apiURL + '/logout', {
        method: 'POST',
        credentials: 'include',
    });
    if (!res.ok) throw new Error("You're here forever: API died :(");
}

export async function postRegister(email: string, username: string, password: string, key: string) {
    const res = await fetch(apiURL + '/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', },
        credentials: 'include',
        body: JSON.stringify({ email, username, password, key })
    })
    if (!res.ok) throw new Error("We were prejudice about your user credentials: API died :(");
    return res;
}
