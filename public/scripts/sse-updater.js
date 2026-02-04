const es = new EventSource("/sse");
es.addEventListener("update", () => {
    location.reload();
});
