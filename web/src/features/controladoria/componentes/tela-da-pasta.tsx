import { useState, type ReactNode } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { usePasta, type Pasta } from "../api/pasta";
import type { DaRota } from "./da-rota";
import { DemandaDoCliente } from "./demanda-do-cliente";
import { Icone } from "./icones";
import { abaDaBusca } from "./mais-detalhes";
import { ProcessamentoDoCliente } from "./processamento-do-cliente";

export type { DaRota, DoContato, Escaneador, Navegacao } from "./da-rota";

interface Props extends DaRota {
  id: string;
  aoVoltar: () => void;
  // ?aba=barema, ?aba=pendencias... (spec 096)
  aba?: string;
}

// a pasta à esquerda e a conversa da equipe à direita, a peça principal, com 40% e a altura toda
// (spec 074, cenários 8 e 11); abaixo de 1024px, botão flutuante "Conversa"
export function TelaDaPasta({ id, aoVoltar, conversa, aba, ...daRota }: Props) {
  const pasta = usePasta(id);
  const [conversaAberta, setConversaAberta] = useState(false);
  return (
    <div className="flex h-full min-h-0">
      <main className="min-w-0 flex-1 overflow-y-auto p-3 md:p-6">
        {pasta.isPending ? (
          <Carregando rotulo="Carregando pasta">
            <Esqueleto className="h-12 w-2/3" />
            <Esqueleto className="mt-4 h-40" />
          </Carregando>
        ) : pasta.isError ? (
          <FalhaDaPasta
            erro={pasta.error}
            aoVoltar={aoVoltar}
            aoTentar={() => void pasta.refetch()}
          />
        ) : (
          <ConteudoDaPasta
            pasta={pasta.data}
            aoVoltar={aoVoltar}
            daRota={daRota}
            aba={aba}
          />
        )}
      </main>
      {pasta.isSuccess && (
        <>
          <aside className="hidden h-full w-2/5 shrink-0 border-l lg:block">
            {conversa}
          </aside>
          <Button
            className="fixed right-4 bottom-4 z-30 shadow-lg lg:hidden"
            aria-expanded={conversaAberta}
            onClick={() => setConversaAberta(true)}
          >
            Conversa
          </Button>
          {conversaAberta && (
            <PainelDaConversa aoFechar={() => setConversaAberta(false)}>
              {conversa}
            </PainelDaConversa>
          )}
        </>
      )}
    </div>
  );
}

function FalhaDaPasta({
  erro,
  aoVoltar,
  aoTentar,
}: {
  erro: unknown;
  aoVoltar: () => void;
  aoTentar: () => void;
}) {
  return (
    <div className="space-y-4">
      <Button
        variante="fantasma"
        className="-ml-2 h-8 gap-1.5"
        onClick={aoVoltar}
      >
        <Icone nome="anterior" /> Voltar para a lista de clientes
      </Button>
      {ehStatus(erro, 404) ? (
        // de outro escritório, arquivada ou inexistente: a mesma frase (cenário 23)
        <EstadoVazio titulo="Pasta não encontrada">
          Ela pode ter sido apagada ou o link está errado.
        </EstadoVazio>
      ) : (
        <EstadoErro
          mensagem="Não foi possível abrir a pasta. Confira a conexão e tente de novo."
          aoTentar={aoTentar}
        />
      )}
    </div>
  );
}

function ConteudoDaPasta({
  pasta,
  aoVoltar,
  daRota,
  aba,
}: {
  pasta: Pasta;
  aoVoltar: () => void;
  daRota: Omit<DaRota, "conversa">;
  aba?: string;
}) {
  return (
    <>
      <ProcessamentoDoCliente pasta={pasta} gestor={daRota.gestor} />
      <DemandaDoCliente
        pasta={pasta}
        aoVoltar={aoVoltar}
        daRota={daRota}
        abaInicial={abaDaBusca(aba)}
      />
    </>
  );
}

function PainelDaConversa({
  aoFechar,
  children,
}: {
  aoFechar: () => void;
  children: ReactNode;
}) {
  return (
    <div
      className="fixed inset-0 z-40 flex justify-end bg-black/40 lg:hidden"
      onClick={aoFechar}
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-label="Conversa da demanda"
        onClick={(e) => e.stopPropagation()}
        onKeyDown={(e) => e.key === "Escape" && aoFechar()}
        className="flex h-full w-full max-w-md flex-col border-l bg-background shadow-lg"
      >
        <div className="flex justify-end border-b px-2 py-1.5">
          <button
            type="button"
            autoFocus
            aria-label="Fechar conversa"
            onClick={aoFechar}
            className="grid size-8 place-items-center rounded-lg hover:bg-pairar"
          >
            <Icone nome="fechar" />
          </button>
        </div>
        <div className="min-h-0 flex-1">{children}</div>
      </div>
    </div>
  );
}
