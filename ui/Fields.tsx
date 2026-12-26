import { useEffect, useState } from "react";
import { Input, Label, Switch, TextField } from "@heroui/react";
import QRCode from "qrcode";

export function Field({ label, value, onChange, onDone, help, placeholder, testId }: { label: string; value: string; onChange: (v: string) => void; onDone?: () => void; help?: string; placeholder?: string; testId?: string }) {
  return (
    <TextField value={value} onChange={onChange} onBlur={onDone}>
      <Label>{label}</Label>
      <Input fullWidth placeholder={placeholder} autoComplete="off" spellCheck={false} data-testid={testId} onKeyDown={(e) => { if (e.key === "Enter") onDone?.(); }} />
      {help ? <p className="text-[13px] text-[var(--muted)]">{help}</p> : null}
    </TextField>
  );
}

export function Toggle({ label, help, on, onChange, testId }: { label: string; help?: string; on: boolean; onChange: (v: boolean) => void; testId?: string }) {
  return (
    <div className="flex flex-col gap-1" data-testid={testId}>
      <Switch isSelected={on} onChange={onChange} className="w-full">
        <Switch.Content className="flex min-h-11 w-full flex-row items-center gap-3">
          <Switch.Control><Switch.Thumb /></Switch.Control>
          <span className="min-w-0 flex-1 text-[15px] font-medium">{label}</span>
        </Switch.Content>
      </Switch>
      {help ? <p className="text-[13px] text-[var(--muted)]">{help}</p> : null}
    </div>
  );
}

/** A code for the camera of a phone. */
export function Code({ text, label }: { text: string; label: string }) {
  const [svg, setSvg] = useState("");
  useEffect(() => {
    QRCode.toDataURL(text, { margin: 2, width: 720, errorCorrectionLevel: "L" }).then(setSvg, () => setSvg(""));
  }, [text]);
  return svg ? <img src={svg} alt={label} className="aspect-square w-full max-w-72 rounded-xl bg-white" /> : <div className="aspect-square w-full max-w-72 rounded-xl bg-[var(--surface-tertiary)]" />;
}
