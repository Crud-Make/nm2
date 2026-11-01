import type { ReactNode } from "react";

import { Label } from "@/ui/label";

export const SELETOR =
  "h-10 w-full rounded-lg border border-input bg-card px-3 text-sm aria-invalid:border-destructive";

export const TEXTO =
  "min-h-[70px] w-full rounded-lg border border-input bg-card px-3 py-2 text-sm placeholder:text-muted-foreground aria-invalid:border-destructive";

export function Campo(p: { id: string; rotulo: string; erro?: string; children: ReactNode }) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor={p.id} className="text-xs text-muted-foreground">
        {p.rotulo}
      </Label>
      {p.children}
      {p.erro !== undefined && <p className="text-xs text-destructive">{p.erro}</p>}
    </div>
  );
}
