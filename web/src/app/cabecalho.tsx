import type { RefObject } from "react";

import { Sino } from "@/features/avisos";
import { BarraDeBusca, type ResultadoDaBusca } from "@/features/busca-global";
import { MarcacoesParaVoce, useMarcacoes, type Marcacao } from "@/features/chat";
import { AcoesDeDocumentoNoTopo } from "@/features/documentos";
import { useNavigate } from "@tanstack/react-router";

import { IconePainel } from "./icones";
import { ID_DO_MENU } from "./menu-lateral";

interface Props {
  refDoBotao: RefObject<HTMLButtonElement | null>;
  menuExpandido: boolean;
  aoAlternarMenu: () => void;
}

export function Cabecalho({ refDoBotao, menuExpandido, aoAlternarMenu }: Props) {
  const navegar = useNavigate();
  // a feature não importa outra: o destino de cada tipo é decidido aqui (spec 056, item 4)
  const abrirResultado = (r: ResultadoDaBusca) => {
    if (r.tipo === "processo") void navegar({ to: "/processos" });
    else if (r.tipo === "tarefa") void navegar({ to: "/tarefas" });
    else void navegar({ to: "/caixa", search: { aba: "todas" } });
  };
  // a marcação abre a pasta quando a conversa é dela, senão a conversa no chat (spec 074, cenário 10)
  const abrirMarcacao = (m: Marcacao) => {
    if (m.clienteId !== undefined)
      void navegar({ to: "/controladoria/$id", params: { id: m.clienteId } });
    else void navegar({ to: "/chat", search: { conversa: m.conversaId } });
  };
  const marcacoes = useMarcacoes().data?.total ?? 0;
  return (
    <header className="flex h-14 shrink-0 items-center gap-3 border-b px-3 cabecalho-canal md:px-4">
      <button
        ref={refDoBotao}
        type="button"
        className="grid size-9 pressionar place-items-center rounded-lg text-muted-foreground hover:bg-pairar hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
        aria-label={menuExpandido ? "Recolher menu" : "Abrir menu"}
        aria-expanded={menuExpandido}
        aria-controls={ID_DO_MENU}
        onClick={aoAlternarMenu}
      >
        <IconePainel aberto={menuExpandido} />
      </button>
      <BarraDeBusca aoAbrir={abrirResultado} />
      <div className="ml-auto flex items-center gap-1">
        <AcoesDeDocumentoNoTopo
          aoAbrirPasta={(id) => void navegar({ to: "/controladoria/$id", params: { id } })}
        />
        <Sino
          aoAbrir={() => void navegar({ to: "/avisos" })}
          extra={marcacoes}
          aoAbrirRota={(rota) => void navegar({ href: rota })}
          topo={(fechar) => (
            <MarcacoesParaVoce
              aoAbrir={(m) => {
                fechar();
                abrirMarcacao(m);
              }}
            />
          )}
        />
      </div>
    </header>
  );
}
