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
  admin: boolean;
  aoMudar: (mudanca: Partial<FiltrosDaCaixa>) => void;
  faixa?: (conversaId: string) => ReactNode;
}

const ID_DA_LISTA = "lista-de-conversas";

// abaixo de md, lista e conversa viram telas separadas; a conversa aberta mora na URL
export function CaixaDeEntrada({
  filtros,
  euId,
  euNome,
  admin,
  aoMudar,
  faixa,
}: Props) {
  const aberta = filtros.conversa;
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
      />
      <Divisoria largura={lista.largura} aoMudar={lista.mudar} />
      <main
        className={cn(
          "min-w-0 flex-1 overflow-hidden bg-card md:block md:rounded-xl md:border",
          aberta === undefined ? "hidden" : "block",
        )}
      >
        {aberta === undefined ? (
          <EstadoVazio titulo="Escolha uma conversa" />
        ) : (
          <PainelDaConversa
            key={aberta}
            conversaId={aberta}
            euId={euId}
            euNome={euNome}
            admin={admin}
            aoVoltar={() => aoMudar({ conversa: undefined })}
            faixa={faixa?.(aberta)}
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
}: Omit<Props, "euNome" | "admin"> & { escondidaNoCelular: boolean }) {
  return (
    <section
      aria-label="Conversas"
      className={cn(
        "min-h-0 w-full shrink-0 flex-col overflow-hidden bg-card md:flex md:w-[var(--largura-da-lista)] md:rounded-xl md:border",
        escondidaNoCelular ? "hidden" : "flex",
      )}
    >
      <header className="flex h-10 items-end border-b px-3">
        <Abas
          ativa={filtros.aba}
          filtros={filtros}
          aoMudar={(aba) => aoMudar({ aba })}
          idDoPainel={ID_DA_LISTA}
        />
      </header>
      {filtros.abaInvalida === 1 && (
        <p
          role="status"
          className="border-b bg-muted px-4 py-2 text-sm text-muted-foreground"
        >
          A aba do link não existe; abrimos a Fila.
        </p>
      )}
      <div className="border-b px-3 py-2">
        <Filtros filtros={filtros} aoMudar={aoMudar} />
      </div>
      <div id={ID_DA_LISTA} role="tabpanel" className="min-h-0 flex-1">
        <ListaDeConversas filtros={filtros} euId={euId} aoMudar={aoMudar} />
      </div>
    </section>
  );
}
