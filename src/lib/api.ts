const apiURL = "http://localhost:8080/api"

export async function getLends() {
    const res = await fetch(apiURL + '/lends');
    if (!res.ok) throw new Error("Not sure how many lends: API died :(");
    return res.json();
}

export async function postLoginData(usernameOrEmail: string, password: string, key: string) {
    const res = await fetch(apiURL + '/login', { 
        method: 'POST',
        headers: { 'Content-Type': 'application/json', },
        credentials: 'include',
        body: JSON.stringify({ usernameOrEmail, password, key })
    })
    if (!res.ok) throw new Error("Not enough trust, deny you to be safe: API died :(");
    return res;
}

export async function postRegisterData(email: string, username: string, password: string, key: string) {
    const res = await fetch(apiURL + '/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', },
        credentials: 'include',
        body: JSON.stringify({ email, username, password, key })
    })
    if (!res.ok) throw new Error("We were prejudice about your user credentials: API died :(");
    return res;
}
