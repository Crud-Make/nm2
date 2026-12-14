import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useMinutas, type Minuta } from "../api/minutas";
import { COLUNAS, LinhaDaMinuta } from "./linha-da-minuta";

interface Props {
  // sem contato: todas as minutas do escritório
  contatoId?: string;
  aoAbrir: (id: string) => void;
  aoAbrirLote?: (loteId: string) => void;
}

export function ListaDeMinutas({ contatoId, aoAbrir, aoAbrirLote }: Props) {
  const consulta = useMinutas(contatoId);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo as minutas">
        <div className="space-y-3 py-3">
          <Esqueleto className="h-10 w-full" />
          <Esqueleto className="h-10 w-full" />
        </div>
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler as minutas."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const minutas = consulta.data.pages.flatMap((p) => p.itens);
  if (minutas.length === 0)
    return <SemMinutas doEscritorio={contatoId === undefined} />;
  return (
    <Tabela
      minutas={minutas}
      doEscritorio={contatoId === undefined}
      aoAbrir={aoAbrir}
      aoAbrirLote={aoAbrirLote}
      maisPaginas={consulta.hasNextPage}
      lendoMais={consulta.isFetchingNextPage}
      aoPedirMais={() => void consulta.fetchNextPage()}
    />
  );
}

function SemMinutas({ doEscritorio }: { doEscritorio: boolean }) {
  return (
    <EstadoVazio titulo="Nenhuma minuta ainda">
      {doEscritorio
        ? "As minutas pedidas na ficha de cada cliente aparecem aqui."
        : "Peça a primeira no formulário abaixo."}
    </EstadoVazio>
  );
}

interface PropsDaTabela {
  minutas: Minuta[];
  doEscritorio: boolean;
  aoAbrir: (id: string) => void;
  aoAbrirLote?: (loteId: string) => void;
  maisPaginas: boolean;
  lendoMais: boolean;
  aoPedirMais: () => void;
}

function Tabela(p: PropsDaTabela) {
  return (
    <div className="divide-y border-y">
      <div
        aria-hidden
        className={`${COLUNAS} hidden py-2 text-xs font-medium text-muted-foreground md:grid`}
      >
        <span>{p.doEscritorio ? "Minuta e cliente" : "Minuta"}</span>
        <span>Estado</span>
        <span>Pedida em</span>
        <span className="text-right">Custo</span>
        <span />
      </div>
      <ul className="divide-y">
        {p.minutas.map((m) => (
          <LinhaDaMinuta
            key={m.id}
            minuta={m}
            mostrarCliente={p.doEscritorio}
            aoAbrir={p.aoAbrir}
            aoAbrirLote={p.aoAbrirLote}
          />
        ))}
      </ul>
      {p.maisPaginas && (
        <div className="py-3 text-center">
          <Button
            variante="contorno"
            disabled={p.lendoMais}
            onClick={p.aoPedirMais}
          >
            {p.lendoMais ? "Lendo…" : "Mostrar mais minutas"}
          </Button>
        </div>
      )}
    </div>
  );
}
