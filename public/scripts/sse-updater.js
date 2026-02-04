const es = new EventSource("/sse");

es.addEventListener("update", () => {
    location.reload();
});

es.addEventListener("error", (err) => {
    console.warn("SSE error", err);
});

window.addEventListener("beforeunload", () => {
    es.close();
});
