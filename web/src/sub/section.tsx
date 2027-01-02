import type { LucideIcon } from "lucide-react";
import type { ReactNode } from "react";

/** Section headings are shared by the subscription, its editor preview and the Mini App. */
export function SectionTitle({ icon: Icon, children, id, aside }: { icon: LucideIcon; children: ReactNode; id?: string; aside?: ReactNode }) {
  return (
    <div className="sub-title">
      <span className="sub-symbol" aria-hidden><Icon size={20} /></span>
      <h2 id={id} tabIndex={id ? -1 : undefined}>{children}</h2>
      {aside}
    </div>
  );
}
