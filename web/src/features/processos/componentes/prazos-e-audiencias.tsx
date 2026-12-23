import { cn } from "cn";

import type { components } from "@/api/esquema";
import { Button } from "@/ui/button";
import { EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { usePainel, usePrazosEmAberto } from "../api/processos";
import { useCumprirPrazo } from "../api/linha-do-tempo";
import type { BuscaDeProcessos } from "../busca";
import { dataBr, formatarCnj, rotuloDoTipo } from "../formatacao";
import type { TipoDeMovimentacao } from "../tipos";

type Prazo = components["schemas"]["PrazoEmAberto"];
type Painel = components["schemas"]["PainelProcessos"];
/** Origem da peça na Produção jurídica (034 cenário 25); quem navega é a página, não a feature. */
export interface OrigemDaManifestacao {
  movimentacao: string;
  processo: string;
  numero: string;
}
type AoManifestar = (origem: OrigemDaManifestacao) => void;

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

export function PrazosEAudiencias(p: {
  aoNavegar: (m: Partial<BuscaDeProcessos>) => void;
  aoManifestar: AoManifestar;
}) {
  const painel = usePainel("tudo");
  const lista = usePrazosEmAberto();
  if (painel.isPending || lista.isPending) return <Esqueleto className="h-40" />;
  if (painel.isError || lista.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os prazos. Tente de novo."
        aoTentar={() => {
          void painel.refetch();
          void lista.refetch();
        }}
      />
    );
  }
  return (
    <Corpo
      painel={painel.data}
      itens={lista.data.itens}
      aoNavegar={p.aoNavegar}
      aoManifestar={p.aoManifestar}
    />
  );
}

function Corpo(p: {
  painel: Painel;
  itens: Prazo[];
  aoNavegar: (m: Partial<BuscaDeProcessos>) => void;
  aoManifestar: AoManifestar;
}) {
  const irLista = () =>
    p.aoNavegar({ area: "movimentacoes", leitura: undefined, prazo: undefined });
  return (
    <div className="space-y-3">
      <Cartoes painel={p.painel} aoVerNovas={irLista} />
      <Lista
        itens={p.itens}
        total={p.painel.prazos.abertos}
        aoAbrir={(id) => p.aoNavegar({ area: "processos", aberto: id, novo: undefined })}
        aoManifestar={p.aoManifestar}
      />
    </div>
  );
}

function Cartoes(p: { painel: Painel; aoVerNovas: () => void }) {
  const { prazos, leitura, processos } = p.painel;
  const itens = [
    [
      "Prazos atrasados",
      prazos.vencidos,
      "text-destructive",
      "passaram da data e ninguém marcou como cumprido",
    ],
    [
      "Vencem hoje ou amanhã",
      prazos.vencemHojeOuAmanha,
      "text-destructive",
      "precisam sair do papel agora",
    ],
    ["Nos próximos 7 dias", prazos.proximos7, "text-primary", "dá para planejar a semana"],
    [
      "Processos parados",
      processos.parados,
      "text-muted-foreground",
      `de ${processos.emAndamento} em andamento no escritório`,
    ],
  ] as const;
  return (
    <div className="grid grid-cols-2 gap-3 lg:grid-cols-5">
      {itens.map(([titulo, quantos, tom, descricao]) => (
        <Cartao key={titulo} titulo={titulo} quantos={quantos} tom={tom} descricao={descricao} />
      ))}
      <Cartao
        titulo="Movimentações novas"
        quantos={leitura.naoLidas}
        tom="text-primary"
        descricao="chegaram dos tribunais e ninguém abriu"
        aoClicar={p.aoVerNovas}
      />
    </div>
  );
}

function Cartao(p: {
  titulo: string;
  quantos: number;
  tom: string;
  descricao: string;
  aoClicar?: () => void;
}) {
  const miolo = (
    <>
      <span className="text-xs text-muted-foreground">{p.titulo}</span>
      <p
        className={cn(
          "text-2xl leading-8 font-semibold tabular-nums",
          p.quantos > 0 ? p.tom : "text-muted-foreground/60",
        )}
      >
        {p.quantos}
      </p>
      <p className="truncate text-xs text-muted-foreground" title={p.descricao}>
        {p.descricao}
      </p>
    </>
  );
  const classe = "min-w-0 rounded-lg border bg-card p-3 text-left";
  if (p.aoClicar === undefined) return <div className={classe}>{miolo}</div>;
  return (
    <button type="button" className={cn(classe, "hover:bg-muted/40")} onClick={p.aoClicar}>
      {miolo}
    </button>
  );
}

function Lista({
  itens,
  total,
  aoAbrir,
  aoManifestar,
}: {
  itens: Prazo[];
  total: number;
  aoAbrir: (id: string) => void;
  aoManifestar: AoManifestar;
}) {
  return (
    <section className="overflow-hidden rounded-lg border bg-card">
      <div className="flex h-10 items-center justify-between gap-2 border-b px-3">
        <p className="flex items-baseline gap-2">
          <span className="text-sm font-semibold">Prazos em aberto</span>
          <span className="text-xs text-muted-foreground">Do mais apertado ao mais folgado</span>
        </p>
        <span className="text-xs text-muted-foreground tabular-nums">{total}</span>
      </div>
      {itens.length === 0 ? (
        <EstadoVazio titulo="Nenhum prazo em aberto">
          Quando um aviso trouxer prazo, a data limite aparece aqui.
        </EstadoVazio>
      ) : (
        itens.map((prazo) => (
          <Linha
            key={prazo.id}
            prazo={prazo}
            aoAbrir={() => aoAbrir(prazo.processoId)}
            aoManifestar={() => aoManifestar(origemDoPrazo(prazo))}
          />
        ))
      )}
    </section>
  );
}

function origemDoPrazo(prazo: Prazo): OrigemDaManifestacao {
  return {
    movimentacao: prazo.movimentacaoId,
    processo: prazo.processoId,
    numero: prazo.numeroCnj,
  };
}

// linha densa (spec 098): as ações aparecem no lugar da data ao passar o mouse ou no foco
function Linha(p: { prazo: Prazo; aoAbrir: () => void; aoManifestar: () => void }) {
  const { prazo } = p;
  const titulo = prazo.resumoEquipe || nomeDoTipo(prazo.tipo) || "Providência a definir";
  const processo = `${formatarCnj(prazo.numeroCnj)}${prazo.parteContraria ? ` · ${prazo.parteContraria}` : ""}`;
  return (
    <div className="group flex h-10 items-center gap-3 border-b px-3 text-sm last:border-b-0 hover:bg-pairar focus-within:bg-pairar">
      <p className="w-2/5 min-w-0 truncate font-medium" title={titulo}>
        {titulo}
      </p>
      <p className="min-w-0 flex-1 truncate text-xs text-muted-foreground" title={processo}>
        {processo}
      </p>
      <p className="shrink-0 text-xs text-muted-foreground tabular-nums group-focus-within:hidden group-hover:hidden">
        {dataBr(prazo.dataLimite)} · {prazo.dias}d {prazo.corrido ? "corridos" : "úteis"}
      </p>
      <div className="hidden shrink-0 items-center gap-1 group-focus-within:flex group-hover:flex">
        <Cumprir id={prazo.id} />
        <Button variante="contorno" className="h-7 px-2.5 text-xs" onClick={p.aoManifestar}>
          Começar a manifestação
        </Button>
        <Button variante="fantasma" className="h-7 px-2 text-xs" onClick={p.aoAbrir}>
          Abrir o processo
        </Button>
      </div>
    </div>
  );
}

function Cumprir({ id }: { id: string }) {
  const cumprir = useCumprirPrazo(id);
  return (
    <Button
      variante="contorno"
      className="h-7 px-2.5 text-xs"
      disabled={cumprir.isPending}
      onClick={() => void cumprir.mutate()}
    >
      Cumpri
    </Button>
  );
}

function nomeDoTipo(tipo: string | undefined): string {
  if (tipo === undefined || tipo === "") return "";
  if (TIPOS.has(tipo)) return rotuloDoTipo(tipo as TipoDeMovimentacao);
  return tipo;
}
