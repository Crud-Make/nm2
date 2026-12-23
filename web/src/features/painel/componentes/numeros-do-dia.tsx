import { cn } from "cn";

import { Icone, type NomeDoIcone } from "./icones";
import type { Filtro, Numeros } from "./minhas-pendencias-modelo";
import "./painel-pessoal.css";

interface Numero {
  filtro: Filtro;
  icone: NomeDoIcone;
  rotulo: string;
  valor: number;
  legenda: string;
  alerta: boolean;
}

function plural(n: number, um: string, varios: string): string {
  return `${n} ${n === 1 ? um : varios}`;
}

function quatro(n: Numeros): Numero[] {
  return [
    {
      filtro: "prazos",
      icone: "relogio",
      rotulo: "Prazos fatais",
      valor: n.fatais,
      legenda: n.fatais > 0 ? "Vencidos ou em até 48 h" : "Nenhum nas próximas 48 h",
      alerta: n.fatais > 0,
    },
    {
      filtro: "audiencias",
      icone: "calendario",
      rotulo: "Audiências hoje",
      valor: n.audiencias,
      legenda: n.audiencias > 0 ? "Na sua agenda de hoje" : "Agenda de hoje livre",
      alerta: false,
    },
    {
      filtro: "documentos",
      icone: "documento",
      rotulo: "Documentos faltando",
      valor: n.documentos,
      legenda: n.pastas > 0 ? `Em ${plural(n.pastas, "pasta", "pastas")}` : "Pastas completas",
      alerta: false,
    },
    {
      filtro: "tarefas",
      icone: "tarefa",
      rotulo: "Tarefas abertas",
      valor: n.tarefas,
      legenda: n.tarefas > 0 ? `${n.tarefasComPrazo} com prazo` : "Nenhuma aberta",
      alerta: false,
    },
  ];
}

function Selo({ n }: { n: Numero }) {
  return (
    <span
      className={cn(
        "hidden size-8 shrink-0 place-items-center rounded-lg sm:grid",
        n.alerta ? "bg-destructive/10 text-destructive" : "icone-azul",
      )}
    >
      <Icone nome={n.icone} className="size-4" />
    </span>
  );
}

// ~72 px: ícone, rótulo com a legenda logo abaixo, e o número à direita
function CartaoDeNumero(p: {
  n: Numero;
  ativo: boolean;
  carregando: boolean;
  aoClicar: () => void;
}) {
  const { n } = p;
  return (
    <button
      type="button"
      aria-pressed={p.ativo}
      aria-label={`${n.rotulo}: ${p.carregando ? "carregando" : n.valor}`}
      onClick={p.aoClicar}
      className="numero-dia flex min-h-[72px] min-w-0 items-center gap-3 rounded-lg px-3 py-2.5 text-left focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
    >
      <Selo n={n} />
      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
        <span className="truncate text-[13px] leading-tight font-medium text-texto-2">
          {n.rotulo}
        </span>
        <span
          className={cn(
            "truncate text-xs leading-snug",
            n.alerta ? "font-medium text-destructive" : "text-muted-foreground",
          )}
        >
          {p.carregando ? "Carregando" : n.legenda}
        </span>
      </span>
      <span
        className={cn(
          "shrink-0 text-[26px] leading-none font-semibold tabular-nums",
          n.alerta ? "text-destructive" : "numero-valor",
        )}
      >
        {p.carregando ? "–" : n.valor}
      </span>
    </button>
  );
}

// spec 097: quatro números iguais; clicar filtra "Minhas pendências", clicar de novo volta para Todas
export function NumerosDoDia(p: {
  numeros: Numeros;
  carregando: boolean;
  filtro: Filtro;
  aoFiltrar: (f: Filtro) => void;
}) {
  return (
    <section aria-label="Números do dia" className="grid grid-cols-2 gap-2 lg:grid-cols-4 lg:gap-3">
      {quatro(p.numeros).map((n) => (
        <CartaoDeNumero
          key={n.filtro}
          n={n}
          ativo={p.filtro === n.filtro}
          carregando={p.carregando}
          aoClicar={() => p.aoFiltrar(p.filtro === n.filtro ? "todas" : n.filtro)}
        />
      ))}
    </section>
  );
}
