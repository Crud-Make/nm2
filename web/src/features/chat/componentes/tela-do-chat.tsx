import { useState } from "react";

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
      <p className="text-sm font-medium">
        Escolha uma conversa para ler e responder
      </p>
    </div>
  );
}

const maisNovaPrimeiro = (a: ConversaChat, b: ConversaChat) =>
  (b.atualizadaEm ?? b.criadaEm).localeCompare(a.atualizadaEm ?? a.criadaEm);

function Direita(p: {
  aberta: ConversaChat | undefined;
  todas: ConversaChat[] | undefined;
  euId: string;
  aoAbrir: (c: ConversaChat) => void;
  aoVoltar: () => void;
}) {
  if (p.aberta === undefined) return <PainelVazio />;
  if (p.aberta.tipo === "agente") {
    const anteriores = (p.todas ?? [])
      .filter((c) => c.tipo === "agente" && c.ultimaMensagem !== undefined)
      .toSorted(maisNovaPrimeiro);
    return (
      <ConversaDoAgente
        key={p.aberta.id}
        conversa={p.aberta}
        aoVoltar={p.aoVoltar}
        anteriores={anteriores}
        aoAbrirAnterior={p.aoAbrir}
      />
    );
  }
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
  const vazia = conversas.data?.find(
    (c) => c.tipo === "agente" && c.ultimaMensagem === undefined,
  );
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
          <ItemDoAgente
            aberta={p.aberta}
            naoLidas={doAgente?.naoLidas ?? 0}
            vazia={vazia}
            aoAbrir={p.aoAbrir}
          />
        )
      }
    />
  );
}

// conversaInicial vem de /chat?conversa=<id> (a marcação fora da pasta): abre quando a lista chega
export function TelaDoChat({
  euId,
  conversaInicial,
}: {
  euId: string;
  conversaInicial?: string;
}) {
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
      {/* a lista fica visível no desktop com qualquer conversa aberta (Thiago, 16/12/2026); só a "Tela cheia" do Caco a cobre */}
      <ListaDoChat
        aberta={aberta?.id}
        aoAbrir={setAberta}
        aoNova={() => setNova(true)}
      />
      <Direita
        aberta={aberta}
        todas={todas.data}
        euId={euId}
        aoAbrir={setAberta}
        aoVoltar={() => setAberta(undefined)}
      />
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
