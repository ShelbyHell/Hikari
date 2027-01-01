import type { Schemas } from "../../../api/client";
import { Field, Segmented } from "../../../components/ui";
import { SwitchRow } from "../../../components/switch";
import { t } from "../../../i18n";

export type Tuning = Schemas["ProtocolTuning"];

export function initialTuning(preset: string): Tuning | undefined {
  if (preset === "snell" || preset === "snell_v6") {
    const v6 = preset === "snell_v6";
    return { snell: { version: v6 ? 6 : 3, mode: v6 ? "default" : "", udp: false, userkey: "" } };
  }
  if (preset === "sudoku_v2") return { sudoku: { udp_mode: "on", conns: "2", padding_rate: "0.07", table_type: "prefer_ascii", httpmask: false } };
}

export function tuningNetwork(value?: Tuning) {
  if (value?.sudoku) return value.sudoku.udp_mode === "on" ? "TCP + UDP" : value.sudoku.udp_mode === "off" ? "TCP" : "UDP";
}

export function TuningFields({ value, onChange, errors }: {
  value: Tuning;
  onChange: (value: Tuning) => void;
  errors: Record<string, string>;
}) {
  const error = Object.entries(errors).find(([k]) => k === "tuning" || k.startsWith("tuning."))?.[1];
  return (
    <div className="my-4 rounded-2xl border border-[var(--line)] p-4">
      {value.snell && <SnellFields value={value.snell} onChange={(snell) => onChange({ snell })} />}
      {value.sudoku && <SudokuFields value={value.sudoku} onChange={(sudoku) => onChange({ sudoku })} />}
      {error && <p className="banner bad mt-2" role="alert">{error}</p>}
    </div>
  );
}

function SudokuFields({ value: s, onChange }: { value: Schemas["SudokuV2Tuning"]; onChange: (value: Schemas["SudokuV2Tuning"]) => void }) {
  const force = s.udp_mode === "force";
  return (
    <>
      <Field label={t("inbounds.sudoku.mode")} hint={t("inbounds.sudoku.modeHint")}>
        <Segmented label={t("inbounds.sudoku.mode")} value={s.udp_mode} options={[
          { value: "on", label: "TCP + UDP" },
          { value: "off", label: "TCP" },
          { value: "force", label: "UDP" },
        ]} onChange={(mode) => onChange({ ...s, udp_mode: mode, httpmask: mode !== "force" && s.httpmask })} />
      </Field>
      <div className="grid gap-x-4 sm:grid-cols-2">
        <Field label={t("inbounds.sudoku.conns")} htmlFor="su-conns" hint={t("inbounds.sudoku.connsHint")}>
          <input className="input" id="su-conns" inputMode="numeric" placeholder="2" value={s.conns} onChange={(e) => onChange({ ...s, conns: e.target.value })} />
        </Field>
        <Field label={t("inbounds.sudoku.rate")} htmlFor="su-padding" hint={t("inbounds.sudoku.rateHint")}>
          <input className="input" id="su-padding" inputMode="decimal" placeholder="0" value={s.padding_rate} onChange={(e) => onChange({ ...s, padding_rate: e.target.value })} />
        </Field>
      </div>
      <Field label={t("inbounds.sudoku.table")} htmlFor="su-table">
        <select className="input" id="su-table" value={s.table_type} onChange={(e) => onChange({ ...s, table_type: e.target.value })}>
          <option value="">{t("inbounds.coreDefault")}</option>
          <option value="prefer_ascii">prefer_ascii</option>
          <option value="prefer_entropy">prefer_entropy</option>
        </select>
      </Field>
      <SwitchRow label="HTTPMask" checked={s.httpmask} disabled={force} sub={t(force ? "inbounds.sudoku.maskOff" : "inbounds.sudoku.maskHint")} onChange={(httpmask) => onChange({ ...s, httpmask })} />
    </>
  );
}

function SnellFields({ value: s, onChange }: { value: Schemas["SnellTuning"]; onChange: (value: Schemas["SnellTuning"]) => void }) {
  const v6 = s.version === 6;
  return (
    <>
      <Field label={t("inbounds.snell.version")} htmlFor="sn-version" hint={t("inbounds.snell.shared")}>
        <select id="sn-version" className="input" value={s.version} onChange={(e) => {
          const version = Number(e.target.value);
          onChange({ version, mode: version === 6 ? "default" : "", udp: version >= 3 && s.udp, userkey: "" });
        }}>
          {[1, 2, 3, 4, 5, 6].map((n) => <option key={n} value={n}>Snell v{n}</option>)}
        </select>
      </Field>
      {v6 && <>
        <Field label={t("inbounds.snell.mode")}>
          <Segmented label={t("inbounds.snell.mode")} value={s.mode} options={[
            { value: "default", label: "default" }, { value: "unshaped", label: "unshaped" },
          ]} onChange={(mode) => onChange({ ...s, mode })} />
        </Field>
        <Field label={t("inbounds.snell.id")} htmlFor="sn-id" hint={t("inbounds.snell.idHint")}>
          <input className="input mono" id="sn-id" value={s.userkey} autoComplete="off" maxLength={255} spellCheck={false} onChange={(e) => onChange({ ...s, userkey: e.target.value })} />
        </Field>
      </>}
      {s.version >= 3 && <SwitchRow label={t("inbounds.snell.udp")} sub={t("inbounds.snell.udpHint")} checked={s.udp} onChange={(udp) => onChange({ ...s, udp })} />}
    </>
  );
}
