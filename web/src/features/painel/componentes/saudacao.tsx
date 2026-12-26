import { useEffect, useState, type ReactNode } from "react";

import { Button } from "@/ui/button";

import type { Periodo } from "../api/painel";
import { dataDaSaudacao } from "../formatacao";
import "./saudacao.css";

const OPCOES: { valor: Periodo; rotulo: string }[] = [
  { valor: "mensal", rotulo: "Mês" },
  { valor: "semanal", rotulo: "Semana" },
];

export function SeletorDePeriodo({
  periodo,
  aoTrocar,
}: {
  periodo: Periodo;
  aoTrocar: (periodo: Periodo) => void;
}) {
  return (
    <div
      role="group"
      aria-label="Período"
      className="inline-flex rounded-lg border bg-muted/40 p-0.5"
    >
      {OPCOES.map((opcao) => (
        <Button
          key={opcao.valor}
          variante={opcao.valor === periodo ? "contorno" : "fantasma"}
          className="h-7 px-3 text-xs"
          aria-pressed={opcao.valor === periodo}
          onClick={() => aoTrocar(opcao.valor)}
        >
          {opcao.rotulo}
        </Button>
      ))}
    </div>
  );
}

function useFrase(frases: readonly string[]): string | undefined {
  const chave = frases.join("\u0000");
  const [guardado, setGuardado] = useState({ chave, indice: 0 });
  const indice = guardado.chave === chave ? guardado.indice : 0;
  useEffect(() => {
    if (frases.length < 2) return;
    if (window.matchMedia?.("(prefers-reduced-motion: reduce)")?.matches === true) return;
    const timer = setInterval(() => {
      setGuardado((atual) => {
        const base = atual.chave === chave ? atual.indice : 0;
        return { chave, indice: (base + 1) % frases.length };
      });
    }, 6000);
    return () => clearInterval(timer);
  }, [chave, frases]);
  return frases[indice];
}

function LinhaDoDia(p: { hoje: string; selo?: ReactNode; frase?: string }) {
  return (
    <p className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
      <span>{dataDaSaudacao(p.hoje)}</span>
      {p.selo}
      {p.frase !== undefined && (
        <>
          <span aria-hidden className="text-border">
            ·
          </span>
          <span className="text-foreground/80">{p.frase}</span>
        </>
      )}
    </p>
  );
}

export function SaudacaoDoPainel({
  saudacao,
  hoje,
  selo,
  children,
}: {
  saudacao: { cumprimento: string; primeiroNome: string | null; frases: readonly string[] };
  hoje: string;
  selo?: ReactNode;
  children?: ReactNode;
}) {
  const frase = useFrase(saudacao.frases);
  return (
    <div className="flex min-w-0 flex-1 flex-wrap items-center justify-between gap-3">
      <div>
        <h1 className="text-xl leading-tight font-light tracking-tight text-foreground">
          {saudacao.cumprimento}
          {saudacao.primeiroNome !== null && (
            <>
              {", "}
              <span className="nome-animado font-semibold">{saudacao.primeiroNome}</span>
            </>
          )}
        </h1>
        <LinhaDoDia hoje={hoje} selo={selo} frase={frase} />
      </div>
      {children}
    </div>
  );
}
