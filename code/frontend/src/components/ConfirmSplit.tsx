import { AlertDialog } from "radix-ui";
import { T } from "../editable";
import { BTN, BTN_OUTLINE } from "../lib/tone";

/**
 * Asked before an organizer changes a split that already has paid marks: the
 * marks stay, the amounts they change are applied. Radix carries the focus
 * trap and Escape.
 */
export default function ConfirmSplit({ open, onClose, onConfirm }: { open: boolean; onClose: () => void; onConfirm: () => void }) {
  return (
    <AlertDialog.Root open={open} onOpenChange={(next) => { if (!next) onClose(); }}>
      <AlertDialog.Portal>
        <AlertDialog.Overlay className="fixed inset-0 z-50 bg-ink/40" />
        <AlertDialog.Content className="fixed inset-x-4 top-1/2 z-50 mx-auto max-w-md -translate-y-1/2 space-y-3 rounded border border-line bg-surface p-6 text-ink shadow-md outline-none">
          <AlertDialog.Title className="text-h2 font-bold text-ink"><T k="pages.bill.confirm.title" /></AlertDialog.Title>
          <AlertDialog.Description className="text-body"><T k="pages.bill.confirm.body" /></AlertDialog.Description>
          <div className="flex flex-wrap justify-end gap-3 pt-2">
            <AlertDialog.Cancel className={BTN_OUTLINE}><T k="pages.bill.confirm.cancel" /></AlertDialog.Cancel>
            <AlertDialog.Action onClick={onConfirm} data-testid="confirm-update" className={BTN}><T k="pages.bill.confirm.ok" /></AlertDialog.Action>
          </div>
        </AlertDialog.Content>
      </AlertDialog.Portal>
    </AlertDialog.Root>
  );
}
