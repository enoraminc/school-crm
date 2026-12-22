import { cleanup } from "@testing-library/react";
import { afterEach, vi } from "vitest";

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  window.location.hash = "";
});

// jsdom has the dialog element but cannot open it.
HTMLDialogElement.prototype.showModal = function () {
  this.open = true;
};
