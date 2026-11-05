import { useState } from "react";

import { useConversas, type ConversaChat, type FiltroChat } from "../api/chat";
import { useNaoLidas } from "../api/nao-lidas";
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
  return <Conversa conversa={p.aberta} euId={p.euId} aoVoltar={p.aoVoltar} />;
}

export function TelaDoChat({ euId }: { euId: string }) {
  const [filtro, setFiltro] = useState<FiltroChat>("todas");
  const [busca, setBusca] = useState("");
  const [nova, setNova] = useState(false);
  const [aberta, setAberta] = useState<ConversaChat>();
  const conversas = useConversas(filtro, busca.trim());
  const naoLidas = useNaoLidas();
  return (
    <div className="flex h-full min-h-0 overflow-hidden bg-background">
      <Lista
        filtro={filtro}
        busca={busca}
        total={naoLidas.data ?? 0}
        itens={conversas.data}
        pendente={conversas.isPending}
        erro={conversas.isError}
        aoFiltrar={setFiltro}
        aoBuscar={setBusca}
        aoNova={() => setNova(true)}
        aoTentar={() => void conversas.refetch()}
        aberta={aberta?.id}
        aoAbrir={setAberta}
      />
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
