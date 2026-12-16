import { cn } from "cn";
import { useEffect, useRef, useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import {
  useNovaConversaDoAgente,
  useRelerPropostasAbertas,
} from "../../api/agente";
import type { ConversaChat } from "../../api/chat";
import {
  useMarcarLida,
  useMensagens,
  type MensagemChat,
} from "../../api/mensagens";
import { BolhaDoAgente, NOME_DO_AGENTE, Respondendo } from "./bolha-do-agente";
import { ComposerDoAgente } from "./composer-do-agente";
import { Conectores } from "./conectores";
import { ConversaPorVoz } from "./conversa-por-voz";
import { IconeDoAgente } from "./icone-do-agente";
import {
  ChaveOuvirRespostas,
  calar,
  useLerRespostaNova,
  useOuvirRespostas,
} from "./ouvir-respostas";
import { PainelDoCaco } from "./painel-do-caco";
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
      <ul className="mx-auto max-w-3xl space-y-6">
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

// menu do Caco no canto do cabeçalho: junta as ações da conversa (Thiago, 16/12/2026)
function MenuDoCaco(p: {
  lista?: ConversaChat[];
  aberta: string;
  aoAbrir?: (c: ConversaChat) => void;
  ouvir: boolean;
  aoOuvir: (v: boolean) => void;
  aoPainel: () => void;
  aoVoz: () => void;
}) {
  const [aberto, setAberto] = useState(false);
  const [anteriores, setAnteriores] = useState(false);
  const nova = useNovaConversaDoAgente();
  const fechar = () => (setAberto(false), setAnteriores(false));
  const item =
    "block w-full truncate rounded px-2 py-1.5 text-left text-xs hover:bg-muted disabled:opacity-50";
  return (
    <div className="relative ml-auto">
      <Button
        variante="contorno"
        className="h-8 px-2"
        aria-label="Menu do Caco"
        aria-haspopup="menu"
        aria-expanded={aberto}
        onClick={() => (aberto ? fechar() : setAberto(true))}
      >
        <svg viewBox="0 0 24 24" className="size-4" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
          <path d="M4 6h16M4 12h16M4 18h16" />
        </svg>
      </Button>
      {aberto && (
        <div
          role="menu"
          aria-label="Menu do Caco"
          onKeyDown={(e) => e.key === "Escape" && fechar()}
          className="absolute right-0 z-20 mt-1 w-72 rounded-md border bg-background p-1 shadow-md"
        >
          {p.aoAbrir && (
            <button
              type="button"
              role="menuitem"
              className={item}
              disabled={nova.isPending}
              onClick={() =>
                nova.mutate(undefined, {
                  onSuccess: (c) => (fechar(), p.aoAbrir?.(c)),
                })
              }
            >
              Nova conversa
            </button>
          )}
          {nova.isError && (
            <p role="alert" className="px-2 py-1 text-xs text-destructive">
              Não foi possível abrir uma conversa nova. Tente de novo.
            </p>
          )}
          {p.lista && p.aoAbrir && (
            <button
              type="button"
              role="menuitem"
              aria-expanded={anteriores}
              className={item}
              onClick={() => setAnteriores(!anteriores)}
            >
              Conversas anteriores
            </button>
          )}
          {anteriores && p.lista && p.aoAbrir && (
            <ul className="max-h-60 overflow-y-auto border-y py-1 pl-2">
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
                    className={cn(item, c.id === p.aberta && "bg-muted")}
                    onClick={() => (fechar(), p.aoAbrir?.(c))}
                  >
                    {c.ultimaMensagem?.texto || c.nome}
                  </button>
                </li>
              ))}
            </ul>
          )}
          <button
            type="button"
            role="menuitem"
            className={item}
            onClick={() => (fechar(), p.aoPainel())}
          >
            O que o Caco lembra e fez
          </button>
          <div className="px-2 py-1.5">
            <ChaveOuvirRespostas ligado={p.ouvir} aoTrocar={p.aoOuvir} />
          </div>
          <button
            type="button"
            role="menuitem"
            className={item}
            onClick={() => (fechar(), p.aoVoz())}
          >
            Conversar por voz
          </button>
        </div>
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
  const [painel, setPainel] = useState(false);
  const [voz, setVoz] = useState(false);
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
        <MenuDoCaco
          lista={p.anteriores}
          aberta={p.conversa.id}
          aoAbrir={p.aoAbrirAnterior}
          ouvir={ouvir.ligado}
          aoOuvir={ouvir.trocar}
          aoPainel={() => setPainel(true)}
          aoVoz={() => (calar(), setVoz(true))}
        />
        <Conectores />
        <Button
          variante="contorno"
          className="hidden h-8 px-3 text-xs md:inline-flex"
          onClick={() => setCheia(!cheia)}
        >
          {cheia ? "Sair da tela cheia" : "Tela cheia"}
        </Button>
      </header>
      {painel ? (
        <div className="flex min-h-0 flex-1 flex-col">
          <Button
            variante="contorno"
            className="mx-4 h-8 w-fit px-3 text-xs"
            onClick={() => setPainel(false)}
          >
            Voltar à conversa
          </Button>
          <PainelDoCaco />
        </div>
      ) : (
        <Miolo key={p.conversa.id} id={p.conversa.id} ouvir={ouvir.ligado} />
      )}
      {voz && <ConversaPorVoz id={p.conversa.id} aoFechar={() => setVoz(false)} />}
    </section>
  );
}
