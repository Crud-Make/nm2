import { cn } from "cn";
import type { ReactNode } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";

import type { ConversaChat, FiltroChat } from "../api/chat";
import { horaDaLista, iniciais, previa, rotuloNaoLidas } from "../formatacao";

const FILTROS: [FiltroChat, string][] = [
  ["todas", "Todas"],
  ["nao_lidas", "Não lidas"],
  ["grupos", "Grupos"],
  ["diretas", "Diretas"],
  ["canais", "Canais"],
];

interface Props {
  filtro: FiltroChat;
  busca: string;
  total: number;
  itens: ConversaChat[] | undefined;
  pendente: boolean;
  erro: boolean;
  aoFiltrar: (filtro: FiltroChat) => void;
  aoBuscar: (busca: string) => void;
  aoNova: () => void;
  aoTentar: () => void;
  aberta: string | undefined;
  aoAbrir: (conversa: ConversaChat) => void;
  // conversa fixada no topo (a do agente da equipe), fora dos filtros
  fixada?: ReactNode;
}

function Mais({ onClick }: { onClick: () => void }) {
  return (
    <Button
      aria-label="Nova conversa"
      className="size-8 px-0"
      onClick={onClick}
    >
      <svg
        viewBox="0 0 24 24"
        className="size-4"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        aria-hidden
      >
        <path d="M5 12h14M12 5v14" />
      </svg>
    </Button>
  );
}

function Filtros(p: {
  filtro: FiltroChat;
  aoFiltrar: (filtro: FiltroChat) => void;
}) {
  return (
    <div className="flex flex-wrap gap-1.5">
      {FILTROS.map(([valor, rotulo]) => (
        <button
          key={valor}
          type="button"
          aria-pressed={p.filtro === valor}
          className={cn(
            "h-6 rounded-full px-2.5 text-[11px] font-medium",
            p.filtro === valor
              ? "bg-primary text-primary-foreground"
              : "bg-muted text-muted-foreground",
          )}
          onClick={() => p.aoFiltrar(valor)}
        >
          {rotulo}
        </button>
      ))}
    </div>
  );
}

function Marca({ conversa }: { conversa: ConversaChat }) {
  const urgente = conversa.prioridade === "urgente";
  return (
    <span className="relative grid h-11 w-11 shrink-0 place-items-center rounded-lg bg-muted text-sm font-medium">
      {conversa.tipo === "direta"
        ? iniciais(conversa.nome)
        : conversa.tipo === "grupo"
          ? "G"
          : "#"}
      {conversa.prioridade !== "normal" && (
        <span
          title={urgente ? "Urgente" : "Importante"}
          className={cn(
            "absolute -top-0.5 -left-0.5 h-2.5 w-2.5 rounded-full ring-2 ring-card",
            urgente ? "bg-destructive" : "bg-atencao",
          )}
        />
      )}
    </span>
  );
}

function Contador({ total }: { total: number }) {
  if (total <= 0) return null;
  const texto = total > 99 ? "99+" : String(total);
  return (
    <span className="h-5 min-w-5 rounded-full bg-primary px-1.5 text-center text-[10px] font-bold text-primary-foreground tabular-nums">
      {texto}
    </span>
  );
}

function Item(p: {
  conversa: ConversaChat;
  aberta: boolean;
  aoAbrir: () => void;
}) {
  const c = p.conversa;
  return (
    <button
      type="button"
      aria-current={p.aberta ? "true" : undefined}
      onClick={p.aoAbrir}
      className={cn(
        "flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-left hover:bg-muted/60",
        p.aberta && "bg-muted",
      )}
    >
      <Marca conversa={c} />
      <span className="min-w-0 flex-1">
        <span className="flex items-baseline justify-between gap-2">
          <span
            className={cn(
              "truncate text-sm",
              c.naoLidas > 0 ? "font-semibold" : "font-medium",
            )}
          >
            {c.nome}
          </span>
          <span className="shrink-0 text-[11px] text-muted-foreground tabular-nums">
            {c.ultimaMensagem ? horaDaLista(c.ultimaMensagem.criadaEm) : ""}
          </span>
        </span>
        <span className="mt-0.5 flex items-center justify-between gap-2">
          <span
            className={cn(
              "truncate text-xs",
              c.naoLidas > 0 ? "text-foreground/80" : "text-muted-foreground",
            )}
          >
            {previa(c)}
          </span>
          <Contador total={c.naoLidas} />
        </span>
      </span>
    </button>
  );
}

function textoVazio(filtro: FiltroChat, busca: string): string {
  if (filtro === "todas" && busca.trim() === "")
    return "Comece uma nova conversa com sua equipe";
  return "Nenhuma conversa encontrada";
}

function Miolo(p: Props) {
  if (p.pendente) {
    return (
      <Carregando rotulo="Carregando conversas">
        <div className="space-y-2 p-2">
          <Esqueleto className="h-14" />
          <Esqueleto className="h-14" />
          <Esqueleto className="h-14" />
        </div>
      </Carregando>
    );
  }
  if (p.erro || p.itens === undefined) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as conversas. Tente de novo."
        aoTentar={p.aoTentar}
      />
    );
  }
  if (p.itens.length === 0) {
    return <EstadoVazio titulo={textoVazio(p.filtro, p.busca)} />;
  }
  return (
    <div className="flex-1 space-y-0.5 overflow-y-auto p-2">
      {p.itens.map((conversa) => (
        <Item
          key={conversa.id}
          conversa={conversa}
          aberta={conversa.id === p.aberta}
          aoAbrir={() => p.aoAbrir(conversa)}
        />
      ))}
    </div>
  );
}

export function Lista(p: Props) {
  return (
    <aside
      className={cn(
        "h-full min-h-0 w-full flex-col border-r md:flex md:w-72 md:shrink-0",
        p.aberta === undefined ? "flex" : "hidden",
      )}
    >
      <div className="space-y-3 border-b p-3.5">
        <div className="flex items-center justify-between">
          <h1 className="flex items-center gap-2 text-base font-semibold">
            Chat
            {p.total > 0 && (
              <span className="text-sm tabular-nums">
                {p.total}
                <span className="sr-only"> {rotuloNaoLidas(p.total)}</span>
              </span>
            )}
          </h1>
          <Mais onClick={p.aoNova} />
        </div>
        <Input
          aria-label="Buscar conversas"
          placeholder="Buscar conversas..."
          value={p.busca}
          onChange={(e) => p.aoBuscar(e.target.value)}
        />
        <Filtros filtro={p.filtro} aoFiltrar={p.aoFiltrar} />
      </div>
      {p.fixada}
      <Miolo {...p} />
    </aside>
  );
}
