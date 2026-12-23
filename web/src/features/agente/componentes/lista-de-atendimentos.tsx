import { cn } from "cn";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  useAtendimentos,
  type Atendimento,
  type FiltroDeResultado,
  type FiltrosDosAtendimentos,
} from "../api/atendimentos";
import { formatarDataHora } from "../formatacao";
import { FILTROS_DE_RESULTADO, nomeDoVeto, RESULTADOS } from "../textos-dos-atendimentos";

interface Props {
  filtros: FiltrosDosAtendimentos;
  aoFiltrar: (resultado: FiltroDeResultado | undefined) => void;
  aoVerTodasAsConversas: () => void;
  aoAbrir: (id: string) => void;
}

// a lista do escritório, o mais novo primeiro (spec 024, cenários 2-4)
export function ListaDeAtendimentos({ filtros, aoFiltrar, aoVerTodasAsConversas, aoAbrir }: Props) {
  return (
    <section aria-labelledby="titulo-da-lista" className="space-y-3">
      <h2 id="titulo-da-lista" className="sr-only">
        Atendimentos
      </h2>
      <FiltroDeResultadoDaLista ativo={filtros.resultado} aoFiltrar={aoFiltrar} />
      {filtros.conversa !== undefined && (
        <p className="flex flex-wrap items-center gap-x-3 text-sm text-texto-2">
          Só os atendimentos de uma conversa.
          <button
            type="button"
            className="font-medium underline underline-offset-2 hover:text-foreground"
            onClick={aoVerTodasAsConversas}
          >
            Ver de todas as conversas
          </button>
        </p>
      )}
      <Paginas filtros={filtros} aoAbrir={aoAbrir} />
    </section>
  );
}

function FiltroDeResultadoDaLista({
  ativo,
  aoFiltrar,
}: {
  ativo: FiltroDeResultado | undefined;
  aoFiltrar: Props["aoFiltrar"];
}) {
  const opcoes: { valor: FiltroDeResultado | undefined; rotulo: string }[] = [
    { valor: undefined, rotulo: "Todos" },
    ...FILTROS_DE_RESULTADO.map((valor) => ({ valor, rotulo: RESULTADOS[valor] })),
  ];
  return (
    <div role="group" aria-label="Filtrar por resultado" className="flex flex-wrap gap-1.5">
      {opcoes.map(({ valor, rotulo }) => (
        <button
          key={rotulo}
          type="button"
          aria-pressed={ativo === valor}
          onClick={() => aoFiltrar(valor)}
          className={cn(
            "h-8 rounded-lg border px-3 text-sm focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
            ativo === valor
              ? "border-canal-acento bg-canal-acento-suave font-medium text-foreground"
              : "text-texto-2 hover:bg-pairar",
          )}
        >
          {rotulo}
        </button>
      ))}
    </div>
  );
}

const ESQUELETO = (
  <Carregando rotulo="Lendo os atendimentos">
    <div className="divide-y border-y">
      {[0, 1, 2].map((i) => (
        <Esqueleto key={i} className="my-1.5 h-9 w-full" />
      ))}
    </div>
  </Carregando>
);

const tituloDoVazio = ({ resultado }: FiltrosDosAtendimentos) =>
  resultado === undefined
    ? "Nenhum atendimento ainda"
    : `Nenhum atendimento com "${RESULTADOS[resultado]}"`;

function Paginas({
  filtros,
  aoAbrir,
}: {
  filtros: FiltrosDosAtendimentos;
  aoAbrir: Props["aoAbrir"];
}) {
  const consulta = useAtendimentos(filtros);
  if (consulta.isPending) return ESQUELETO;
  if (consulta.isError)
    return (
      <EstadoErro
        mensagem="Não foi possível ler os atendimentos."
        aoTentar={() => void consulta.refetch()}
      />
    );
  const itens = consulta.data.pages.flatMap((pagina) => pagina.itens);
  if (itens.length === 0) return <EstadoVazio titulo={tituloDoVazio(filtros)} />;
  return (
    <div className="space-y-3">
      <ul className="divide-y border-y">
        {itens.map((atendimento) => (
          <LinhaDoAtendimento key={atendimento.id} atendimento={atendimento} aoAbrir={aoAbrir} />
        ))}
      </ul>
      <CarregarMais consulta={consulta} />
    </div>
  );
}

// a próxima página vem pelo cursor; a falha fica perto do botão
function CarregarMais({ consulta }: { consulta: ReturnType<typeof useAtendimentos> }) {
  return (
    <>
      {consulta.hasNextPage && (
        <Button
          variante="contorno"
          disabled={consulta.isFetchingNextPage}
          onClick={() => void consulta.fetchNextPage()}
        >
          {consulta.isFetchingNextPage ? "Carregando…" : "Carregar mais"}
        </Button>
      )}
      {consulta.isFetchNextPageError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível carregar mais. Tente de novo.
        </p>
      )}
    </>
  );
}

function LinhaDoAtendimento({
  atendimento,
  aoAbrir,
}: {
  atendimento: Atendimento;
  aoAbrir: Props["aoAbrir"];
}) {
  const { contato, resultado, motivo, versao, vetos } = atendimento;
  return (
    <li>
      <button
        type="button"
        onClick={() => aoAbrir(atendimento.id)}
        className="grid w-full gap-0.5 px-1 py-1.5 text-left hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
      >
        <span className="flex items-baseline justify-between gap-3">
          <span className="truncate text-sm font-medium">{contato}</span>
          <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
            {formatarDataHora(atendimento.iniciadoEm)}
          </span>
        </span>
        <span className="text-sm text-texto-2">
          <span className={cn(resultado === "falhou" && "text-destructive")}>
            {RESULTADOS[resultado]}
          </span>
          {motivo !== "" && ` · ${motivo}`}
        </span>
        <span className="text-xs text-muted-foreground">
          {versao === undefined ? "Versão não registrada" : `Versão ${versao}`}
          {vetos.length > 0 && ` · barrado: ${vetos.map(nomeDoVeto).join(", ")}`}
        </span>
      </button>
    </li>
  );
}
