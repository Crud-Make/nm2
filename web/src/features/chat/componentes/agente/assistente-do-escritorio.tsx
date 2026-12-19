import { cn } from "cn";
import { useQueryClient } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { chaveDaConversa, useConversaDoAgente, useNovaConversaDoAgente } from "../../api/agente";
import { useSair } from "../../api/painel";
import { useConversas, type ConversaChat } from "../../api/chat";
import { BOTAO_ICONE, ConversaDoAgente, IconePainel } from "./conversa-do-agente";
import { PastaDoCaco } from "./pasta-do-caco";

// título da conversa no menu: o começo da última mensagem, como num app de IA
function titulo(c: ConversaChat) {
  const texto = c.ultimaMensagem?.texto.trim();
  return texto ? texto.slice(0, 60) : "Conversa nova";
}

function Menu(p: {
  conversas: ConversaChat[];
  aberta: string;
  aoAbrir: (c: ConversaChat) => void;
  aoApagar: (c: ConversaChat) => void;
  aoNova: () => void;
  criando: boolean;
  aoRecolher: () => void;
}) {
  return (
    <nav aria-label="Conversas" className="flex h-full flex-col gap-2 p-3">
      <div className="flex items-center gap-2">
        <button
          type="button"
          title="Esconder as conversas"
          aria-label="Esconder as conversas"
          onClick={p.aoRecolher}
          className={BOTAO_ICONE}
        >
          <IconePainel />
        </button>
        <Button
          variante="contorno"
          className="h-8 flex-1 justify-start px-3 text-xs"
          onClick={p.aoNova}
          disabled={p.criando}
        >
          + Nova conversa
        </Button>
      </div>
      <p className="px-3 pt-2 text-xs text-muted-foreground">Conversas</p>
      <ul className="min-h-0 flex-1 space-y-1 overflow-y-auto">
        {p.conversas.map((c) => (
          <ItemDaConversa
            key={c.id}
            conversa={c}
            aberta={c.id === p.aberta}
            aoAbrir={() => p.aoAbrir(c)}
            aoApagar={() => p.aoApagar(c)}
          />
        ))}
      </ul>
    </nav>
  );
}

function ItemDaConversa(p: {
  conversa: ConversaChat;
  aberta: boolean;
  aoAbrir: () => void;
  aoApagar: () => void;
}) {
  const sair = useSair(p.conversa.id);
  const apagar = () => {
    if (!window.confirm(`Apagar a conversa "${titulo(p.conversa)}"?`)) return;
    sair.mutate(undefined, { onSuccess: p.aoApagar });
  };
  return (
    <li
      className={cn(
        "group flex items-center rounded-lg hover:bg-background/60",
        p.aberta && "bg-background font-medium",
      )}
    >
      <button
        type="button"
        aria-current={p.aberta ? "true" : undefined}
        onClick={p.aoAbrir}
        className="min-w-0 flex-1 truncate px-3 py-2 text-left text-sm"
      >
        {titulo(p.conversa)}
      </button>
      <button
        type="button"
        aria-label={`Apagar a conversa ${titulo(p.conversa)}`}
        onClick={apagar}
        disabled={sair.isPending}
        className="px-2 py-2 text-xs text-muted-foreground opacity-60 group-hover:opacity-100 hover:text-destructive hover:opacity-100"
      >
        Apagar
      </button>
    </li>
  );
}

function Gaveta(p: { aberto: boolean; fixa: boolean; aoFechar: () => void; children: ReactNode }) {
  return (
    <>
      <aside
        className={cn(
          "absolute inset-y-0 left-0 z-20 w-72 bg-muted shadow-lg",
          p.aberto ? "block" : "hidden",
          p.fixa && "md:static md:z-auto md:block md:shadow-none",
        )}
      >
        {p.children}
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
    <div className="relative flex h-full min-h-0">
      <Gaveta aberto={menu} fixa={fixa} aoFechar={() => setMenu(false)}>
        <Menu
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
  if (principal.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível abrir o assistente."
        aoTentar={() => void principal.refetch()}
      />
    );
  }
  return (
    <PastaDoCaco value={clienteId}>
      <Assistente principal={principal.data} />
    </PastaDoCaco>
  );
}
