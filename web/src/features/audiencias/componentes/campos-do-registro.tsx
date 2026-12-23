import type { ReactNode } from "react";

import { Button } from "@/ui/button";
import { Label } from "@/ui/label";

// peças comuns dos cards Acordo e Pós-audiência (AcordoConciliacaoCard e PosAudienciaCard do NM ONE)
export const SELETOR = "h-8 w-full rounded-md border border-input bg-card px-2.5 text-sm";
const AREA =
  "w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none";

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

export function CampoTexto(p: {
  id: string;
  rotulo: string;
  valor: string | null;
  altura: string;
  placeholder?: string;
}) {
  return (
    <Campo id={p.id} rotulo={p.rotulo}>
      <textarea
        id={p.id}
        name={p.id}
        defaultValue={p.valor ?? ""}
        placeholder={p.placeholder}
        className={`${AREA} ${p.altura}`}
      />
    </Campo>
  );
}

export function CampoSimNao(p: {
  id: string;
  rotulo: string;
  valor: boolean | null;
  sim: string;
  nao: string;
  className?: string;
}) {
  const inicial = p.valor === null ? "" : p.valor ? "sim" : "nao";
  return (
    <Campo id={p.id} rotulo={p.rotulo}>
      <select id={p.id} name={p.id} defaultValue={inicial} className={p.className ?? SELETOR}>
        <option value="">Não informado</option>
        <option value="sim">{p.sim}</option>
        <option value="nao">{p.nao}</option>
      </select>
    </Campo>
  );
}

// leitura do formulário: vazio vira null, como no NM ONE (`trim() || null`)
export function lerTexto(dados: FormData, nome: string): string | null {
  const v = dados.get(nome);
  return typeof v === "string" && v.trim() !== "" ? v.trim() : null;
}

export function lerSimNao(dados: FormData, nome: string): boolean | null {
  const v = dados.get(nome);
  return v === "sim" ? true : v === "nao" ? false : null;
}

export function lerNumero(dados: FormData, nome: string): number | null {
  const v = lerTexto(dados, nome);
  return v === null ? null : Number(v);
}

export function Rodape(p: {
  pendente: boolean;
  sucesso?: string;
  erro?: string;
  children?: ReactNode;
}) {
  return (
    <div className="flex flex-wrap items-center gap-2">
      <Button type="submit" className="h-8 px-3" disabled={p.pendente}>
        {p.pendente ? "Salvando..." : "Salvar"}
      </Button>
      {p.children}
      {p.erro !== undefined ? (
        <p role="alert" className="text-xs text-destructive">
          {p.erro}
        </p>
      ) : (
        p.sucesso !== undefined && (
          <p role="status" className="text-xs text-texto-2">
            {p.sucesso}
          </p>
        )
      )}
    </div>
  );
}
