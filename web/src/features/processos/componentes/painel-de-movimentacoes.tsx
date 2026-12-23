import { cn } from "cn";

import type { components } from "@/api/esquema";
import { EstadoErro, Esqueleto } from "@/ui/estado";

import { usePainel } from "../api/processos";
import type { BuscaDeProcessos, Periodo } from "../busca";
import { Atencao, Graficos, Medidor, Recortes } from "./painel-apoio";

type Painel = components["schemas"]["PainelProcessos"];

const PERIODOS: { chave: Periodo; nome: string }[] = [
  { chave: "hoje", nome: "Hoje" },
  { chave: "7", nome: "7 dias" },
  { chave: "30", nome: "30 dias" },
  { chave: "tudo", nome: "Tudo" },
];

export function PainelDeMovimentacoes(p: {
  periodo: Periodo;
  aoNavegar: (mudanca: Partial<BuscaDeProcessos>) => void;
}) {
  const consulta = usePainel(p.periodo);
  if (consulta.isPending) return <EsqueletoDoPainel />;
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar o painel. Tente de novo."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  return <Corpo painel={consulta.data} periodo={p.periodo} aoNavegar={p.aoNavegar} />;
}

function Corpo(p: {
  painel: Painel;
  periodo: Periodo;
  aoNavegar: (m: Partial<BuscaDeProcessos>) => void;
}) {
  const ir = (filtro: Partial<BuscaDeProcessos>) =>
    p.aoNavegar({
      area: "movimentacoes",
      leitura: undefined,
      prazo: undefined,
      movimentacao: undefined,
      ...filtro,
    });
  return (
    <div className="space-y-3">
      <Seletor periodo={p.periodo} aoEscolher={(periodo) => p.aoNavegar({ periodo })} />
      <Indicadores painel={p.painel} ir={ir} />
      <div className="flex flex-col gap-3 lg:flex-row">
        <Atencao painel={p.painel} aoAbrir={ir} />
        <Medidor analisadas={p.painel.leitura.analisadas} pendentes={p.painel.leitura.naoLidas} />
      </div>
      <Graficos painel={p.painel} />
      <Recortes painel={p.painel} />
    </div>
  );
}

function Indicadores(p: { painel: Painel; ir: (f: Partial<BuscaDeProcessos>) => void }) {
  const { chegaram, leitura, prazos } = p.painel;
  return (
    <div className="grid gap-3 sm:grid-cols-3 xl:grid-cols-5">
      <Indicador
        titulo="Chegaram hoje"
        valor={chegaram.hoje}
        tom="text-primary"
        aoClicar={() => p.ir({})}
      />
      <Indicador titulo="Últimos 7 dias" valor={chegaram.seteDias} tom="text-primary" />
      <Indicador
        titulo="Esperando alguém"
        valor={leitura.naoLidas}
        tom="text-foreground"
        aoClicar={() => p.ir({ leitura: "naoLidas" })}
      />
      <Indicador
        titulo="A conferir"
        valor={leitura.aConferir}
        tom="text-foreground"
        detalhe="o aviso não diz o que mudou"
        aoClicar={() => p.ir({ leitura: "naoLidas" })}
      />
      <Indicador
        titulo="Prazos vencidos"
        valor={prazos.vencidos}
        tom="text-destructive"
        aoClicar={() => p.ir({ prazo: "com" })}
      />
    </div>
  );
}

function Seletor({ periodo, aoEscolher }: { periodo: Periodo; aoEscolher: (p: Periodo) => void }) {
  return (
    <div className="inline-flex items-center gap-0.5 rounded-lg border bg-muted/60 p-0.5">
      {PERIODOS.map((item) => (
        <button
          key={item.chave}
          type="button"
          aria-pressed={periodo === item.chave}
          onClick={() => aoEscolher(item.chave)}
          className={cn(
            "h-7 rounded-md px-3 text-xs font-medium",
            periodo === item.chave
              ? "bg-card shadow-sm ring-1 ring-border"
              : "text-muted-foreground",
          )}
        >
          {item.nome}
        </button>
      ))}
    </div>
  );
}

function Indicador(p: {
  titulo: string;
  valor: number;
  tom: string;
  detalhe?: string;
  aoClicar?: () => void;
}) {
  const miolo = (
    <>
      <span className="text-xs text-muted-foreground">{p.titulo}</span>
      <span
        className={cn(
          "text-2xl leading-8 font-semibold tabular-nums",
          p.valor > 0 ? p.tom : "text-muted-foreground/60",
        )}
      >
        {p.valor}
      </span>
      {p.detalhe !== undefined && (
        <span className="truncate text-xs text-muted-foreground">{p.detalhe}</span>
      )}
    </>
  );
  const classe = "flex min-w-0 flex-col items-start gap-0.5 rounded-lg border bg-card p-3 text-left";
  if (p.aoClicar === undefined) return <div className={classe}>{miolo}</div>;
  return (
    <button type="button" className={cn(classe, "hover:bg-muted/40")} onClick={p.aoClicar}>
      {miolo}
    </button>
  );
}

function EsqueletoDoPainel() {
  return (
    <div className="grid gap-3 sm:grid-cols-3 xl:grid-cols-5" aria-busy="true">
      {Array.from({ length: 5 }, (_, i) => (
        <Esqueleto key={i} className="h-20" />
      ))}
    </div>
  );
}
