import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Carregando, Esqueleto } from "@/ui/estado";

import { CartaoDeExemplo, CartaoDePendencia } from "./cartao-de-pendencia";
import {
  contar,
  FILTROS,
  montarCartoes,
  passa,
  type Cartao,
  type Filtro,
} from "./minhas-pendencias-modelo";
import { itensDoExemplo } from "./pendencias-exemplo";
import "./painel-pessoal.css";

const POR_VEZ = 9;
const GRADE = "grid gap-2 md:grid-cols-2 xl:grid-cols-3 min-[1600px]:grid-cols-4";

function BarraDeFiltro(p: {
  cartoes: readonly Cartao[];
  filtro: Filtro;
  aoFiltrar: (f: Filtro) => void;
}) {
  const contas = contar(p.cartoes);
  return (
    <div
      role="group"
      aria-label="Filtrar pendências"
      className="flex w-fit max-w-full gap-0.5 overflow-x-auto rounded-md border bg-card p-0.5"
    >
      {FILTROS.map(([valor, rotulo]) => (
        <button
          key={valor}
          type="button"
          aria-pressed={p.filtro === valor}
          onClick={() => p.aoFiltrar(valor)}
          className="filtro-pendencias flex h-7 shrink-0 items-center gap-1.5 rounded px-2.5 text-xs font-medium text-texto-2 hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
        >
          {rotulo}
          <span className="text-xs tabular-nums opacity-70">{contas[valor]}</span>
        </button>
      ))}
    </div>
  );
}

function Grade(p: { cartoes: readonly Cartao[]; hoje: string; agora: Date }) {
  const [todos, setTodos] = useState(false);
  const lista = todos ? p.cartoes : p.cartoes.slice(0, POR_VEZ);
  return (
    <>
      <ul aria-label="Pendências" className={GRADE}>
        {lista.map((c) => (
          <CartaoDePendencia key={c.chave} cartao={c} hoje={p.hoje} agora={p.agora} />
        ))}
      </ul>
      {!todos && p.cartoes.length > POR_VEZ && (
        <div className="flex justify-center">
          <Button variante="contorno" className="h-7 px-3 text-xs" onClick={() => setTodos(true)}>
            Ver todas ({p.cartoes.length})
          </Button>
        </div>
      )}
    </>
  );
}

// a prévia é lida no começo do dia: "vence hoje", nunca "Vencido"
function Exemplo({ hoje }: { hoje: string }) {
  const agora = new Date(`${hoje}T00:00:00-03:00`);
  return (
    <div className="space-y-2">
      <p className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
        <span className="rounded border border-dashed px-1.5 text-[10px] font-semibold tracking-wide uppercase">
          Exemplo
        </span>
        Assim aparece quando houver algo para você
      </p>
      <ul aria-label="Exemplo de pendências" className={`${GRADE} opacity-75`}>
        {montarCartoes(itensDoExemplo(hoje), []).map((c) => (
          <CartaoDeExemplo key={c.chave} cartao={c} hoje={hoje} agora={agora} />
        ))}
      </ul>
    </div>
  );
}

function Aviso({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-14 flex-wrap items-center justify-center gap-3 rounded-lg border border-dashed px-4 py-3 text-center text-sm text-muted-foreground">
      {children}
    </div>
  );
}

function Esqueletos() {
  return (
    <Carregando rotulo="Carregando as pendências">
      <div className={GRADE}>
        {[0, 1, 2].map((i) => (
          <Esqueleto key={i} className="h-28" />
        ))}
      </div>
    </Carregando>
  );
}

function Falha({ aoTentar }: { aoTentar: () => void }) {
  return (
    <div role="alert">
      <Aviso>
        <span className="text-destructive">Não deu para carregar as suas pendências.</span>
        <Button variante="contorno" className="h-8 px-3 text-xs" onClick={aoTentar}>
          Tentar de novo
        </Button>
      </Aviso>
    </div>
  );
}

export interface EstadoDasPendencias {
  carregando: boolean;
  erro: boolean;
  aoTentar: () => void;
}

function Lista(p: {
  cartoes: readonly Cartao[];
  estado: EstadoDasPendencias;
  filtro: Filtro;
  aoFiltrar: (f: Filtro) => void;
  hoje: string;
}) {
  const [agora] = useState(() => new Date());
  if (p.estado.carregando) return <Esqueletos />;
  if (p.estado.erro) return <Falha aoTentar={p.estado.aoTentar} />;
  if (p.cartoes.length === 0) {
    return (
      <div className="space-y-3">
        <Aviso>Tudo em dia. Nada pendente para você.</Aviso>
        <Exemplo hoje={p.hoje} />
      </div>
    );
  }
  const filtrados = p.cartoes.filter((c) => passa(c, p.filtro));
  if (filtrados.length === 0) {
    return (
      <Aviso>
        Nada neste filtro para você.
        <Button
          variante="fantasma"
          className="h-8 px-2 text-xs"
          onClick={() => p.aoFiltrar("todas")}
        >
          Ver todas
        </Button>
      </Aviso>
    );
  }
  return <Grade key={p.filtro} cartoes={filtrados} hoje={p.hoje} agora={agora} />;
}

// spec 097: só o que a pessoa logada tem para fazer (admin também), em cartões iguais, fatal primeiro
export function MinhasPendencias(p: {
  cartoes: readonly Cartao[];
  estado: EstadoDasPendencias;
  filtro: Filtro;
  aoFiltrar: (f: Filtro) => void;
  hoje: string;
  acoes: ReactNode;
}) {
  const fatais = p.cartoes.filter((c) => c.fatal).length;
  const resumo =
    p.cartoes.length === 0
      ? "Prazos, audiências, documentos e pendências das suas pastas"
      : `${p.cartoes.length} para você${fatais > 0 ? `, ${fatais} com prazo fatal` : ""}`;
  return (
    <section aria-label="Minhas pendências" className="space-y-2">
      <header className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1">
          <h2 className="coluna-titulo text-sm leading-tight font-semibold">Minhas pendências</h2>
          <p className="text-xs text-muted-foreground tabular-nums">
            {p.estado.carregando ? "Carregando" : resumo}
          </p>
          <BarraDeFiltro cartoes={p.cartoes} filtro={p.filtro} aoFiltrar={p.aoFiltrar} />
        </div>
        <div className="flex flex-wrap items-center gap-1.5">{p.acoes}</div>
      </header>
      <Lista {...p} />
    </section>
  );
}
