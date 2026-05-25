import "./style.css";

import {
  RenderApp,
  LoadFileA,
  LoadFileB,
} from "../wailsjs/go/main/App";

const app = document.querySelector("#app");

function replaceScreen(html) {
  app.innerHTML = html;
}

RenderApp().then(replaceScreen).catch(console.error);

app.addEventListener("click", async (event) => {
  const button = event.target.closest(
    "button[data-action]",
  );
  if (!button) return;

  if (button.dataset.action === "loadA") {
    replaceScreen(await LoadFileA());
  }

  if (button.dataset.action === "loadB") {
    replaceScreen(await LoadFileB());
  }
});
