import { cn } from "cn";
import type { ReactNode } from "react";

import type { components } from "@/api/esquema";

import type { BuscaDeProcessos } from "../busca";
import { rotuloDoTipo } from "../formatacao";
import type { TipoDeMovimentacao } from "../tipos";
import { Barras, GraficoDeArea, GraficoDePizza } from "./graficos";

type Painel = components["schemas"]["PainelProcessos"];

const TIPOS = new Set([
  "decisao",
  "despacho",
  "sentenca",
  "acordao",
  "audiencia_marcada",
  "intimacao",
  "juntada",
  "outro",
]);

interface Aviso {
  n: number;
  label: string;
  ir: Partial<BuscaDeProcessos>;
}

function avisos(painel: Painel): Aviso[] {
  const itens: Aviso[] = [
    { n: painel.prazos.vencidos, label: "prazos já vencidos", ir: { prazo: "com" } },
    { n: painel.prazos.vencemHoje, label: "vencendo hoje", ir: { prazo: "com" } },
    { n: painel.prazos.vencemEm3, label: "vencendo em até 3 dias", ir: { prazo: "com" } },
    { n: painel.leitura.naoLidas, label: "ainda não analisadas", ir: { leitura: "naoLidas" } },
    { n: painel.leitura.aConferir, label: "a conferir no tribunal", ir: { leitura: "naoLidas" } },
  ];
  return itens.filter((a) => a.n > 0);
}

export function Atencao({
  painel,
  aoAbrir,
}: {
  painel: Painel;
  aoAbrir: (f: Partial<BuscaDeProcessos>) => void;
}) {
  const itens = avisos(painel);
  if (itens.length === 0) return null;
  return (
    <section className="min-w-0 flex-1 rounded-lg border border-l-2 border-l-destructive bg-card px-3 py-2.5">
      <p className="mb-1 text-sm font-semibold">Precisa de atenção</p>
      <div className="flex flex-wrap gap-x-5 gap-y-1">
        {itens.map((a) => (
          <button
            key={a.label}
            type="button"
            className="flex items-center gap-2"
            onClick={() => aoAbrir(a.ir)}
          >
            <span className="text-lg font-semibold text-destructive tabular-nums">{a.n}</span>
            <span className="text-xs text-muted-foreground">{a.label}</span>
          </button>
        ))}
      </div>
    </section>
  );
}

export function Medidor({ analisadas, pendentes }: { analisadas: number; pendentes: number }) {
  const total = analisadas + pendentes;
  const pct = total === 0 ? 100 : Math.round((analisadas / total) * 100);
  return (
    <div className="rounded-lg border bg-card px-3 py-2.5 lg:w-72 lg:shrink-0">
      <p className="flex items-baseline justify-between gap-2">
        <span className="text-sm font-semibold">{pct}% analisadas</span>
        <span className="text-xs text-muted-foreground">
          {analisadas} analisadas · {pendentes} pendentes
        </span>
      </p>
      <div className="mt-2.5 h-2 rounded-full bg-muted">
        <div className="h-2 rounded-full bg-primary" style={{ width: `${pct}%` }} />
      </div>
    </div>
  );
}

export function Graficos({ painel }: { painel: Painel }) {
  const centro = painel.porDia.reduce((s, d) => s + d.total, 0);
  return (
    <div className="grid gap-3 lg:grid-cols-[1fr_16rem]">
      <Cartao titulo="Movimentações por dia" legenda="quanto trabalho chegou a cada dia do período">
        <GraficoDeArea pontos={painel.porDia} />
      </Cartao>
      <Cartao titulo="Por tribunal" legenda="lido do número do processo">
        <GraficoDePizza fatias={painel.porTribunal} centro={centro} />
      </Cartao>
    </div>
  );
}

export function Recortes({ painel }: { painel: Painel }) {
  return (
    <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
      <Cartao titulo="Por advogado" legenda="de qual caixa de e-mail veio">
        <p className="py-6 text-center text-xs text-muted-foreground">ainda não disponível</p>
      </Cartao>
      <Cartao titulo="Por tipo de movimento" legenda="o que os tribunais mandaram">
        <Barras
          itens={painel.porTipo.map((t) => ({ nome: nomeDoTipo(t.tipo), total: t.total }))}
          vazio="Nada no período."
        />
      </Cartao>
      <Cartao titulo="O que já andou" legenda="depois que alguém olhou">
        <Andou painel={painel} />
      </Cartao>
    </div>
  );
}

function Andou({ painel }: { painel: Painel }) {
  return (
    <div className="grid grid-cols-2 gap-2">
      <Mini rotulo="Analisadas" valor={String(painel.leitura.analisadas)} />
      <Mini rotulo="Em produção" valor={String(painel.processos.emProducao)} />
      <Mini rotulo="Protocoladas" valor={String(painel.processos.protocoladas)} />
      <Mini rotulo="Prazos abertos" valor={String(painel.prazos.abertos)} />
    </div>
  );
}

function Mini({ rotulo, valor }: { rotulo: string; valor: string }) {
  const numero = Number(valor);
  return (
    <div role="group" aria-label={rotulo} className="rounded-md bg-muted/45 px-2.5 py-1.5">
      <p className="text-xs text-muted-foreground">{rotulo}</p>
      <p
        className={cn(
          "text-lg font-semibold tabular-nums",
          numero > 0 ? "text-foreground" : "text-muted-foreground",
        )}
      >
        {valor}
      </p>
    </div>
  );
}

function nomeDoTipo(tipo: string): string {
  if (tipo === "") return "A conferir";
  if (TIPOS.has(tipo)) return rotuloDoTipo(tipo as TipoDeMovimentacao);
  return tipo;
}

function Cartao({
  titulo,
  legenda,
  children,
}: {
  titulo: string;
  legenda: string;
  children: ReactNode;
}) {
  return (
    <section className="rounded-lg border bg-card p-3">
      <p className="text-sm font-semibold">{titulo}</p>
      <p className="mb-2 text-xs text-muted-foreground">{legenda}</p>
      {children}
    </section>
  );
}
