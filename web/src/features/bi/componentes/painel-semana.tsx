import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useLeitura, useRelatorio, useSemanas } from "../api/semana";
import { diaMes, segundaDaSemana } from "../semana";
import { Fatos, Movimento, PrecisaDeAlguem } from "./blocos";

export interface Navegacao {
  aoAbrirConversa: (conversaId: string) => void;
  aoAbrirCaixa: () => void;
}

function opcoesDe(semanas: string[], atual: string): string[] {
  return semanas.includes(atual) ? semanas : [atual, ...semanas];
}

function Leitura({ leitura }: { leitura: ReturnType<typeof useLeitura> }) {
  if (leitura.isError)
    return (
      <p role="alert" className="text-sm text-destructive">
        Não foi possível ler a semana. Tente de novo.
      </p>
    );
  const r = leitura.data;
  if (!r) return null;
  if (!r.leitura)
    return (
      <p role="alert" className="text-sm text-destructive">
        {r.erroLeitura ?? "A leitura desta semana não veio. Tente de novo."}
      </p>
    );
  return (
    <section className="space-y-2 rounded-lg border bg-card p-4">
      <p className="text-sm font-medium">{r.leitura.titulo}</p>
      <p className="text-sm leading-relaxed">{r.leitura.leitura}</p>
      {r.leitura.destaque && <p className="pt-1 text-sm text-atencao">{r.leitura.destaque}</p>}
    </section>
  );
}

function Seletor(p: { semana: string; atual: string; aoTrocar: (s: string) => void }) {
  const semanas = useSemanas();
  const opcoes = opcoesDe(
    (semanas.data ?? []).map((s) => s.semana),
    p.atual,
  );
  return (
    <select
      aria-label="Semana"
      value={p.semana}
      onChange={(e) => p.aoTrocar(e.target.value)}
      className="h-9 w-[210px] rounded-md border border-input bg-card px-2 text-sm"
    >
      {opcoes.map((s) => (
        <option key={s} value={s}>
          Semana de {diaMes(s)}
          {s === p.atual && " (atual)"}
        </option>
      ))}
    </select>
  );
}

function Numeros({ rel, nav }: { rel: ReturnType<typeof useRelatorio>; nav: Navegacao }) {
  if (rel.isPending)
    return (
      <Carregando rotulo="Carregando a semana">
        <Esqueleto className="h-64 w-full" />
      </Carregando>
    );
  if (rel.isError)
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os números da semana."
        aoTentar={() => void rel.refetch()}
      />
    );
  return (
    <>
      <Movimento rel={rel.data} />
      <PrecisaDeAlguem rel={rel.data} aoAbrir={nav.aoAbrirConversa} />
      <Fatos rel={rel.data} aoAbrirCaixa={nav.aoAbrirCaixa} />
    </>
  );
}

export function PainelSemana(nav: Navegacao) {
  const [atual] = useState(() => segundaDaSemana(new Date()));
  const [semana, setSemana] = useState(atual);
  const rel = useRelatorio(semana);
  const leitura = useLeitura();
  const trocar = (s: string) => {
    setSemana(s);
    leitura.reset(); // a leitura falava dos números da outra semana
  };
  return (
    <div className="min-w-0 space-y-4">
      <div className="flex flex-wrap items-center gap-2">
        <Seletor semana={semana} atual={atual} aoTrocar={trocar} />
        <Button
          className="h-9"
          disabled={leitura.isPending || !rel.data}
          onClick={() => leitura.mutate(semana)}
        >
          {leitura.isPending ? "Lendo a semana…" : "Ler a semana"}
        </Button>
      </div>
      <Leitura leitura={leitura} />
      <Numeros rel={rel} nav={nav} />
    </div>
  );
}
