export async function GetLends() {
    const res = await fetch("http://localhost:8080/lends");
    if (!res.ok) throw new Error("API died :(");
    return res.json();
}
