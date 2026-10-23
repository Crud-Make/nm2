import { cn } from "cn";

import { EstadoVazio } from "@/ui/estado";

import type { FiltrosDaCaixa } from "../busca";
import { PainelDaConversa } from "./conversa/painel-da-conversa";
import { Abas } from "./lista/abas";
import { Filtros } from "./lista/filtros";
import { ListaDeConversas } from "./lista/lista-de-conversas";

interface Props {
  filtros: FiltrosDaCaixa;
  euId: string;
  aoMudar: (mudanca: Partial<FiltrosDaCaixa>) => void;
}

const ID_DA_LISTA = "lista-de-conversas";

// abaixo de md, lista e conversa viram telas separadas; a conversa aberta mora na URL
export function CaixaDeEntrada({ filtros, euId, aoMudar }: Props) {
  const aberta = filtros.conversa;
  return (
    <div className="flex h-full">
      <ColunaDaLista
        filtros={filtros}
        euId={euId}
        aoMudar={aoMudar}
        escondidaNoCelular={aberta !== undefined}
      />
      <main
        className={cn(
          "min-w-0 flex-1 bg-fundo-conversa md:block",
          aberta === undefined ? "hidden" : "block",
        )}
      >
        {aberta === undefined ? (
          <EstadoVazio titulo="Escolha uma conversa">
            Acompanhe o que a IA respondeu e assuma quando ela pedir.
          </EstadoVazio>
        ) : (
          <PainelDaConversa
            key={aberta}
            conversaId={aberta}
            euId={euId}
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
}: Props & { escondidaNoCelular: boolean }) {
  return (
    <section
      aria-label="Conversas"
      className={cn(
        "min-h-0 w-full shrink-0 flex-col border-r bg-painel md:flex md:w-88 lg:w-96",
        escondidaNoCelular ? "hidden" : "flex",
      )}
    >
      <header className="border-b px-4 pt-3">
        <Abas ativa={filtros.aba} aoMudar={(aba) => aoMudar({ aba })} idDoPainel={ID_DA_LISTA} />
      </header>
      <div className="border-b px-4 py-2.5">
        <Filtros filtros={filtros} aoMudar={aoMudar} />
      </div>
      <div id={ID_DA_LISTA} role="tabpanel" className="min-h-0 flex-1">
        <ListaDeConversas filtros={filtros} euId={euId} aoMudar={aoMudar} />
      </div>
    </section>
  );
}
