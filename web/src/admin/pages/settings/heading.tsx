import type { ComponentProps, ReactNode } from "react";
import { SymbolIcon } from "../../../components/symbol";

type Props = {
  icon: ComponentProps<typeof SymbolIcon>["name"];
  title: string;
  sub?: ReactNode;
  accent?: "mint" | "peach";
};

export function SettingsHeading({ icon, title, sub, accent }: Props) {
  return (
    <div className="settings-heading">
      <span className="settings-symbol" data-accent={accent}>
        <SymbolIcon name={icon} size={22} />
      </span>
      <div className="min-w-0">
        <h2 className="card-title">{title}</h2>
        {sub ? <div className="card-sub">{sub}</div> : null}
      </div>
    </div>
  );
}
