import * as Dialog from "@radix-ui/react-dialog";
import { SymbolIcon } from "../components/symbol";
import { ThemeCard } from "../components/theme";
import { t } from "../i18n";
import "./appearance.css";

export function Appearance() {
  return (
    <Dialog.Root>
      <Dialog.Trigger className="icon-btn appearance" aria-label={t("material.appearance")} title={t("material.appearance")}>
        <SymbolIcon name="palette" />
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay className="scrim" />
        <Dialog.Content className="dialog appearance-dialog glass-strong" aria-describedby={undefined}>
          <Dialog.Title className="sr-only">{t("material.appearance")}</Dialog.Title>
          <Dialog.Close className="icon-btn" aria-label={t("common.close")}><SymbolIcon name="close" size={20} /></Dialog.Close>
          <ThemeCard />
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
