import type { UIEvent } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useProcessos, type FiltrosDaLista } from "../api/processos";
import type { Processo } from "../tipos";
import { CabecalhoDaLista, LinhaDoProcesso } from "./linha-do-processo";

const FOLGA_PARA_CARREGAR = 200;

interface Props {
  filtros: FiltrosDaLista;
  aberto?: string;
  aoAbrir: (id: string) => void;
}

export function ListaDeProcessos({ filtros, aberto, aoAbrir }: Props) {
  const consulta = useProcessos(filtros);
  if (consulta.isPending) return <CarregandoLinhas />;
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os processos."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const itens = consulta.data.pages.flatMap((p) => p.itens);
  if (itens.length === 0) return <Vazia filtrada={Object.values(filtros).some(Boolean)} />;
  return <Itens consulta={consulta} itens={itens} aberto={aberto} aoAbrir={aoAbrir} />;
}

interface ItensProps extends Pick<Props, "aberto" | "aoAbrir"> {
  consulta: ReturnType<typeof useProcessos>;
  itens: Processo[];
}

function Itens({ consulta, itens, aberto, aoAbrir }: ItensProps) {
  const { hasNextPage, isFetchingNextPage, fetchNextPage } = consulta;
  const podeCarregar = hasNextPage && !isFetchingNextPage;
  function aoRolar(e: UIEvent<HTMLDivElement>) {
    const { scrollTop, scrollHeight, clientHeight } = e.currentTarget;
    if (podeCarregar && scrollHeight - scrollTop - clientHeight < FOLGA_PARA_CARREGAR)
      void fetchNextPage();
  }
  return (
    <div className="@container h-full overflow-y-auto" onScroll={aoRolar}>
      <CabecalhoDaLista />
      <ul className="divide-y">
        {itens.map((p) => (
          <li key={p.id}>
            <LinhaDoProcesso processo={p} aberto={p.id === aberto} aoAbrir={() => aoAbrir(p.id)} />
          </li>
        ))}
      </ul>
      {hasNextPage && (
        <div className="p-2 text-center">
          <Button
            variante="fantasma"
            disabled={!podeCarregar}
            onClick={() => void fetchNextPage()}
          >
            {podeCarregar ? "Carregar mais" : "Carregando…"}
          </Button>
        </div>
      )}
    </div>
  );
}

function Vazia({ filtrada }: { filtrada: boolean }) {
  return filtrada ? (
    <EstadoVazio titulo="Nenhum processo com estes filtros">
      Tire um filtro para ver os outros processos.
    </EstadoVazio>
  ) : (
    <EstadoVazio titulo="Nenhum processo cadastrado">
      Os processos chegam pelo e-mail de movimentação ou pelo botão Cadastrar processo.
    </EstadoVazio>
  );
}

function CarregandoLinhas() {
  return (
    <Carregando rotulo="Carregando processos">
      {Array.from({ length: 12 }, (_, i) => (
        <div key={i} className="flex h-[38px] items-center gap-3 border-b px-3">
          <Esqueleto className="h-3 w-40" />
          <Esqueleto className="h-3 flex-1" />
          <Esqueleto className="h-3 w-20" />
        </div>
      ))}
    </Carregando>
  );
}
