import { cn } from "cn";
import { useEffect, useRef, useState } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useQueryClient } from "@tanstack/react-query";

import {
  chaveDaConversa,
  useNovaConversaDoAgente,
  useRelerPropostasAbertas,
} from "../../api/agente";
import type { ConversaChat } from "../../api/chat";
import { useSair } from "../../api/painel";
import { useMarcarLida, useMensagens, type MensagemChat } from "../../api/mensagens";
import { BolhaDoAgente, NOME_DO_AGENTE, Respondendo } from "./bolha-do-agente";
import { ComposerDoAgente } from "./composer-do-agente";
import { Conectores } from "./conectores";
import { ConversaPorVoz } from "./conversa-por-voz";
import { IconeDoAgente } from "./icone-do-agente";
import { LogoDoCaco } from "./marca-do-caco";
import { calar, useLerRespostaNova, useOuvirRespostas } from "./ouvir-respostas";
import { PainelDoCaco } from "./painel-do-caco";
import { useParcial, useRespondendo } from "./respondendo";

function Historico(p: {
  mensagens: MensagemChat[];
  respondendo: boolean;
  parcial?: string;
  aoCorrigir: () => void;
}) {
  const caixa = useRef<HTMLDivElement>(null);
  // rola só a caixa (não a página) ao chegar mensagem nova e ao aparecer o "está respondendo"
  const alvo = p.respondendo ? `respondendo${p.parcial ?? ""}` : p.mensagens.at(-1)?.id;
  useEffect(() => {
    if (alvo !== undefined && caixa.current) caixa.current.scrollTop = caixa.current.scrollHeight;
  }, [alvo]);
  return (
    <div ref={caixa} className="cc-rolagem flex-1 overflow-y-auto px-4 py-6">
      <ul className="mx-auto max-w-3xl">
        {p.mensagens.map((m, i) => {
          const seguida = i > 0 && p.mensagens[i - 1]?.doAgente === m.doAgente;
          return (
            <BolhaDoAgente
              key={m.id}
              m={m}
              aoCorrigir={p.aoCorrigir}
              seguida={seguida && m.doAgente === true}
              className={i === 0 ? undefined : seguida ? "mt-2" : "mt-5"}
            />
          );
        })}
      </ul>
      {p.respondendo && <Respondendo texto={p.parcial} />}
    </div>
  );
}

function Corpo(p: {
  q: ReturnType<typeof useMensagens>;
  mensagens: MensagemChat[];
  respondendo: boolean;
  parcial?: string;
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
  if (p.q.isLoadingError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar a conversa com o agente. Tente de novo."
        aoTentar={() => void p.q.refetch()}
      />
    );
  }
  if (p.mensagens.length === 0 && !p.respondendo) {
    return (
      <div className="flex flex-1 items-center justify-center">
        <img
          src="/caco.webp"
          alt=""
          aria-hidden="true"
          className="pointer-events-none size-56 object-contain opacity-10 select-none"
        />
      </div>
    );
  }
  return (
    <>
      <AvisoDeFalha consulta={p.q} />
      <Historico
        mensagens={p.mensagens}
        respondendo={p.respondendo}
        parcial={p.parcial}
        aoCorrigir={p.aoCorrigir}
      />
    </>
  );
}

// a resposta do agente chega com a conversa aberta e contaria como não lida: marca de novo a
// cada mensagem nova do agente (a abertura já é marcada em ConversaDoAgente)
function useMarcarAoChegar(id: string, pronta: boolean, ultima: MensagemChat | undefined) {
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

function Miolo({
  id,
  ouvir,
  aoVoz,
  aoPensar,
}: {
  id: string;
  ouvir: boolean;
  aoVoz: () => void;
  aoPensar: (v: boolean) => void;
}) {
  const q = useMensagens(id);
  const [texto, setTexto] = useState("");
  const campo = useRef<HTMLTextAreaElement>(null);
  const paginas = q.data?.pages;
  const mensagens = paginas ? paginas.toReversed().flatMap((pg) => pg.itens) : [];
  const espera = useRespondendo(mensagens);
  const parcial = useParcial(id, espera.respondendo);
  const qcParcial = useQueryClient();
  // a logo do cabeçalho "pensa" junto com o "Caco está pensando…"
  useEffect(() => aoPensar(espera.respondendo), [aoPensar, espera.respondendo]);
  useMarcarAoChegar(id, q.isSuccess, mensagens.at(-1));
  useLerRespostaNova(ouvir, q.isSuccess, mensagens.at(-1));
  return (
    <>
      <Corpo
        q={q}
        mensagens={mensagens}
        respondendo={espera.respondendo}
        parcial={parcial}
        aoCorrigir={() => campo.current?.focus()}
      />
      <ComposerDoAgente
        ref={campo}
        id={id}
        texto={texto}
        aoEscrever={setTexto}
        aoEnviar={(m) => {
          // o parcial da resposta anterior não vaza para a próxima
          qcParcial.removeQueries({ queryKey: ["chat", "parcial", id] });
          espera.aoEnviar(m);
        }}
        aoGravar={calar}
        aoVoz={aoVoz}
      />
    </>
  );
}

// menu do Caco no canto do cabeçalho: junta as ações da conversa (Thiago, 16/12/2026)
export const BOTAO_ICONE =
  "grid size-8 shrink-0 place-items-center rounded-md border border-input bg-card text-muted-foreground transition-colors hover:bg-pairar hover:text-foreground";

export function IconePainel() {
  return <Icone d={ICONES.lateral} />;
}

const ICONES = {
  menu: "M5 12h.01M12 12h.01M19 12h.01",
  lateral: "M4 5h16v14H4zM9 5v14",
  nova: "M12 5v14M5 12h14",
  anteriores: "M12 8v4l3 2M3 12a9 9 0 1 0 3-6.7L3 8M3 3v5h5",
  painel: "M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18Zm0 5v4m0 4h.01",
  voz: "M12 3a3 3 0 0 0-3 3v6a3 3 0 0 0 6 0V6a3 3 0 0 0-3-3ZM5 11a7 7 0 0 0 14 0M12 18v3",
  check: "m5 12 5 5 9-10",
  seta: "m9 6 6 6-6 6",
  limpar: "M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3",
} as const;

function Icone(p: { d: string; className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      className={cn("size-4 shrink-0", p.className)}
      fill="none"
      stroke="currentColor"
      strokeWidth="1.75"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d={p.d} />
    </svg>
  );
}

const ITEM =
  "flex w-full items-center gap-2.5 rounded-lg px-2.5 py-2 text-left text-sm outline-none hover:bg-muted focus-visible:bg-muted disabled:opacity-50";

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
  const area = useRef<HTMLDivElement>(null);
  const painel = useRef<HTMLDivElement>(null);
  const botao = useRef<HTMLButtonElement>(null);
  const nova = useNovaConversaDoAgente();
  const fechar = () => (
    setAberto(false),
    setAnteriores(false),
    setLimpar(false),
    botao.current?.focus()
  );
  const [limpar, setLimpar] = useState(false);
  const sair = useSair(p.aberta);
  const qc = useQueryClient();
  // sem rota de apagar só as mensagens: sai da conversa e abre uma nova vazia (a memória do Caco fica)
  const confirmarLimpar = () =>
    sair.mutate(undefined, {
      onSuccess: () =>
        nova.mutate(undefined, {
          onSuccess: (c) => {
            fechar();
            void qc.invalidateQueries({ queryKey: chaveDaConversa });
            p.aoAbrir?.(c);
          },
        }),
    });

  useEffect(() => {
    if (!aberto) return;
    painel.current?.querySelector<HTMLElement>("[role^=menuitem]")?.focus();
    const fora = (e: PointerEvent) => {
      if (e.target instanceof Node && !area.current?.contains(e.target))
        (setAberto(false), setAnteriores(false));
    };
    document.addEventListener("pointerdown", fora);
    return () => document.removeEventListener("pointerdown", fora);
  }, [aberto]);

  // setas, Home/End e Esc, como num menu nativo
  const teclas = (e: React.KeyboardEvent) => {
    if (e.key === "Escape" || e.key === "Tab") return fechar();
    const itens = [
      ...(painel.current?.querySelectorAll<HTMLElement>("[role^=menuitem]:not(:disabled)") ?? []),
    ];
    const i = itens.indexOf(document.activeElement as HTMLElement);
    const alvo = { ArrowDown: i + 1, ArrowUp: i - 1, Home: 0, End: itens.length - 1 }[e.key];
    if (alvo === undefined || itens.length === 0) return;
    e.preventDefault();
    itens[(alvo + itens.length) % itens.length]?.focus();
  };

  return (
    <div ref={area} className="relative ml-auto">
      <button
        ref={botao}
        type="button"
        title="Menu do Caco"
        aria-label="Menu do Caco"
        aria-haspopup="menu"
        aria-expanded={aberto}
        onClick={() => (aberto ? fechar() : setAberto(true))}
        className="grid size-8 place-items-center rounded-md border border-input bg-card text-muted-foreground transition-colors hover:bg-pairar hover:text-foreground aria-expanded:bg-muted aria-expanded:text-foreground"
      >
        <Icone d={ICONES.menu} className="stroke-[3]" />
      </button>
      {aberto && (
        <div
          ref={painel}
          role="menu"
          aria-label="Menu do Caco"
          onKeyDown={teclas}
          className="absolute top-full right-0 z-30 mt-1.5 w-60 rounded-xl border bg-card p-1 text-foreground shadow-lg"
        >
          {p.aoAbrir && (
            <button
              type="button"
              role="menuitem"
              className={ITEM}
              disabled={nova.isPending}
              onClick={() =>
                nova.mutate(undefined, {
                  onSuccess: (c) => (fechar(), p.aoAbrir?.(c)),
                })
              }
            >
              <Icone d={ICONES.nova} className="text-muted-foreground" />
              {nova.isPending ? "Abrindo…" : "Nova conversa"}
            </button>
          )}
          {nova.isError && (
            <p role="alert" className="px-2.5 py-1 text-xs text-destructive">
              Não foi possível abrir uma conversa nova. Tente de novo.
            </p>
          )}
          {p.lista && p.aoAbrir && (
            <button
              type="button"
              role="menuitem"
              aria-expanded={anteriores}
              className={ITEM}
              onClick={() => setAnteriores(!anteriores)}
            >
              <Icone d={ICONES.anteriores} className="text-muted-foreground" />
              <span className="flex-1">Conversas anteriores</span>
              <Icone
                d={ICONES.seta}
                className={cn(
                  "size-3.5 text-muted-foreground transition-transform",
                  anteriores && "rotate-90",
                )}
              />
            </button>
          )}
          {anteriores && p.lista && p.aoAbrir && (
            <div
              role="group"
              className="mx-1 mb-1 max-h-60 overflow-y-auto rounded-lg bg-muted/50 p-1"
            >
              {p.lista.length === 0 && (
                <p className="px-2.5 py-1.5 text-xs text-muted-foreground">
                  Nenhuma conversa anterior.
                </p>
              )}
              {p.lista.map((c) => (
                <button
                  key={c.id}
                  type="button"
                  role="menuitem"
                  aria-current={c.id === p.aberta ? "true" : undefined}
                  className={cn(
                    ITEM,
                    "block truncate py-1.5 text-xs",
                    c.id === p.aberta && "bg-muted font-medium",
                  )}
                  onClick={() => (fechar(), p.aoAbrir?.(c))}
                >
                  {c.ultimaMensagem?.texto || c.nome}
                </button>
              ))}
            </div>
          )}
          <button
            type="button"
            role="menuitem"
            className={ITEM}
            onClick={() => (fechar(), p.aoPainel())}
          >
            <Icone d={ICONES.painel} className="text-muted-foreground" />
            O que o Caco lembra e fez
          </button>
          <button
            type="button"
            role="menuitemcheckbox"
            aria-checked={p.ouvir}
            className={ITEM}
            onClick={() => (p.aoOuvir(!p.ouvir), fechar())}
          >
            <Icone d={ICONES.check} className={cn("text-primary", !p.ouvir && "invisible")} />
            Responder em voz
          </button>
          {limpar ? (
            <div className="space-y-2 px-2.5 py-2 text-sm">
              <p>Apagar as mensagens desta conversa? A memória do Caco continua.</p>
              {(sair.isError || nova.isError) && (
                <p role="alert" className="text-xs text-destructive">
                  Não foi possível limpar. Tente de novo.
                </p>
              )}
              <div className="flex justify-end gap-2">
                <Button
                  variante="contorno"
                  className="h-7 px-2.5 text-xs"
                  onClick={() => setLimpar(false)}
                >
                  Cancelar
                </Button>
                <Button
                  className="h-7 px-2.5 text-xs"
                  role="menuitem"
                  disabled={sair.isPending || nova.isPending}
                  onClick={confirmarLimpar}
                >
                  {sair.isPending || nova.isPending ? "Limpando…" : "Apagar"}
                </Button>
              </div>
            </div>
          ) : (
            <button type="button" role="menuitem" className={ITEM} onClick={() => setLimpar(true)}>
              <Icone d={ICONES.limpar} className="text-muted-foreground" />
              Limpar conversa
            </button>
          )}
          <hr className="my-1 border-border" />
          <button
            type="button"
            role="menuitem"
            className={ITEM}
            onClick={() => (fechar(), p.aoVoz())}
          >
            <Icone d={ICONES.voz} className="text-muted-foreground" />
            Conversar por voz
          </button>
        </div>
      )}
    </div>
  );
}

// filete fino sob o cabeçalho com as três cores da logo, em blocos (sem degradê)
function Filete() {
  return (
    <div aria-hidden className="flex h-0.5 shrink-0">
      <span className="flex-[6] bg-(--cc-azul)" />
      <span className="flex-[2.5] bg-(--cc-verde)" />
      <span className="flex-[1.5] bg-(--cc-laranja)" />
    </div>
  );
}

// a conversa só da pessoa com o agente: sem participantes nem detalhes (spec 057, decisão 1)
// menu: no app do celular o botão da esquerda abre a lista de conversas em vez de voltar
export function ConversaDoAgente(p: {
  conversa: ConversaChat;
  aoVoltar: () => void;
  menu?: boolean;
  // tela larga com a coluna fixa à vista: o botão de reabrir só aparece no celular
  listaAberta?: boolean;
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
  const [pensando, setPensando] = useState(false);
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
        "cc-tela flex min-h-0 min-w-0 flex-1 flex-col bg-background",
        cheia && "fixed inset-0 z-50 bg-background",
      )}
    >
      <header className="flex h-14 shrink-0 items-center gap-2 px-3">
        {p.menu ? (
          <button
            type="button"
            title="Mostrar as conversas"
            aria-label="Mostrar as conversas"
            onClick={p.aoVoltar}
            className={cn(BOTAO_ICONE, p.listaAberta && "md:hidden")}
          >
            <Icone d={ICONES.lateral} />
          </button>
        ) : (
          <Button variante="contorno" className="h-8 px-3 text-xs" onClick={p.aoVoltar}>
            Voltar
          </Button>
        )}
        {!p.menu && <IconeDoAgente className="size-5 text-muted-foreground" />}
        <h2 className="flex shrink-0 items-center">
          <LogoDoCaco pensando={pensando && !painel} />
        </h2>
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
      <Filete />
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
        <Miolo
          key={p.conversa.id}
          id={p.conversa.id}
          ouvir={ouvir.ligado}
          aoVoz={() => (calar(), setVoz(true))}
          aoPensar={setPensando}
        />
      )}
      {voz && <ConversaPorVoz id={p.conversa.id} aoFechar={() => setVoz(false)} />}
    </section>
  );
}
