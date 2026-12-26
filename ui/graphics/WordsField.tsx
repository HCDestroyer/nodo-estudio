import { useState } from "react";
import { Label, TextArea, TextField } from "@heroui/react";

export const pagesOf = (text: string) => text.split(/\n\s*\n/).map((p) => p.trim()).filter(Boolean);

/** A text made of pages, with an empty line between one and the next. */
export function WordsField({ pages, onChange }: { pages: string[]; onChange: (p: string[]) => void }) {
  const [text, setText] = useState(pages.join("\n\n"));
  return (
    <TextField value={text} onChange={(v) => { setText(v); onChange(pagesOf(v)); }}>
      <Label>Texto</Label>
      <TextArea fullWidth rows={10} placeholder={"Primera estrofa\nen dos líneas\n\nSegunda estrofa"} spellCheck={false} data-testid="words" />
      <p className="text-[13px] text-[var(--muted)]">Deja una línea vacía entre una página y otra. {pages.length === 1 ? "1 página." : `${pages.length} páginas.`} Se pasan desde En vivo o el teléfono.</p>
    </TextField>
  );
}
