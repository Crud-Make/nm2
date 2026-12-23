import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  ErroDaLegislacao,
  type NormaLegislacao,
  useNormas,
  usePerguntarLegislacao,
} from "../api/legislacao";
import { RespostaDaLegislacao } from "./resposta-da-legislacao";

const EXEMPLOS = [
  "Qual artigo trata da responsabilidade civil por dano?",
  "Requisitos para salário-maternidade da segurada especial rural",
  "Prazo para contestação no processo civil",
  "O que caracteriza justa causa na demissão?",
];
const TODAS = "todas";

export function AbaFundamentacao() {
  const normas = useNormas();
  if (normas.isPending)
    return (
      <Carregando rotulo="Carregando a legislação">
        <Esqueleto className="h-40" />
      </Carregando>
    );
  if (normas.isError)
    return (
      <EstadoErro
        mensagem="Não foi possível carregar a legislação."
        aoTentar={() => void normas.refetch()}
      />
    );
  const carregadas = normas.data.filter((n) => n.carregadaEm !== undefined);
  if (carregadas.length === 0)
    return (
      <div className="rounded-lg border">
        <EstadoVazio titulo="A legislação ainda não foi carregada">
          Assim que as normas forem carregadas, a consulta fica disponível aqui.
        </EstadoVazio>
      </div>
    );
  return <Consulta normas={carregadas} />;
}

function useConsulta() {
  const perguntar = usePerguntarLegislacao();
  const [pergunta, setPergunta] = useState("");
  const [norma, setNorma] = useState(TODAS);
  const [aviso, setAviso] = useState<string | null>(null);
  const buscar = (texto?: string) => {
    const q = (texto ?? pergunta).trim();
    if (q.length < 4) return setAviso("Escreva a pergunta com um pouco mais de detalhe.");
    if (texto !== undefined) setPergunta(texto);
    setAviso(null);
    perguntar.mutate(
      { pergunta: q, ...(norma !== TODAS && { norma }) },
      {
        onError: (e) =>
          setAviso(e instanceof ErroDaLegislacao ? e.message : "Não foi possível consultar."),
      },
    );
  };
  return { perguntar, pergunta, setPergunta, norma, setNorma, aviso, buscar };
}

type Estado = ReturnType<typeof useConsulta>;

function Consulta({ normas }: { normas: NormaLegislacao[] }) {
  const c = useConsulta();
  const total = normas.reduce((s, n) => s + n.artigos, 0);
  return (
    <div className="space-y-4">
      <section className="space-y-3 rounded-lg border p-4">
        <div>
          <p className="text-sm font-medium">Pergunte à legislação</p>
          <p className="text-xs text-muted-foreground">
            A busca acontece no texto legal, e a resposta cita o artigo de onde saiu. Hoje são{" "}
            <span className="text-foreground tabular-nums">{total.toLocaleString("pt-BR")}</span>{" "}
            artigos de {normas.length} normas.
          </p>
        </div>
        <Formulario c={c} normas={normas} />
        {c.aviso !== null && (
          <p role="alert" className="text-sm text-destructive">
            {c.aviso}
          </p>
        )}
        {c.perguntar.data === undefined && !c.perguntar.isPending && (
          <Exemplos aoEscolher={c.buscar} />
        )}
      </section>
      {c.perguntar.data !== undefined && <RespostaDaLegislacao r={c.perguntar.data} />}
      <Cobertura normas={normas} />
    </div>
  );
}

function Formulario({ c, normas }: { c: Estado; normas: NormaLegislacao[] }) {
  return (
    <>
      <textarea
        aria-label="Pergunta à legislação"
        value={c.pergunta}
        onChange={(e) => c.setPergunta(e.target.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) c.buscar();
        }}
        placeholder="Ex.: qual artigo fala sobre responsabilidade civil?"
        className="min-h-[70px] w-full resize-none rounded-md border bg-background px-3 py-2 text-sm"
      />
      <div className="flex flex-wrap items-center gap-2">
        <select
          aria-label="Norma"
          value={c.norma}
          onChange={(e) => c.setNorma(e.target.value)}
          className="h-8 rounded-md border bg-background px-2 text-sm"
        >
          <option value={TODAS}>Todas as normas</option>
          {normas.map((n) => (
            <option key={n.id} value={n.apelido}>
              {n.apelido}
            </option>
          ))}
        </select>
        <Button className="h-8" disabled={c.perguntar.isPending} onClick={() => c.buscar()}>
          {c.perguntar.isPending ? "Consultando…" : "Consultar"}
        </Button>
        <span className="ml-auto text-[11px] text-muted-foreground">Ctrl + Enter</span>
      </div>
    </>
  );
}

function Exemplos({ aoEscolher }: { aoEscolher: (texto: string) => void }) {
  return (
    <div className="flex flex-wrap gap-2 pt-1">
      {EXEMPLOS.map((ex) => (
        <button
          key={ex}
          type="button"
          onClick={() => aoEscolher(ex)}
          className="rounded-md bg-muted/40 px-3 py-1.5 text-[11px] text-muted-foreground hover:bg-muted hover:text-foreground"
        >
          {ex}
        </button>
      ))}
    </div>
  );
}

function Cobertura({ normas }: { normas: NormaLegislacao[] }) {
  return (
    <ul aria-label="Normas carregadas" className="flex flex-wrap gap-1.5">
      {normas.map((n) => (
        <li
          key={n.id}
          title={
            n.carregadaEm && `Carregada em ${new Date(n.carregadaEm).toLocaleDateString("pt-BR")}`
          }
          className="flex gap-1.5 rounded border px-2 py-0.5 text-[10px]"
        >
          {n.apelido}
          <span className="text-muted-foreground tabular-nums">{n.artigos}</span>
        </li>
      ))}
    </ul>
  );
}
