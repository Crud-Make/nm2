import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";

import { formatarPorcentagem } from "../../metas";
import { ErroPerto } from "../erro-perto";

export const CAMPO = "h-8 rounded-md border border-input bg-card px-2 text-[13px]";
export const BOTAO_PEQUENO = "h-8 px-3 text-xs";

// barra fina na cor da meta (ou o acento); o número fica ao lado, à direita
export function BarraDeProgresso(p: { progresso: number; cor?: string; rotulo: string }) {
  const largura = `${Math.round(p.progresso * 100)}%`;
  return (
    <div className="flex items-center gap-2">
      <div
        role="progressbar"
        aria-label={p.rotulo}
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={Math.round(p.progresso * 100)}
        className="h-1.5 flex-1 overflow-hidden rounded-full bg-muted"
      >
        <div
          className="h-full bg-canal-acento"
          style={{ width: largura, ...(p.cor === undefined ? {} : { backgroundColor: p.cor }) }}
        />
      </div>
      <span className="w-10 text-right text-xs text-texto-2 tabular-nums">
        {formatarPorcentagem(p.progresso)}
      </span>
    </div>
  );
}

export function nomesDos(donos: readonly { nome: string }[]): string {
  return donos.length === 0 ? "Sem dono" : donos.map((d) => d.nome).join(", ");
}

// apagar com histórico pede um segundo clique
export function ApagarComConfirmacao(p: {
  rotulo: string;
  confirmar: string;
  pendente: boolean;
  aoApagar: () => void;
}) {
  const [certeza, setCerteza] = useState(false);
  if (!certeza) {
    return (
      <Button variante="fantasma" className={BOTAO_PEQUENO} onClick={() => setCerteza(true)}>
        {p.rotulo}
      </Button>
    );
  }
  return (
    <span className="flex items-center gap-1">
      <Button
        variante="contorno"
        className={`${BOTAO_PEQUENO} text-destructive`}
        disabled={p.pendente}
        onClick={p.aoApagar}
      >
        {p.confirmar}
      </Button>
      <Button variante="fantasma" className={BOTAO_PEQUENO} onClick={() => setCerteza(false)}>
        Manter
      </Button>
    </span>
  );
}
// rótulo em cima, o erro do 422 embaixo do campo
export function Campo(p: { rotulo: string; erro: string | undefined; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-1">
      <span className="text-xs text-texto-2">{p.rotulo}</span>
      {p.children}
      <ErroPerto texto={p.erro} />
    </div>
  );
}

// gravar e cancelar no pé de cada formulário de metas
export function BotoesDoFormulario(p: {
  rotulo: string;
  desligado: boolean;
  aoCancelar: () => void;
}) {
  return (
    <div className="flex gap-2">
      <Button type="submit" className={BOTAO_PEQUENO} disabled={p.desligado}>
        {p.rotulo}
      </Button>
      <Button variante="fantasma" className={BOTAO_PEQUENO} onClick={p.aoCancelar}>
        Cancelar
      </Button>
    </div>
  );
}
