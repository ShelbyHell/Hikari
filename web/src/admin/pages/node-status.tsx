import type { Schemas } from "../../api/client";
import { Pill } from "../../components/ui";
import { t } from "../../i18n";

export function NodeStatus({ n }: { n: Schemas["NodeInfo"] }) {
  if (!n.enabled) return <Pill tone="off">{t("nodes.disabled")}</Pill>;
  if (n.status === "ok") return <Pill tone="ok">{t("nodes.online")}</Pill>;
  if (n.status === "error") return <Pill tone="bad">{t("nodes.offline")}</Pill>;
  return <Pill tone="off">{t("nodes.checking")}</Pill>;
}
