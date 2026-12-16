import { useState } from "react";

import { cn } from "cn";

import { useConversas, type ConversaChat, type FiltroChat } from "../api/chat";
import { useNaoLidas } from "../api/nao-lidas";
import { ConversaDoAgente } from "./agente/conversa-do-agente";
import { ItemDoAgente } from "./agente/item-do-agente";
import { Conversa } from "./conversa";
import { Lista } from "./lista";
import { NovaConversa } from "./nova-conversa";

function PainelVazio() {
  return (
    <div className="hidden flex-1 flex-col items-center justify-center gap-1 px-6 text-center md:flex">
      <p className="text-sm font-medium">Escolha uma conversa para ler e responder</p>
    </div>
  );
}

function Direita(p: { aberta: ConversaChat | undefined; euId: string; aoVoltar: () => void }) {
  if (p.aberta === undefined) return <PainelVazio />;
  if (p.aberta.tipo === "agente")
    return <ConversaDoAgente conversa={p.aberta} aoVoltar={p.aoVoltar} />;
  return <Conversa conversa={p.aberta} euId={p.euId} aoVoltar={p.aoVoltar} />;
}

// a lista com a conversa do agente fixada no topo, fora dos filtros e da busca (spec 057)
function ListaDoChat(p: {
  aberta: string | undefined;
  aoAbrir: (c: ConversaChat) => void;
  aoNova: () => void;
}) {
  const [filtro, setFiltro] = useState<FiltroChat>("todas");
  const [busca, setBusca] = useState("");
  const conversas = useConversas(filtro, busca.trim());
  const naoLidas = useNaoLidas();
  const semFiltro = filtro === "todas" && busca.trim() === "";
  const doAgente = conversas.data?.find((c) => c.tipo === "agente");
  return (
    <Lista
      filtro={filtro}
      busca={busca}
      total={naoLidas.data ?? 0}
      itens={conversas.data?.filter((c) => c.tipo !== "agente")}
      pendente={conversas.isPending}
      erro={conversas.isError}
      aoFiltrar={setFiltro}
      aoBuscar={setBusca}
      aoNova={p.aoNova}
      aoTentar={() => void conversas.refetch()}
      aberta={p.aberta}
      aoAbrir={p.aoAbrir}
      fixada={
        semFiltro && (
          <ItemDoAgente aberta={p.aberta} naoLidas={doAgente?.naoLidas ?? 0} aoAbrir={p.aoAbrir} />
        )
      }
    />
  );
}

// conversaInicial vem de /chat?conversa=<id> (a marcação fora da pasta): abre quando a lista chega
export function TelaDoChat({ euId, conversaInicial }: { euId: string; conversaInicial?: string }) {
  const [nova, setNova] = useState(false);
  const [escolhida, setEscolhida] = useState<ConversaChat>();
  const [inicial, setInicial] = useState(conversaInicial);
  const todas = useConversas("todas", "");
  const aberta = escolhida ?? todas.data?.find((c) => c.id === inicial);
  const setAberta = (c: ConversaChat | undefined) => {
    setInicial(undefined);
    setEscolhida(c);
  };
  return (
    <div className="flex h-full min-h-0 overflow-hidden bg-background">
      {/* com o Caco aberto a lista some no desktop e a conversa ganha a largura toda; "Voltar" a traz de volta */}
      <div className={cn("contents", aberta?.tipo === "agente" && "md:hidden")}>
        <ListaDoChat aberta={aberta?.id} aoAbrir={setAberta} aoNova={() => setNova(true)} />
      </div>
      <Direita aberta={aberta} euId={euId} aoVoltar={() => setAberta(undefined)} />
      {nova && (
        <NovaConversa
          euId={euId}
          aoFechar={() => setNova(false)}
          aoCriar={(c) => {
            setNova(false);
            setAberta(c);
          }}
        />
      )}
    </div>
  );
}
