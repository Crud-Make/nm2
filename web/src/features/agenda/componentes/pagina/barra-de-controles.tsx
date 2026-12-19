import { cn } from "cn";

import { Button } from "@/ui/button";

import { useEquipeDaAgenda, type StatusTarefa, type TipoEvento } from "../../api/eventos";
import { BaixarAgenda, Disponibilidade, HorariosLivres } from "../evento";
import { periodo, type Visao } from "./datas";
import { ROTULO_DO_TIPO } from "./rotulos";

export interface Filtros {
  tipo?: TipoEvento;
  responsavel?: string;
  status?: StatusTarefa;
}

interface Props {
  visao: Visao;
  data: Date;
  filtros: Filtros;
  aoMudarVisao: (v: Visao) => void;
  aoAndar: (sentido: 1 | -1) => void;
  aoHoje: () => void;
  aoFiltrar: (f: Filtros) => void;
  aoNovo: () => void;
  admin: boolean;
  euId: string;
}

const VISOES: [Visao, string][] = [
  ["mes", "Mês"],
  ["semana", "Semana"],
  ["lista", "Lista"],
];
const SELECT = "h-8 w-full rounded-md border border-input bg-card px-2 text-sm";

export function BarraDeControles({
  visao,
  data,
  filtros,
  aoMudarVisao,
  aoAndar,
  aoHoje,
  aoFiltrar,
  aoNovo,
  admin,
  euId,
}: Props) {
  const equipe = useEquipeDaAgenda();
  const ligados = Object.values(filtros).filter(Boolean).length;
  const unidade = visao === "semana" ? "Semana" : "Mês";
  return (
    <div className="flex flex-wrap items-center gap-2">
      <Button variante="contorno" className="h-8" onClick={aoHoje}>
        Hoje
      </Button>
      <Button
        variante="fantasma"
        className="h-8 px-2"
        aria-label={`${unidade} anterior`}
        onClick={() => aoAndar(-1)}
      >
        ‹
      </Button>
      <Button
        variante="fantasma"
        className="h-8 px-2"
        aria-label={`${unidade} seguinte`}
        onClick={() => aoAndar(1)}
      >
        ›
      </Button>
      <h2 className="text-base font-semibold first-letter:uppercase">{periodo(visao, data)}</h2>
      <div className="ml-auto flex items-center gap-2">
        <div role="group" aria-label="Visão" className="flex rounded-lg border p-0.5">
          {VISOES.map(([v, rotulo]) => (
            <button
              key={v}
              type="button"
              aria-pressed={visao === v}
              onClick={() => aoMudarVisao(v)}
              className={cn(
                "rounded-md px-3 py-1 text-sm",
                visao === v ? "bg-muted font-medium" : "text-texto-2",
              )}
            >
              {rotulo}
            </button>
          ))}
        </div>
        <details className="relative">
          <summary className="flex h-8 cursor-pointer list-none items-center rounded-lg border border-input px-3 text-sm">
            Filtros{ligados > 0 && <span className="ml-1.5 tabular-nums">({ligados})</span>}
          </summary>
          <div className="absolute right-0 z-20 mt-1 w-60 space-y-2 rounded-lg border bg-card p-3 shadow-sm">
            <label className="block text-xs text-muted-foreground">
              Tipo
              <select
                className={SELECT}
                value={filtros.tipo ?? ""}
                onChange={(e) =>
                  aoFiltrar({
                    ...filtros,
                    tipo: (e.target.value || undefined) as TipoEvento | undefined,
                  })
                }
              >
                <option value="">Todos</option>
                {(["tarefa", "reuniao", "ligacao"] as const).map((t) => (
                  <option key={t} value={t}>
                    {ROTULO_DO_TIPO[t]}
                  </option>
                ))}
              </select>
            </label>
            <label className="block text-xs text-muted-foreground">
              Responsável
              <select
                className={SELECT}
                value={filtros.responsavel ?? ""}
                onChange={(e) =>
                  aoFiltrar({ ...filtros, responsavel: e.target.value || undefined })
                }
              >
                <option value="">Toda a equipe</option>
                {equipe.data?.map((u) => (
                  <option key={u.id} value={u.id}>
                    {u.nome}
                  </option>
                ))}
              </select>
            </label>
            <label className="block text-xs text-muted-foreground">
              Situação
              <select
                className={SELECT}
                value={filtros.status ?? ""}
                onChange={(e) =>
                  aoFiltrar({
                    ...filtros,
                    status: (e.target.value || undefined) as StatusTarefa | undefined,
                  })
                }
              >
                <option value="">Pendentes e concluídas</option>
                <option value="pendente">Só pendentes</option>
                <option value="concluida">Só concluídas</option>
              </select>
            </label>
            {ligados > 0 && (
              <Button variante="fantasma" className="h-8 w-full" onClick={() => aoFiltrar({})}>
                Limpar filtros
              </Button>
            )}
          </div>
        </details>
        <HorariosLivres />
        <BaixarAgenda dataDaTela={data} />
        <Disponibilidade admin={admin} euId={euId} />
        <Button className="h-8" onClick={aoNovo}>
          Novo evento
        </Button>
      </div>
    </div>
  );
}
