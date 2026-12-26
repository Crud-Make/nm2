import type { ReactNode } from "react";

import { Label } from "@/ui/label";

import type { Campo as CampoDoEnvio } from "./envio-da-audiencia";

// peças do formulário de Nova audiência (spec 080, item 5)
export const SELETOR =
  "h-8 w-full rounded-md border border-input bg-card px-2.5 text-sm aria-invalid:border-destructive";

export type ErroDe = (campo: CampoDoEnvio) => string | undefined;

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

export function Opcoes({ opcoes }: { opcoes: [string, string][] }) {
  return (
    <>
      <option value="">Selecionar...</option>
      {opcoes.map(([valor, rotulo]) => (
        <option key={valor} value={valor}>
          {rotulo}
        </option>
      ))}
    </>
  );
}

export function Secao(p: { titulo: string; children: ReactNode }) {
  return (
    <fieldset className="space-y-3 rounded-lg border border-(--agenda-linha) p-4">
      <legend className="px-1 text-xs font-semibold tracking-wide text-(--agenda-azul) uppercase">
        {p.titulo}
      </legend>
      {p.children}
    </fieldset>
  );
}
