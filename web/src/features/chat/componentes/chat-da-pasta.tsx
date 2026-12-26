import { useEffect, useRef, useState } from "react";

import { Button } from "@/ui/button";

import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useEquipe } from "../api/chat";
import { useMarcarLida } from "../api/mensagens";
import { useConversaDaPasta } from "../api/pasta";
import type { EventoDaPasta } from "../linha-do-tempo";
import { Mensagens } from "./conversa";

const CRIADA = new Intl.DateTimeFormat("pt-BR", {
  day: "numeric",
  month: "long",
  year: "numeric",
  timeZone: "America/Sao_Paulo",
});

// "Conversa · criada em <data> · N pessoas", com a busca nas mensagens carregadas (spec 074, item 8)
function Cabecalho(p: {
  criadaEm: string | undefined;
  busca: string;
  aoBuscar: (t: string) => void;
}) {
  const equipe = useEquipe();
  const total = equipe.data?.length;
  const [buscando, setBuscando] = useState(false);
  const partes = [
    "Conversa",
    p.criadaEm && `criada em ${CRIADA.format(new Date(p.criadaEm))}`,
    total !== undefined && `${total} ${total === 1 ? "pessoa" : "pessoas"}`,
  ].filter(Boolean);
  return (
    <header className="flex shrink-0 flex-col gap-2 border-b px-4 py-2">
      <div className="flex items-center gap-2">
        <h2 className="min-w-0 flex-1 truncate text-sm leading-none font-semibold">
          {partes.join(" · ")}
        </h2>
        <Button
          variante="fantasma"
          className="h-7 px-2 text-xs"
          aria-expanded={buscando}
          onClick={() => {
            if (buscando) p.aoBuscar("");
            setBuscando(!buscando);
          }}
        >
          {buscando ? "Fechar busca" : "Buscar"}
        </Button>
      </div>
      {buscando && (
        <input
          type="search"
          aria-label="Buscar nas mensagens"
          autoFocus
          value={p.busca}
          onChange={(e) => p.aoBuscar(e.target.value)}
          placeholder="Buscar nas mensagens"
          className="h-8 rounded-md border bg-background px-2 text-xs"
        />
      )}
    </header>
  );
}

function Aberta({
  id,
  euId,
  ...extras
}: {
  id: string;
  euId: string;
  eventos?: EventoDaPasta[];
  busca: string;
}) {
  const marcar = useMarcarLida().mutate;
  // uma marcação por abertura, mesmo com o StrictMode rodando o efeito duas vezes
  const marcada = useRef<string | null>(null);
  useEffect(() => {
    if (marcada.current === id) return;
    marcada.current = id;
    marcar(id);
  }, [id, marcar]);
  return <Mensagens key={id} id={id} euId={euId} plana {...extras} />;
}

// conversa da equipe sobre a pasta do cliente (spec 041, item 26; NM ONE ChatDaPasta.tsx)
// eventos: as mudanças da pasta, intercaladas em linha cinza entre as mensagens (spec 074, item 8)
export function ChatDaPasta({
  clienteId,
  euId,
  eventos,
}: {
  clienteId: string;
  euId: string;
  eventos?: EventoDaPasta[];
}) {
  const conversa = useConversaDaPasta(clienteId);
  const [busca, setBusca] = useState("");
  return (
    <section
      aria-label="Conversa da demanda"
      className="flex h-full min-h-0 flex-col"
    >
      <Cabecalho
        criadaEm={conversa.data?.criadaEm}
        busca={busca}
        aoBuscar={setBusca}
      />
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
      {conversa.isSuccess && (
        <Aberta
          id={conversa.data.id}
          euId={euId}
          eventos={eventos}
          busca={busca}
        />
      )}
    </section>
  );
}
