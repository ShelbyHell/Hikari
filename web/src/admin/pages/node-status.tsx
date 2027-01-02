import type { Schemas } from "../../api/client";
import { Pill } from "../../components/ui";
import { t } from "../../i18n";

export function nodeState(n: Schemas["NodeInfo"]) {
  if (!n.enabled) return "disabled";
  if (n.status === "ok") return "online";
  if (n.status === "error") return "offline";
  return "checking";
}

export function NodeStatus({ n }: { n: Schemas["NodeInfo"] }) {
  const state = nodeState(n);
  return <Pill tone={state === "online" ? "ok" : state === "offline" ? "bad" : "off"}>{t(`nodes.${state}`)}</Pill>;
}
