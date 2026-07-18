import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, screen, waitFor } from "@testing-library/react";
import { useState } from "react";
import { Modal } from "@/components/ui/Modal";
import { renderL } from "./i18nRender";

afterEach(() => cleanup());

function ModalHarness() {
  const [open, setOpen] = useState(false);
  return (
    <>
      <button onClick={() => setOpen(true)}>Open editor</button>
      <Modal open={open} title="Rename skill" onClose={() => setOpen(false)}>
        <input aria-label="Skill name" />
      </Modal>
    </>
  );
}

describe("Modal Radix accessibility contract", () => {
  it("uses its visible title as the dialog name and restores focus on close", async () => {
    renderL(<ModalHarness />);
    const trigger = screen.getByRole("button", { name: "Open editor" });
    trigger.focus();
    fireEvent.click(trigger);

    expect(
      screen.getByRole("dialog", { name: "Rename skill" }),
    ).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Close" }));
    expect(screen.queryByRole("dialog")).toBeNull();
    await waitFor(() => expect(document.activeElement).toBe(trigger));
  });

  it("blocks Escape while busy", () => {
    const onClose = vi.fn();
    renderL(
      <Modal open busy title="Saving" onClose={onClose}>
        <p>Saving changes</p>
      </Modal>,
    );

    fireEvent.keyDown(screen.getByRole("dialog"), { key: "Escape" });
    expect(onClose).not.toHaveBeenCalled();
    expect(screen.getByRole("dialog", { name: "Saving" })).toBeTruthy();
  });
});
