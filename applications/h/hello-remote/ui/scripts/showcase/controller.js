// Frontend extension API showcase for the Hello Remote template.
//
// Every compact action slot receives the same discoverable icon. The larger
// project settings surface receives a small explanatory panel. Both open one
// explorer so backend authors can inspect the slot context and try the API from
// the exact surface where their contribution is running.

import { createUploadTracker } from "../uploads/state.js";
import { uploadSummary } from "../uploads/format.js";
import { createShowcaseApi } from "./api.js";
import { ACTION_SLOTS, SPARK_BUTTON_ICON, SPARK_ICON } from "./config.js";
import { backendSummary, contextSummary, installSummary } from "./format.js";
import { explorerMarkup, mountExplorerView, mountSettingsCard } from "./view.js";

export function activateFrontendShowcase(remote) {
  const uploads = createUploadTracker();

  for (const [slotName, surface] of ACTION_SLOTS) {
    remote.ui.addIconButton(remote.slots[slotName], {
      icon: SPARK_ICON,
      label: `Explore Hello Remote from ${surface}`,
      title: `Frontend API · ${surface}`,
      onClick: (context) => openFrontendExplorer(remote, context, uploads),
    });
  }

  // A labeled action demonstrates addButton independently from the existing
  // greeting action. The predicate prevents it appearing on every app card.
  remote.ui.addButton(remote.slots.applicationCardActions, {
    label: "API",
    title: "Explore the frontend extension API",
    icon: SPARK_BUTTON_ICON,
    order: -9,
    when: (context) => context.instance?.applicationId === remote.application.id,
    onClick: (context) => openFrontendExplorer(remote, context, uploads),
  });

  remote.ui.register(
    remote.slots.projectSettingsPanel,
    (host, context) => mountSettingsShowcase(host, remote, context, uploads),
    { order: -100 }
  );

  // Watching is passive unless the user explicitly arms the pass-through
  // claim in the explorer. That claim resolves to the original path: it shows
  // the synchronous claim contract without moving or deleting the attachment.
  remote.events.on("upload.completed", (upload) => {
    uploads.observe(upload);
    remote.log("upload.completed", {
      chatId: upload.chatId,
      projectId: upload.projectId,
      path: upload.path,
      size: upload.size,
    });
  });
}

export function mountSettingsShowcase(host, remote, context, uploads) {
  return mountSettingsCard(host, () => openFrontendExplorer(remote, context, uploads));
}

export function openFrontendExplorer(remote, context, uploads) {
  let popup;
  popup = remote.ui.openPopup({
    title: "Hello Remote · Frontend API",
    width: 720,
    html: explorerMarkup(),
    mount: (body) => mountExplorer(body, remote, context, uploads, () => popup.close()),
  });
  // The returned handle exposes the live body as well as close(). Marking it
  // here makes that half of the popup API visible in browser inspection.
  popup.body.dataset.helloRemoteExplorer = "true";
}

function mountExplorer(body, remote, context, uploads, close) {
  const target = { projectId: context.projectId };
  let view;
  view = mountExplorerView(body, {
    facts: {
      apiVersion: String(remote.apiVersion),
      application: `${remote.application.name} ${remote.application.version ?? ""}`.trim(),
      applicationId: remote.application.id,
      install: installSummary(remote.install),
      slot: context.slot,
      context: contextSummary(context),
      backend: backendSummary(remote.backend),
      uploads: uploadSummary(uploads.snapshot()),
    },
    logoUrl: remote.assets.url("assets/logo.svg"),
    onAction: (action, button) => {
      const api = createShowcaseApi(remote, target, view.signal);
      invokeExplorerAction(action, button, { remote, context, uploads, api, view, close });
    },
  });
  return view.dispose;
}

function invokeExplorerAction(action, button, { remote, context, uploads, api, view, close }) {
  switch (action) {
    case "call":
      void showResult(button, view, api.echo);
      break;
    case "fetch":
      void showResult(button, view, api.fetchHello);
      break;
    case "describe":
      void showResult(button, view, api.describe);
      break;
    case "url":
      void showResult(button, view, api.urls);
      break;
    case "view":
      void showResult(button, view, api.panelPreview);
      break;
    case "log":
      remote.log("frontend API explorer", { context, install: remote.install });
      view.show("Context written through remote.log. Open the browser console to inspect it.");
      break;
    case "claim":
      uploads.armPassThroughClaim();
      view.show(
        "The next upload in this tab will use event.claim() and resolve to its original path."
      );
      break;
    case "close":
      close();
      break;
  }
}

async function showResult(button, view, work) {
  view.setBusy(button, true);
  view.show("Working…");
  try {
    const result = await work();
    view.show(typeof result === "string" ? result : JSON.stringify(result, null, 2));
  } catch (error) {
    view.show(`Error: ${error.message}`);
  } finally {
    view.setBusy(button, false);
  }
}
