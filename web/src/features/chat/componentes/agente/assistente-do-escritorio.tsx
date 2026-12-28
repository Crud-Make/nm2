import { cn } from "cn";
import { useQueryClient } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";

import "./caco.css";

import { AvisoDeFalha, Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { chaveDaConversa, useConversaDoAgente, useNovaConversaDoAgente } from "../../api/agente";
import { useConversas, type ConversaChat } from "../../api/chat";
import { ConversaDoAgente } from "./conversa-do-agente";
import { HistoricoDoCaco } from "./historico-do-caco";
import { PastaDoCaco } from "./pasta-do-caco";

function Gaveta(p: { aberto: boolean; fixa: boolean; aoFechar: () => void; children: ReactNode }) {
  return (
    <>
      <aside
        className={cn(
          "absolute inset-y-0 left-0 z-20 w-72 border-r bg-background shadow-lg",
          p.aberto ? "block" : "hidden",
          p.fixa && "md:static md:z-auto md:block md:shadow-none",
        )}
      >
        <div className="h-full bg-(--cc-gaveta)">{p.children}</div>
      </aside>
      {p.aberto && (
        <button
          type="button"
          aria-label="Fechar menu"
          className={cn("absolute inset-0 z-10 bg-black/40", p.fixa && "md:hidden")}
          onClick={p.aoFechar}
        />
      )}
    </>
  );
}

const COLUNA = "chat.agente.colunaAberta";

const maisNovaPrimeiro = (a: ConversaChat, b: ConversaChat) =>
  (b.atualizadaEm ?? b.criadaEm).localeCompare(a.atualizadaEm ?? a.criadaEm);

function Assistente({ principal }: { principal: ConversaChat }) {
  const lista = useConversas("todas", "");
  const nova = useNovaConversaDoAgente();
  const [aberta, setAberta] = useState<ConversaChat>();
  const [menu, setMenu] = useState(false);
  // tela larga: a coluna fica fixa e o ☰ recolhe e expande (como no ChatGPT); celular: gaveta por cima
  const [fixa, setFixa] = useState(() => localStorage.getItem(COLUNA) !== "0");
  const alternar = () => {
    if (!window.matchMedia("(min-width: 768px)").matches) return setMenu(true);
    localStorage.setItem(COLUNA, fixa ? "0" : "1");
    setFixa(!fixa);
  };
  const conversas = (lista.data ?? [])
    .filter((c) => c.tipo === "agente")
    .toSorted(maisNovaPrimeiro);
  const qc = useQueryClient();
  const atual = aberta ?? principal;
  const abrir = (c: ConversaChat) => {
    setAberta(c);
    setMenu(false);
  };
  return (
    <div className="cc-tela relative flex h-full min-h-0">
      <Gaveta aberto={menu} fixa={fixa} aoFechar={() => setMenu(false)}>
        <HistoricoDoCaco
          conversas={conversas}
          aberta={atual.id}
          aoAbrir={abrir}
          aoApagar={(c) => {
            if (c.id !== atual.id) return;
            // apagou a aberta: volta para a principal, que o servidor reabre (ou cria) se foi ela a apagada
            setAberta(undefined);
            if (c.id === principal.id) void qc.invalidateQueries({ queryKey: chaveDaConversa });
          }}
          aoNova={() => nova.mutate(undefined, { onSuccess: abrir })}
          criando={nova.isPending}
          aoRecolher={() => (menu ? setMenu(false) : alternar())}
        />
      </Gaveta>
      <div className="flex min-w-0 flex-1 flex-col">
        <ConversaDoAgente
          key={atual.id}
          conversa={atual}
          aoVoltar={alternar}
          menu
          listaAberta={fixa}
          aoAbrirAnterior={abrir}
        />
      </div>
    </div>
  );
}

// o app do celular (/treinar): conversas com o agente da equipe num menu lateral, igual a um app de IA
// clienteId: aberto de dentro da pasta da controladoria, o Caco recebe a pasta como contexto (spec 077, 4b)
export function AssistenteDoEscritorio({ clienteId }: { clienteId?: string }) {
  const principal = useConversaDoAgente();
  if (principal.isPending) {
    return (
      <Carregando rotulo="Abrindo o assistente">
        <Esqueleto className="h-full w-full" />
      </Carregando>
    );
  }
  if (principal.isLoadingError) {
    return (
      <EstadoErro
        mensagem="Não foi possível abrir o assistente."
        aoTentar={() => void principal.refetch()}
      />
    );
  }
  return (
    <PastaDoCaco value={clienteId}>
      <div className="flex h-full min-h-0 flex-col">
        <AvisoDeFalha consulta={principal} />
        <div className="min-h-0 flex-1">
          <Assistente principal={principal.data} />
        </div>
      </div>
    </PastaDoCaco>
  );
}
