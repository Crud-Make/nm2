import type { ReactNode } from "react";

import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { centavosDe, dinheiro } from "../formatacao";

export const SELETOR =
  "h-8 w-full rounded-md border border-input bg-card px-2.5 text-[13px] aria-invalid:border-destructive";

export const TEXTO =
  "min-h-[70px] w-full rounded-lg border border-input bg-card px-3 py-2 text-sm placeholder:text-muted-foreground";

export function Campo(p: { id: string; rotulo: string; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-1">
      <Label htmlFor={p.id} className="text-xs text-muted-foreground">
        {p.rotulo}
      </Label>
      {p.children}
    </div>
  );
}

export function CampoTexto(p: {
  id: string;
  rotulo: string;
  valor: string;
  aoMudar: (valor: string) => void;
  placeholder?: string;
  mono?: boolean;
}) {
  return (
    <Campo id={p.id} rotulo={p.rotulo}>
      <Input
        id={p.id}
        value={p.valor}
        placeholder={p.placeholder}
        className={p.mono ? "font-mono" : undefined}
        onChange={(evento) => p.aoMudar(evento.target.value)}
      />
    </Campo>
  );
}

export function CampoData(p: {
  id: string;
  rotulo: string;
  valor: string;
  aoMudar: (valor: string) => void;
}) {
  return (
    <Campo id={p.id} rotulo={p.rotulo}>
      <Input
        id={p.id}
        type="date"
        value={p.valor}
        onChange={(evento) => p.aoMudar(evento.target.value)}
      />
    </Campo>
  );
}

export function CampoDinheiro(p: {
  id: string;
  rotulo: string;
  centavos: number;
  aoMudar: (centavos: number) => void;
}) {
  return (
    <Campo id={p.id} rotulo={p.rotulo}>
      <Input
        id={p.id}
        inputMode="numeric"
        value={p.centavos === 0 ? "" : dinheiro(p.centavos)}
        placeholder="R$ 0,00"
        onChange={(evento) => p.aoMudar(centavosDe(evento.target.value))}
      />
    </Campo>
  );
}
