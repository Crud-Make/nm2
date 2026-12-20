import { cn } from "cn";

import type { ConversaChat } from "../../api/chat";
import { useSair } from "../../api/painel";
import { BOTAO_ICONE, IconePainel } from "./conversa-do-agente";

const FUSO = "America/Sao_Paulo";
const DIA = new Intl.DateTimeFormat("en-CA", {
  timeZone: FUSO,
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
});
const HORA = new Intl.DateTimeFormat("pt-BR", {
  timeZone: FUSO,
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});
const CURTA = new Intl.DateTimeFormat("pt-BR", {
  timeZone: FUSO,
  day: "2-digit",
  month: "2-digit",
});

// dias inteiros entre a data e hoje, no fuso do escritório
function diasAtras(iso: string, agora: Date) {
  const dia = (d: Date) => Date.parse(DIA.format(d));
  return Math.round((dia(agora) - dia(new Date(iso))) / 86_400_000);
}

const GRUPOS = [
  { nome: "Hoje", ate: 0, cor: "bg-(--cc-verde)" },
  { nome: "Ontem", ate: 1, cor: "bg-(--cc-laranja)" },
  { nome: "Últimos 7 dias", ate: 7, cor: "bg-(--cc-azul)" },
  { nome: "Mais antigas", ate: Infinity, cor: "bg-(--cc-couro)" },
] as const;

const quando = (c: ConversaChat) => c.atualizadaEm ?? c.criadaEm;

// a lista já vem da mais nova para a mais antiga; separa por Hoje, Ontem, 7 dias e o resto
export function agruparPorData(conversas: ConversaChat[], agora = new Date()) {
  return GRUPOS.map((g, i) => {
    const depois = GRUPOS[i - 1]?.ate ?? -Infinity;
    const itens = conversas.filter((c) => {
      const d = diasAtras(quando(c), agora);
      return d <= g.ate && d > depois;
    });
    return { ...g, itens };
  }).filter((g) => g.itens.length > 0);
}

export function horaDoItem(iso: string, agora = new Date()) {
  return diasAtras(iso, agora) === 0 ? HORA.format(new Date(iso)) : CURTA.format(new Date(iso));
}

// título da conversa no menu: o começo da última mensagem, como num app de IA
export function titulo(c: ConversaChat) {
  const texto = c.ultimaMensagem?.texto.trim();
  return texto ? texto.slice(0, 60) : "Conversa nova";
}

const LIXEIRA = "M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3";

export function HistoricoDoCaco(p: {
  conversas: ConversaChat[];
  aberta: string;
  aoAbrir: (c: ConversaChat) => void;
  aoApagar: (c: ConversaChat) => void;
  aoNova: () => void;
  criando: boolean;
  aoRecolher: () => void;
}) {
  const grupos = agruparPorData(p.conversas);
  return (
    <nav aria-label="Conversas" className="flex h-full flex-col">
      <div className="flex items-center gap-2 px-3 pt-3 pb-2">
        <h2 className="flex-1 pl-1 text-sm font-semibold text-(--cc-titulo)">Conversas</h2>
        <button
          type="button"
          title="Esconder as conversas"
          aria-label="Esconder as conversas"
          onClick={p.aoRecolher}
          className={BOTAO_ICONE}
        >
          <IconePainel />
        </button>
      </div>
      <div className="px-3 pb-3">
        <button
          type="button"
          onClick={p.aoNova}
          disabled={p.criando}
          className="flex h-9 w-full items-center justify-center gap-2 rounded-lg bg-(--cc-azul) px-3 text-sm font-medium text-white transition-colors hover:bg-(--cc-azul-forte) focus-visible:ring-2 focus-visible:ring-(--cc-laranja) focus-visible:outline-none disabled:opacity-60"
        >
          <span aria-hidden className="text-base leading-none">
            +
          </span>
          {p.criando ? "Abrindo…" : "Nova conversa"}
        </button>
      </div>
      <div className="cc-rolagem min-h-0 flex-1 overflow-y-auto border-t border-border/70 px-2 pt-2 pb-3">
        {grupos.length === 0 && (
          <p className="px-3 py-2 text-xs text-muted-foreground">Nenhuma conversa ainda.</p>
        )}
        {grupos.map((g) => (
          <section key={g.nome} aria-label={g.nome} className="mt-2 first:mt-0">
            <h3 className="flex items-center gap-1.5 px-2.5 pt-1 pb-1 text-[10px] font-semibold tracking-wider text-muted-foreground uppercase">
              <span aria-hidden className={cn("size-1.5 rounded-full", g.cor)} />
              {g.nome}
            </h3>
            <ul className="space-y-0.5">
              {g.itens.map((c) => (
                <ItemDaConversa
                  key={c.id}
                  conversa={c}
                  aberta={c.id === p.aberta}
                  aoAbrir={() => p.aoAbrir(c)}
                  aoApagar={() => p.aoApagar(c)}
                />
              ))}
            </ul>
          </section>
        ))}
      </div>
    </nav>
  );
}

function ItemDaConversa(p: {
  conversa: ConversaChat;
  aberta: boolean;
  aoAbrir: () => void;
  aoApagar: () => void;
}) {
  const sair = useSair(p.conversa.id);
  const nome = titulo(p.conversa);
  const apagar = () => {
    if (!window.confirm(`Apagar a conversa "${nome}"?`)) return;
    sair.mutate(undefined, { onSuccess: p.aoApagar });
  };
  return (
    <li
      className={cn(
        "group relative flex items-center rounded-md transition-colors hover:bg-(--cc-azul-suave)",
        p.aberta && "bg-(--cc-laranja-suave) hover:bg-(--cc-laranja-suave)",
      )}
    >
      {p.aberta && (
        <span
          aria-hidden
          className="absolute inset-y-1.5 left-0 w-[3px] rounded-full bg-(--cc-laranja)"
        />
      )}
      <button
        type="button"
        aria-current={p.aberta ? "true" : undefined}
        onClick={p.aoAbrir}
        className="min-w-0 flex-1 rounded-md py-1.5 pr-1 pl-3 text-left outline-none focus-visible:ring-2 focus-visible:ring-(--cc-azul)"
      >
        <span
          className={cn(
            "block truncate text-[13px]",
            p.aberta ? "font-semibold text-foreground" : "text-texto-2",
          )}
        >
          {nome}
        </span>
        <span className="block text-[11px] text-muted-foreground tabular-nums">
          {horaDoItem(quando(p.conversa))}
        </span>
      </button>
      <button
        type="button"
        title="Apagar"
        aria-label={`Apagar a conversa ${nome}`}
        onClick={apagar}
        disabled={sair.isPending}
        className="mr-1 grid size-7 shrink-0 place-items-center rounded-md text-muted-foreground opacity-0 transition-opacity outline-none group-hover:opacity-100 hover:bg-destructive/10 hover:text-destructive focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-destructive"
      >
        <svg
          viewBox="0 0 24 24"
          className="size-3.5"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.75"
          strokeLinecap="round"
          strokeLinejoin="round"
          aria-hidden
        >
          <path d={LIXEIRA} />
        </svg>
      </button>
    </li>
  );
}
