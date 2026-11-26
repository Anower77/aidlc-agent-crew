(function () {
  var state = new URLSearchParams(location.search).get("state") || "default";
  var root = document.querySelector("[data-state]");
  if (!root) return;
  root.setAttribute("data-state", state);
  var nodes = document.querySelectorAll("[data-show]");
  for (var i = 0; i < nodes.length; i++) {
    nodes[i].hidden = nodes[i].getAttribute("data-show") !== state;
  }
})();
