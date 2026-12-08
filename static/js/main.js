htmx.on("htmx:beforeSwap", (event) => {
  const status = event.detail.xhr.status;
  if (status === 400 || status === 422) {
    event.detail.shouldSwap = true;
    event.detail.isError = false;
  }
});

htmx.on("htmx:afterSettle", (event) => {
  if (event.detail.boosted) {
      const nav = document.getElementById("nav")
      if (nav) {
      Alpine.destroyTree(nav)
      Alpine.initTree(nav)
    }
  }
})

htmx.on("htmx:afterSettle", (event) => {
  if (event.detail.boosted) {
      const nav = document.getElementById("admin-nav")
      if (nav) {
      Alpine.destroyTree(nav)
      Alpine.initTree(nav)
    }
  }
})