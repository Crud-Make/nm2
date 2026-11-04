import type { ReactNode } from "react";

import { Label } from "@/ui/label";

// peças comuns dos cards Acordo e Pós-audiência (AcordoConciliacaoCard e PosAudienciaCard do NM ONE)
export const SELETOR = "h-10 w-full rounded-lg border border-input bg-card px-3 text-sm";
export const AREA =
  "w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none";

export type SimNao = "" | "sim" | "nao";

export function paraSimNao(v: boolean | undefined): SimNao {
  if (v === undefined) return "";
  return v ? "sim" : "nao";
}

export function deSimNao(v: SimNao): boolean | undefined {
  return v === "" ? undefined : v === "sim";
}

export function Campo(p: { id: string; rotulo: string; children: ReactNode }) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor={p.id} className="text-xs text-muted-foreground">
        {p.rotulo}
      </Label>
      {p.children}
    </div>
  );
}

export function SeletorSimNao(p: {
  id: string;
  valor: SimNao;
  aoMudar: (v: SimNao) => void;
  sim: string;
  nao: string;
  className?: string;
}) {
  return (
    <select
      id={p.id}
      value={p.valor}
      onChange={(e) =>
        p.aoMudar(e.target.value === "sim" || e.target.value === "nao" ? e.target.value : "")
      }
      className={p.className ?? SELETOR}
    >
      <option value="">Não informado</option>
      <option value="sim">{p.sim}</option>
      <option value="nao">{p.nao}</option>
    </select>
  );
}

export function Aviso({ sucesso, erro }: { sucesso?: string; erro?: string }) {
  if (erro !== undefined) {
    return (
      <p role="alert" className="text-xs text-destructive">
        {erro}
      </p>
    );
  }
  if (sucesso === undefined) return null;
  return (
    <p role="status" className="text-xs text-texto-2">
      {sucesso}
    </p>
  );
}
