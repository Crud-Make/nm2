import { useState } from "react";

import { useConversas, useNaoLidas, type FiltroChat } from "../api/chat";
import { Lista } from "./lista";
import { NovaConversa } from "./nova-conversa";

function PainelVazio() {
  return (
    <div className="hidden flex-1 flex-col items-center justify-center gap-1 px-6 text-center md:flex">
      <p className="text-sm font-medium">As conversas abrem na próxima versão</p>
      <p className="text-xs text-muted-foreground">
        Por enquanto, a lista mostra quem falou e o que ficou sem ler
      </p>
    </div>
  );
}

export function TelaDoChat({ euId }: { euId: string }) {
  const [filtro, setFiltro] = useState<FiltroChat>("todas");
  const [busca, setBusca] = useState("");
  const [nova, setNova] = useState(false);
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
      />
      <PainelVazio />
      {nova && (
        <NovaConversa euId={euId} aoFechar={() => setNova(false)} aoCriar={() => setNova(false)} />
      )}
    </div>
  );
}
