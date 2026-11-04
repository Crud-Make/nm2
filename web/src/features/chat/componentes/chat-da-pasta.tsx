import { useEffect, useRef } from "react";

import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useEquipe } from "../api/chat";
import { useMarcarLida } from "../api/mensagens";
import { useConversaDaPasta } from "../api/pasta";
import { Escrever, Historico } from "./conversa";

function Cabecalho() {
  const equipe = useEquipe();
  const total = equipe.data?.length;
  return (
    <header className="flex shrink-0 flex-col gap-1 border-b px-4 py-3">
      <h2 className="text-sm leading-none font-semibold">Conversa da demanda</h2>
      {total !== undefined && (
        <p className="text-[11px] text-muted-foreground">
          {total} {total === 1 ? "pessoa" : "pessoas"} do escritório
        </p>
      )}
    </header>
  );
}

function Aberta({ id, euId }: { id: string; euId: string }) {
  const marcar = useMarcarLida().mutate;
  // uma marcação por abertura, mesmo com o StrictMode rodando o efeito duas vezes
  const marcada = useRef<string | null>(null);
  useEffect(() => {
    if (marcada.current === id) return;
    marcada.current = id;
    marcar(id);
  }, [id, marcar]);
  return (
    <>
      <Historico key={id} id={id} euId={euId} />
      <Escrever key={`e-${id}`} id={id} />
    </>
  );
}

// conversa da equipe sobre a pasta do cliente (spec 041, item 26; NM ONE ChatDaPasta.tsx)
export function ChatDaPasta({ clienteId, euId }: { clienteId: string; euId: string }) {
  const conversa = useConversaDaPasta(clienteId);
  return (
    <section aria-label="Conversa da demanda" className="flex h-full min-h-0 flex-col">
      <Cabecalho />
      {conversa.isPending && (
        <Carregando rotulo="Abrindo a conversa">
          <div className="space-y-2 p-4">
            <Esqueleto className="h-10 w-2/3" />
            <Esqueleto className="ml-auto h-10 w-1/2" />
          </div>
        </Carregando>
      )}
      {conversa.isError && (
        <EstadoErro
          mensagem="Não foi possível abrir a conversa da pasta. Tente de novo."
          aoTentar={() => void conversa.refetch()}
        />
      )}
      {conversa.isSuccess && <Aberta id={conversa.data.id} euId={euId} />}
    </section>
  );
}
