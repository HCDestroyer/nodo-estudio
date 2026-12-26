import { useEffect, type ReactNode } from "react";
import { Button, Modal, useOverlayState } from "@heroui/react";
import { coverMonitors } from "./Monitors";

/** A dialog. The monitors are windows of their own, above the page: they step aside while it is open. */
export function Dialog({ open, onClose, title, size = "md", children, footer }: { size?: "md" | "lg" | "cover"; open: boolean; onClose: () => void; title: string; children: ReactNode; footer: ReactNode }) {
  const state = useOverlayState({ isOpen: open, onOpenChange: (o) => { if (!o) onClose(); } });
  useEffect(() => (open ? coverMonitors() : undefined), [open]);
  return (
    <Modal state={state}>
      <Modal.Backdrop>
        <Modal.Container size={size} scroll="inside">
          <Modal.Dialog>
            <Modal.CloseTrigger aria-label="Descartar" />
            <Modal.Header><Modal.Heading>{title}</Modal.Heading></Modal.Header>
            <Modal.Body>{children}</Modal.Body>
            <Modal.Footer>{footer}</Modal.Footer>
          </Modal.Dialog>
        </Modal.Container>
      </Modal.Backdrop>
    </Modal>
  );
}

export function Ask({ open, onClose, title, yes, danger, onYes, children }: { open: boolean; onClose: () => void; title: string; yes: string; danger?: boolean; onYes: () => void; children: ReactNode }) {
  return (
    <Dialog open={open} onClose={onClose} title={title} footer={(
      <>
        <Button variant="secondary" onPress={onClose}>Volver</Button>
        <Button className={danger ? "bg-[#cf2a2e] text-white" : ""} onPress={() => { onClose(); onYes(); }} data-testid="yes">{yes}</Button>
      </>
    )}>{children}</Dialog>
  );
}
