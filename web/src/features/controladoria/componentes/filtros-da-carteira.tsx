import { cn } from "cn";
import { useState, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useAreas, useEquipe } from "../api/clientes";
import { LISTA_DE_STATUS, STATUS, type Area, type Status } from "../estilos";
import { Icone } from "./icones";

export interface Filtros {
  area?: Area;
  status?: Status;
  advogado?: string;
  estagiario?: string;
}

export const SELECAO =
  "h-8 w-full rounded-md border border-input bg-card px-2 text-xs focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none";

export function contarFiltros(f: Filtros) {
  return [f.area, f.status, f.advogado, f.estagiario].filter(
    (v) => v !== undefined,
  ).length;
}

export function CampoDeBusca({
  valor,
  aoMudar,
}: {
  valor: string;
  aoMudar: (b: string) => void;
}) {
  return (
    <div className="relative w-full sm:w-80">
      <Icone
        nome="busca"
        classe="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground"
      />
      <Input
        type="search"
        name="busca"
        aria-label="Pesquisar pastas"
        placeholder="Pesquisar por nome, CPF, contrato ou telefone…"
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
        className="h-8 rounded-md pr-8 pl-8 text-[13px]"
      />
      {valor !== "" && (
        <button
          type="button"
          aria-label="Limpar busca"
          onClick={() => aoMudar("")}
          className="absolute top-1/2 right-2.5 -translate-y-1/2 text-muted-foreground hover:text-foreground"
        >
          <Icone nome="fechar" classe="size-3.5" />
        </button>
      )}
    </div>
  );
}

// quantas pastas cada área tem na lista carregada (spec 071, cenário 7; ControladoriaPage.tsx:335-337)
export interface ContagemDeAreas {
  total: number;
  porArea: Map<string, number>;
}

interface PropsDosFiltros {
  filtros: Filtros;
  aoMudar: (f: Filtros) => void;
  contagem: ContagemDeAreas | undefined;
}

export function BotaoDeFiltros({
  filtros,
  aoMudar,
  contagem,
}: PropsDosFiltros) {
  const [aberto, setAberto] = useState(false);
  const ativos = contarFiltros(filtros);
  return (
    <div className="relative shrink-0">
      <Button
        variante="contorno"
        aria-expanded={aberto}
        onClick={() => setAberto((a) => !a)}
        className={cn(
          "h-8 gap-1.5 rounded-full px-3",
          ativos > 0 && "border-primary/50 text-primary",
        )}
      >
        <Icone nome="filtros" classe="size-3.5" />
        <span className="hidden text-xs font-medium sm:inline">Filtros</span>
        {ativos > 0 && (
          <span className="grid h-4 min-w-4 place-items-center rounded-full bg-primary px-1 text-[10px] font-bold text-primary-foreground tabular-nums">
            {ativos}
          </span>
        )}
      </Button>
      {aberto && (
        <PainelDeFiltros
          filtros={filtros}
          aoMudar={aoMudar}
          contagem={contagem}
        />
      )}
    </div>
  );
}

const comConta = (rotulo: string, n: number | undefined) =>
  n === undefined ? rotulo : `${rotulo} (${n})`;

function PainelDeFiltros({ filtros, aoMudar, contagem }: PropsDosFiltros) {
  const { data: equipe = [] } = useEquipe();
  const { data: areas = [] } = useAreas();
  const mudar = (mudanca: Partial<Filtros>) =>
    aoMudar({ ...filtros, ...mudanca });
  const pessoas = equipe.map((p) => ({ valor: p.id, rotulo: p.nome }));
  return (
    <div className="absolute left-0 z-20 mt-1 w-72 space-y-2.5 rounded-lg border bg-card p-3 shadow-lg">
      <TopoDoPainel
        ativos={contarFiltros(filtros) > 0}
        aoLimpar={() => aoMudar({})}
      />
      <Selecao
        rotulo="Área jurídica"
        todos={comConta("Todas as áreas", contagem?.total)}
        valor={filtros.area}
        opcoes={areas.map((a) => ({
          valor: a.chave,
          rotulo: comConta(
            a.rotulo,
            contagem && (contagem.porArea.get(a.chave) ?? 0),
          ),
        }))}
        aoMudar={(v) => mudar({ area: v })}
      />
      {(["advogado", "estagiario"] as const).map((papel) => (
        <Selecao
          key={papel}
          rotulo={
            papel === "advogado"
              ? "Advogado responsável"
              : "Estagiário responsável"
          }
          todos="Todos"
          valor={filtros[papel]}
          opcoes={pessoas}
          aoMudar={(v) => mudar({ [papel]: v })}
        />
      ))}
      <Selecao
        rotulo="Status"
        todos="Todos os status"
        valor={filtros.status}
        opcoes={OPCOES_DE_STATUS}
        aoMudar={(v) =>
          mudar({ status: LISTA_DE_STATUS.find((st) => st === v) })
        }
      />
    </div>
  );
}

const OPCOES_DE_STATUS = LISTA_DE_STATUS.map((st) => ({
  valor: st,
  rotulo: STATUS[st].rotulo,
}));

interface PropsDaSelecao {
  rotulo: string;
  todos: string;
  valor: string | undefined;
  opcoes: { valor: string; rotulo: string }[];
  aoMudar: (valor: string | undefined) => void;
}

function Selecao({ rotulo, todos, valor, opcoes, aoMudar }: PropsDaSelecao) {
  return (
    <Campo rotulo={rotulo}>
      <select
        className={SELECAO}
        value={valor ?? ""}
        onChange={(e) =>
          aoMudar(e.target.value === "" ? undefined : e.target.value)
        }
      >
        <option value="">{todos}</option>
        {opcoes.map((o) => (
          <option key={o.valor} value={o.valor}>
            {o.rotulo}
          </option>
        ))}
      </select>
    </Campo>
  );
}

function Campo({ rotulo, children }: { rotulo: string; children: ReactNode }) {
  return (
    <label className="block space-y-1">
      <span className="text-[11px] text-muted-foreground">{rotulo}</span>
      {children}
    </label>
  );
}

function TopoDoPainel({
  ativos,
  aoLimpar,
}: {
  ativos: boolean;
  aoLimpar: () => void;
}) {
  return (
    <div className="flex items-center justify-between">
      <span className="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
        Filtrar pastas
      </span>
      {ativos && (
        <button
          type="button"
          onClick={aoLimpar}
          className="text-[11px] text-primary hover:underline"
        >
          Limpar
        </button>
      )}
    </div>
  );
}
