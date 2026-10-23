import { cn } from "cn";
import type { CSSProperties, ReactNode } from "react";

import { EstadoVazio } from "@/ui/estado";

import type { FiltrosDaCaixa } from "../busca";
import { PainelDaConversa } from "./conversa/painel-da-conversa";
import { Divisoria, useLarguraDaLista } from "./divisoria";
import { Abas } from "./lista/abas";
import { Filtros } from "./lista/filtros";
import { ListaDeConversas } from "./lista/lista-de-conversas";

interface Props {
  filtros: FiltrosDaCaixa;
  euId: string;
  euNome: string;
  aoMudar: (mudanca: Partial<FiltrosDaCaixa>) => void;
  // aba Movimentações: a rota monta a feature própria e a caixa só dá o lugar (uma feature não importa a outra)
  movimentacoes?: { lista: ReactNode; detalhe: ReactNode };
}

const ID_DA_LISTA = "lista-de-conversas";

// abaixo de md, lista e conversa viram telas separadas; a conversa aberta mora na URL
export function CaixaDeEntrada({ filtros, euId, euNome, aoMudar, movimentacoes }: Props) {
  const nasMovimentacoes = filtros.aba === "movimentacoes" && movimentacoes !== undefined;
  const aberta = nasMovimentacoes ? filtros.movimentacao : filtros.conversa;
  const lista = useLarguraDaLista();
  return (
    <div
      className="flex h-full md:p-2"
      style={{ "--largura-da-lista": `${lista.largura}px` } as CSSProperties}
    >
      <ColunaDaLista
        filtros={filtros}
        euId={euId}
        aoMudar={aoMudar}
        escondidaNoCelular={aberta !== undefined}
        lista={nasMovimentacoes ? movimentacoes.lista : undefined}
      />
      <Divisoria largura={lista.largura} aoMudar={lista.mudar} />
      <main
        className={cn(
          "min-w-0 flex-1 overflow-hidden bg-card md:block md:rounded-2xl md:shadow-flutuante",
          aberta === undefined ? "hidden" : "block",
        )}
      >
        {nasMovimentacoes ? (
          movimentacoes.detalhe
        ) : aberta === undefined ? (
          <EstadoVazio titulo="Escolha uma conversa" />
        ) : (
          <PainelDaConversa
            key={aberta}
            conversaId={aberta}
            euId={euId}
            euNome={euNome}
            aoVoltar={() => aoMudar({ conversa: undefined })}
          />
        )}
      </main>
    </div>
  );
}

function ColunaDaLista({
  filtros,
  euId,
  aoMudar,
  escondidaNoCelular,
  lista,
}: Omit<Props, "euNome" | "movimentacoes"> & { escondidaNoCelular: boolean; lista?: ReactNode }) {
  return (
    <section
      aria-label="Conversas"
      className={cn(
        "min-h-0 w-full shrink-0 flex-col overflow-hidden bg-card md:flex md:w-[var(--largura-da-lista)] md:rounded-2xl md:shadow-flutuante",
        escondidaNoCelular ? "hidden" : "flex",
      )}
    >
      <header className="flex h-12 items-end border-b px-4">
        <Abas ativa={filtros.aba} aoMudar={(aba) => aoMudar({ aba })} idDoPainel={ID_DA_LISTA} />
      </header>
      {lista === undefined && (
        <div className="px-4 py-3">
          <Filtros filtros={filtros} aoMudar={aoMudar} />
        </div>
      )}
      <div id={ID_DA_LISTA} role="tabpanel" className="min-h-0 flex-1">
        {lista ?? <ListaDeConversas filtros={filtros} euId={euId} aoMudar={aoMudar} />}
      </div>
    </section>
  );
}
