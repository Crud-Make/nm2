import { cn } from "cn";
import { useEffect, useRef, useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useRelerPropostasAbertas } from "../../api/agente";
import type { ConversaChat } from "../../api/chat";
import {
  useMarcarLida,
  useMensagens,
  type MensagemChat,
} from "../../api/mensagens";
import { BolhaDoAgente, NOME_DO_AGENTE, Respondendo } from "./bolha-do-agente";
import { ComposerDoAgente } from "./composer-do-agente";
import { Conectores } from "./conectores";
import { IconeDoAgente } from "./icone-do-agente";
import {
  ChaveOuvirRespostas,
  calar,
  useLerRespostaNova,
  useOuvirRespostas,
} from "./ouvir-respostas";
import { useRespondendo } from "./respondendo";

function Historico(p: {
  mensagens: MensagemChat[];
  respondendo: boolean;
  aoCorrigir: () => void;
}) {
  const caixa = useRef<HTMLDivElement>(null);
  // rola só a caixa (não a página) ao chegar mensagem nova e ao aparecer o "está respondendo"
  const alvo = p.respondendo ? "respondendo" : p.mensagens.at(-1)?.id;
  useEffect(() => {
    if (alvo !== undefined && caixa.current)
      caixa.current.scrollTop = caixa.current.scrollHeight;
  }, [alvo]);
  return (
    <div ref={caixa} className="flex-1 overflow-y-auto px-4 py-6">
      <ul className="mx-auto max-w-7xl space-y-6">
        {p.mensagens.map((m) => (
          <BolhaDoAgente key={m.id} m={m} aoCorrigir={p.aoCorrigir} />
        ))}
      </ul>
      {p.respondendo && <Respondendo />}
    </div>
  );
}

function Corpo(p: {
  q: ReturnType<typeof useMensagens>;
  mensagens: MensagemChat[];
  respondendo: boolean;
  aoCorrigir: () => void;
}) {
  if (p.q.isPending) {
    return (
      <Carregando rotulo="Carregando mensagens">
        <div className="space-y-2 p-4">
          <Esqueleto className="ml-auto h-10 w-1/2" />
          <Esqueleto className="h-16 w-2/3" />
        </div>
      </Carregando>
    );
  }
  if (p.q.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar a conversa com o agente. Tente de novo."
        aoTentar={() => void p.q.refetch()}
      />
    );
  }
  if (p.mensagens.length === 0 && !p.respondendo) {
    return <div className="flex-1" />;
  }
  return (
    <Historico
      mensagens={p.mensagens}
      respondendo={p.respondendo}
      aoCorrigir={p.aoCorrigir}
    />
  );
}

// a resposta do agente chega com a conversa aberta e contaria como não lida: marca de novo a
// cada mensagem nova do agente (a abertura já é marcada em ConversaDoAgente)
function useMarcarAoChegar(
  id: string,
  pronta: boolean,
  ultima: MensagemChat | undefined,
) {
  const marcar = useMarcarLida().mutate;
  const reler = useRelerPropostasAbertas();
  const vista = useRef<string | null | undefined>(undefined);
  const ultimaId = ultima?.id ?? null;
  const doAgente = ultima?.doAgente === true;
  useEffect(() => {
    if (!pronta) return;
    const anterior = vista.current;
    vista.current = ultimaId;
    if (anterior === undefined || anterior === ultimaId || !doAgente) return;
    marcar(id);
    reler();
  }, [id, pronta, ultimaId, doAgente, marcar, reler]);
}

function Miolo({ id, ouvir }: { id: string; ouvir: boolean }) {
  const q = useMensagens(id);
  const [texto, setTexto] = useState("");
  const campo = useRef<HTMLTextAreaElement>(null);
  const paginas = q.data?.pages;
  const mensagens = paginas
    ? paginas.toReversed().flatMap((pg) => pg.itens)
    : [];
  const espera = useRespondendo(mensagens);
  useMarcarAoChegar(id, q.isSuccess, mensagens.at(-1));
  useLerRespostaNova(ouvir, q.isSuccess, mensagens.at(-1));
  return (
    <>
      <Corpo
        q={q}
        mensagens={mensagens}
        respondendo={espera.respondendo}
        aoCorrigir={() => campo.current?.focus()}
      />
      <ComposerDoAgente
        ref={campo}
        id={id}
        texto={texto}
        aoEscrever={setTexto}
        aoEnviar={espera.aoEnviar}
        aoGravar={calar}
      />
    </>
  );
}

function Anteriores(p: {
  lista: ConversaChat[];
  aberta: string;
  aoAbrir: (c: ConversaChat) => void;
}) {
  const [aberto, setAberto] = useState(false);
  return (
    <div className="relative">
      <Button
        variante="contorno"
        className="h-8 px-3 text-xs"
        onClick={() => setAberto(!aberto)}
      >
        Conversas anteriores
      </Button>
      {aberto && (
        <ul className="absolute right-0 z-20 mt-1 max-h-80 w-72 overflow-y-auto rounded-md border bg-background p-1 shadow-md">
          {p.lista.length === 0 && (
            <li className="px-2 py-1.5 text-xs text-muted-foreground">
              Nenhuma conversa anterior.
            </li>
          )}
          {p.lista.map((c) => (
            <li key={c.id}>
              <button
                type="button"
                aria-current={c.id === p.aberta ? "true" : undefined}
                className={cn(
                  "block w-full truncate rounded px-2 py-1.5 text-left text-xs hover:bg-muted",
                  c.id === p.aberta && "bg-muted",
                )}
                onClick={() => {
                  setAberto(false);
                  p.aoAbrir(c);
                }}
              >
                {c.ultimaMensagem?.texto || c.nome}
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

// a conversa só da pessoa com o agente: sem participantes nem detalhes (spec 057, decisão 1)
// menu: no app do celular o botão da esquerda abre a lista de conversas em vez de voltar
export function ConversaDoAgente(p: {
  conversa: ConversaChat;
  aoVoltar: () => void;
  menu?: boolean;
  anteriores?: ConversaChat[];
  aoAbrirAnterior?: (c: ConversaChat) => void;
}) {
  const marcar = useMarcarLida().mutate;
  const marcada = useRef<string | null>(null);
  const ouvir = useOuvirRespostas();
  useEffect(() => {
    if (marcada.current === p.conversa.id) return;
    marcada.current = p.conversa.id;
    marcar(p.conversa.id);
  }, [p.conversa.id, marcar]);
  const [cheia, setCheia] = useState(false);
  useEffect(() => {
    if (!cheia) return;
    const sair = (e: KeyboardEvent) => e.key === "Escape" && setCheia(false);
    window.addEventListener("keydown", sair);
    return () => window.removeEventListener("keydown", sair);
  }, [cheia]);
  return (
    <section
      aria-label={NOME_DO_AGENTE}
      className={cn(
        "flex min-h-0 min-w-0 flex-1 flex-col",
        cheia && "fixed inset-0 z-50 bg-background",
      )}
    >
      <header className="flex items-center gap-2 px-3 py-2">
        <Button
          variante="contorno"
          className="h-8 px-3 text-xs"
          aria-label={p.menu ? "Abrir conversas" : undefined}
          onClick={p.aoVoltar}
        >
          {p.menu ? "☰" : "Voltar"}
        </Button>
        {!p.menu && <IconeDoAgente className="size-5 text-muted-foreground" />}
        <div className="min-w-0">
          <h2 className="w-fit rounded-md bg-white px-1.5 py-0.5">
            <img src="/caco.webp" alt="Caco" className="h-5 w-auto" />
          </h2>
          <p className="truncate text-xs text-muted-foreground">
            Inteligência Raiz
          </p>
        </div>
        <ChaveOuvirRespostas ligado={ouvir.ligado} aoTrocar={ouvir.trocar} />
        {p.anteriores && p.aoAbrirAnterior && (
          <Anteriores
            lista={p.anteriores}
            aberta={p.conversa.id}
            aoAbrir={p.aoAbrirAnterior}
          />
        )}
        <Conectores />
        <Button
          variante="contorno"
          className="hidden h-8 px-3 text-xs md:inline-flex"
          onClick={() => setCheia(!cheia)}
        >
          {cheia ? "Sair da tela cheia" : "Tela cheia"}
        </Button>
      </header>
      <Miolo key={p.conversa.id} id={p.conversa.id} ouvir={ouvir.ligado} />
    </section>
  );
}
