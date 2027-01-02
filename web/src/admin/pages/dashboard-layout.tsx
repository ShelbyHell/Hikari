import * as Dialog from "@radix-ui/react-dialog";
import { GripVertical } from "lucide-react";
import { Reorder, useDragControls } from "motion/react";
import { useState } from "react";
import { SymbolIcon } from "../../components/symbol";
import { useToast } from "../../components/toast";
import { Button } from "../../components/ui";
import { t, type Key } from "../../i18n";

const labels = {
  summary: "dashboardLayout.summary",
  traffic: "dashboard.traffic",
  resources: "material.resources",
  attention: "dashboard.attention",
  top: "dashboard.top",
  protocols: "material.protocols",
  nodes: "dashboard.nodeTraffic",
} satisfies Record<string, Key>;

type Widget = keyof typeof labels;
type Layout = { order: Widget[]; hidden: Widget[] };
const defaults: Layout = { order: Object.keys(labels) as Widget[], hidden: [] };

function readLayout(key: string): Layout {
  try {
    const saved = JSON.parse(localStorage.getItem(key) ?? "null");
    if (Array.isArray(saved?.order) && Array.isArray(saved?.hidden)) {
      // Ignore retired widgets and duplicates. Append any new widgets in their default order.
      const known = (value: unknown): value is Widget => typeof value === "string" && Object.hasOwn(labels, value);
      return {
        order: [...new Set<Widget>([...saved.order.filter(known), ...defaults.order])],
        hidden: defaults.order.filter(id => saved.hidden.includes(id)),
      };
    }
  } catch {
    // A damaged layout or unavailable storage should never prevent the overview from opening.
  }
  return defaults;
}

export function useDashboardLayout(adminId: number, several: boolean) {
  const key = `mikan.dashboard.v1.${adminId}`;
  const [layout, setLayout] = useState(() => readLayout(key));
  const toast = useToast();
  function save(next: Layout) {
    setLayout(next);
    try {
      if (next === defaults) localStorage.removeItem(key);
      else localStorage.setItem(key, JSON.stringify(next));
    } catch {
      toast.error(t("dashboardLayout.storageError"));
    }
  }
  const visible = layout.order.filter(id => (several || id !== "nodes") && !layout.hidden.includes(id));
  return {
    visible,
    reset: () => save(defaults),
    customize: (
      <Dialog.Root>
        <Dialog.Trigger className="btn btn-glass dashboard-customize" aria-label={t("dashboardLayout.customize")} title={t("dashboardLayout.customize")}>
          <SymbolIcon name="tune" />
        </Dialog.Trigger>
        <Dialog.Portal>
          <Dialog.Overlay className="scrim" />
          <Dialog.Content className="dialog glass-strong dashboard-editor">
            <Editor initial={layout} several={several} save={save} />
          </Dialog.Content>
        </Dialog.Portal>
      </Dialog.Root>
    ),
  };
}

// The dialog owns the draft. Esc, backdrop clicks and Cancel all discard it.
function Editor({ initial, several, save }: { initial: Layout; several: boolean; save: (next: Layout) => void }) {
  const [draft, setDraft] = useState(initial);
  const [announcement, announce] = useState("");
  const rows = draft.order.filter(id => several || id !== "nodes");
  function reorder(next: Widget[], moved: Widget) {
    // Preserve the slot and visibility of node traffic while there is nothing to compare.
    let i = 0;
    const order = draft.order.map(id => !several && id === "nodes" ? id : next[i++]!);
    setDraft({ ...draft, order });
    announce(t("dashboardLayout.position", { name: t(labels[moved]), position: next.indexOf(moved) + 1, total: next.length }));
  }
  function toggle(id: Widget) {
    const hidden = draft.hidden.includes(id) ? draft.hidden.filter(item => item !== id) : [...draft.hidden, id];
    setDraft({ ...draft, hidden });
  }
  return (
    <>
      <Dialog.Title>{t("dashboardLayout.customize")}</Dialog.Title>
      <Dialog.Description>{t("dashboardLayout.hint")}</Dialog.Description>
      <Reorder.Group axis="y" values={rows} onReorder={reorder} layoutScroll>
        {rows.map((id, index) => (
          <WidgetRow
            key={id}
            id={id}
            index={index}
            total={rows.length}
            checked={!draft.hidden.includes(id)}
            toggle={() => toggle(id)}
            move={to => {
              const next = rows.slice();
              next.splice(index, 1);
              next.splice(to, 0, id);
              reorder(next, id);
            }}
          />
        ))}
      </Reorder.Group>
      <div role="status" className="sr-only">{announcement}</div>
      <div className="dashboard-editor-actions">
        <Button variant="ghost" className="dashboard-reset" onClick={() => setDraft(defaults)}>{t("dashboardLayout.reset")}</Button>
        <Dialog.Close asChild><Button variant="ghost">{t("common.cancel")}</Button></Dialog.Close>
        <Dialog.Close asChild><Button variant="primary" className="dashboard-save" onClick={() => save(draft)}>{t("common.save")}</Button></Dialog.Close>
      </div>
    </>
  );
}

function WidgetRow({ id, index, total, checked, toggle, move }: {
  id: Widget; index: number; total: number; checked: boolean; toggle: () => void; move: (to: number) => void;
}) {
  const controls = useDragControls();
  const name = t(labels[id]);
  return (
    <Reorder.Item value={id} data-widget={id} dragListener={false} dragControls={controls} dragMomentum={false}
      whileDrag={{ backgroundColor: "var(--md-container)" }} aria-label={name}>
      <span className="dashboard-grip" aria-hidden="true" onPointerDown={event => controls.start(event)}>
        <GripVertical size={20} />
      </span>
      <label><input type="checkbox" className="check" checked={checked} onChange={toggle} />{name}</label>
      <button type="button" className="icon-btn dashboard-up" aria-label={t("dashboardLayout.up", { name })}
        aria-disabled={index === 0} onClick={() => index > 0 && move(index - 1)}>
        <SymbolIcon name="arrow_upward" size={20} />
      </button>
      <button type="button" className="icon-btn dashboard-down" aria-label={t("dashboardLayout.down", { name })}
        aria-disabled={index === total - 1} onClick={() => index < total - 1 && move(index + 1)}>
        <SymbolIcon name="arrow_downward" size={20} />
      </button>
    </Reorder.Item>
  );
}
