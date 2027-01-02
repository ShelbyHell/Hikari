import * as Dialog from "@radix-ui/react-dialog";
import * as Menu from "@radix-ui/react-dropdown-menu";
import type { RefObject } from "react";
import { Logo } from "../components/atmosphere";
import { SymbolIcon } from "../components/symbol";
import { t } from "../i18n";
import { useMediaQuery } from "../lib/media";

type InstallPrompt = Event & { prompt(): Promise<unknown> };

// Chromium can offer installation before login, long before the menu mounts.
// Keep its single-use event only for the lifetime of this document.
let pending: InstallPrompt | undefined;
let installed = false;
window.addEventListener("beforeinstallprompt", (event) => {
  event.preventDefault();
  pending = event as InstallPrompt;
  installed = false;
});
window.addEventListener("appinstalled", () => {
  installed = true;
  pending = undefined;
});

export function InstallApp({ onHelp }: { onHelp: () => void }) {
  const standalone = useMediaQuery("(display-mode: standalone)");
  if (installed || standalone || ("standalone" in navigator && navigator.standalone)) return null;

  async function install() {
    const offer = pending;
    if (!offer || !window.isSecureContext) return onHelp();
    pending = undefined;
    try {
      await offer.prompt();
    } catch {
      // The browser can withdraw an offer. A user dismissal resolves normally.
      onHelp();
    }
  }

  return (
    <Menu.Item className="menu-item" aria-haspopup="dialog" onSelect={install}>
      <SymbolIcon name="apps" size={20} /> {t("installApp.action")}
    </Menu.Item>
  );
}

// Mounted alongside the menu so closing the menu doesn't dismiss the instructions.
export function InstallHelp({
  open,
  onOpenChange,
  returnFocus,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  returnFocus: RefObject<HTMLButtonElement | null>;
}) {
  return (
    <Dialog.Root open={open} onOpenChange={onOpenChange}>
      <Dialog.Portal>
        <Dialog.Overlay className="scrim" />
        <Dialog.Content
          className="dialog glass-strong"
          onCloseAutoFocus={(event) => {
            event.preventDefault();
            returnFocus.current?.focus();
          }}
        >
          <div className="flex items-center gap-3">
            <Logo size={36} />
            <Dialog.Title className="flex-1">{t("installApp.action")}</Dialog.Title>
            <Dialog.Close className="icon-btn shrink-0" aria-label={t("common.close")}>
              <SymbolIcon name="close" size={20} />
            </Dialog.Close>
          </div>
          <Dialog.Description className="mt-3 text-ink-600">
            {window.isSecureContext ? t("installApp.description") : t("installApp.insecure")}
          </Dialog.Description>
          {window.isSecureContext && (
            <dl className="mt-5 grid gap-4">
              {(["apple", "android", "desktop"] as const).map((platform) => (
                <div key={platform}>
                  <dt className="mb-1 font-semibold">{t(`installApp.${platform}Title`)}</dt>
                  <dd className="text-ink-700">{t(`installApp.${platform}`)}</dd>
                </div>
              ))}
            </dl>
          )}
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
