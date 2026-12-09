import { cn } from "cn";
import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useConversaDoAgente, useNovaConversaDoAgente } from "../../api/agente";
import { useConversas, type ConversaChat } from "../../api/chat";
import { ConversaDoAgente } from "./conversa-do-agente";

// título da conversa no menu: o começo da última mensagem, como num app de IA
function titulo(c: ConversaChat) {
  const texto = c.ultimaMensagem?.texto.trim();
  return texto ? texto.slice(0, 60) : "Conversa nova";
}

function Menu(p: {
  conversas: ConversaChat[];
  aberta: string;
  aoAbrir: (c: ConversaChat) => void;
  aoNova: () => void;
  criando: boolean;
}) {
  return (
    <nav aria-label="Conversas" className="flex h-full flex-col gap-2 p-3">
      <Button onClick={p.aoNova} disabled={p.criando}>
        Nova conversa
      </Button>
      <ul className="min-h-0 flex-1 space-y-1 overflow-y-auto">
        {p.conversas.map((c) => (
          <li key={c.id}>
            <button
              type="button"
              aria-current={c.id === p.aberta ? "true" : undefined}
              onClick={() => p.aoAbrir(c)}
              className={cn(
                "w-full truncate rounded-md px-3 py-2 text-left text-sm hover:bg-muted/60",
                c.id === p.aberta && "bg-muted font-medium",
              )}
            >
              {titulo(c)}
            </button>
          </li>
        ))}
      </ul>
    </nav>
  );
}

function Gaveta(p: { aberto: boolean; aoFechar: () => void; children: ReactNode }) {
  return (
    <>
      <aside
        className={cn(
          "fixed inset-y-0 left-0 z-20 w-72 border-r bg-background md:static md:block",
          p.aberto ? "block" : "hidden",
        )}
      >
        {p.children}
      </aside>
      {p.aberto && (
        <button
          type="button"
          aria-label="Fechar menu"
          className="fixed inset-0 z-10 bg-black/40 md:hidden"
          onClick={p.aoFechar}
        />
      )}
    </>
  );
}

function BarraDoCelular(p: { titulo: string; aoAbrirMenu: () => void }) {
  return (
    <div className="flex items-center gap-2 border-b px-2 py-1.5 md:hidden">
      <Button
        variante="contorno"
        className="h-8 px-3"
        aria-label="Abrir conversas"
        onClick={p.aoAbrirMenu}
      >
        ☰
      </Button>
      <span className="truncate text-sm font-medium">{p.titulo}</span>
    </div>
  );
}

const maisNovaPrimeiro = (a: ConversaChat, b: ConversaChat) =>
  (b.atualizadaEm ?? b.criadaEm).localeCompare(a.atualizadaEm ?? a.criadaEm);

function Assistente({ principal }: { principal: ConversaChat }) {
  const lista = useConversas("todas", "");
  const nova = useNovaConversaDoAgente();
  const [aberta, setAberta] = useState<ConversaChat>();
  const [menu, setMenu] = useState(false);
  const conversas = (lista.data ?? [])
    .filter((c) => c.tipo === "agente")
    .toSorted(maisNovaPrimeiro);
  const atual = aberta ?? principal;
  const abrir = (c: ConversaChat) => {
    setAberta(c);
    setMenu(false);
  };
  return (
    <div className="flex h-full min-h-0">
      <Gaveta aberto={menu} aoFechar={() => setMenu(false)}>
        <Menu
          conversas={conversas}
          aberta={atual.id}
          aoAbrir={abrir}
          aoNova={() => nova.mutate(undefined, { onSuccess: abrir })}
          criando={nova.isPending}
        />
      </Gaveta>
      <div className="flex min-w-0 flex-1 flex-col">
        <BarraDoCelular titulo={titulo(atual)} aoAbrirMenu={() => setMenu(true)} />
        <ConversaDoAgente key={atual.id} conversa={atual} aoVoltar={() => setMenu(true)} />
      </div>
    </div>
  );
}

// o app do celular (/treinar): conversas com o agente da equipe num menu lateral, igual a um app de IA
export function AssistenteDoEscritorio() {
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
  return <Assistente principal={principal.data} />;
}
