import { EstadoVazio } from "@/ui/estado";

import { useMudarTarefa } from "../../api/periodo";
import type { TarefaNaLista } from "../../api/tipos";
import { ErroPerto } from "../erro-perto";
import { BarraDoGantt } from "./barra-do-gantt";
import { MEDIDAS, datasMovidas, hoje, marcasDoCabecalho, trechoDa, type Escala } from "./escala";
import { ALTURA_DA_LINHA, FundoDoGantt, SetasDoGantt } from "./fundo-do-gantt";

interface Props {
  tarefas: TarefaNaLista[];
  escala: Escala;
  inicio: number;
  aoAbrirTarefa: (id: string) => void;
}

const LARGURA_DO_NOME = 240;

export function GradeDoGantt({ tarefas, escala, inicio, aoAbrirTarefa }: Props) {
  const mudar = useMudarTarefa();
  const comData = tarefas.filter((t) => trechoDa(t) !== undefined);
  if (comData.length === 0) {
    return <EstadoVazio titulo="Nenhuma tarefa com início ou prazo neste período" />;
  }
  const soltar = (t: TarefaNaLista, n: number, soPrazo: boolean) => {
    const corpo = datasMovidas(t, n, soPrazo);
    if (corpo !== undefined) mudar.mutate({ id: t.id, corpo });
  };
  const erro = "Não foi possível mudar as datas; o Gantt voltou ao que era.";
  return (
    <>
      <ErroPerto texto={mudar.isError ? erro : undefined} />
      <div className="flex overflow-x-auto border-t text-[13px]">
        <Nomes tarefas={comData} aoAbrirTarefa={aoAbrirTarefa} />
        <LinhaDoTempo
          tarefas={comData}
          escala={escala}
          inicio={inicio}
          aoAbrirTarefa={aoAbrirTarefa}
          aoSoltar={soltar}
        />
      </div>
    </>
  );
}

function Nomes(p: { tarefas: TarefaNaLista[]; aoAbrirTarefa: (id: string) => void }) {
  return (
    <ul
      aria-label="Tarefas do Gantt"
      className="sticky left-0 z-[2] shrink-0 border-r bg-card"
      style={{ width: LARGURA_DO_NOME }}
    >
      <li className="h-8 border-b px-3 text-xs leading-8 text-muted-foreground">Tarefa</li>
      {p.tarefas.map((t) => (
        <li
          key={t.id}
          className="flex items-center border-b px-3"
          style={{ height: ALTURA_DA_LINHA }}
        >
          <button
            type="button"
            onClick={() => p.aoAbrirTarefa(t.id)}
            className="min-w-0 flex-1 truncate text-left hover:underline"
          >
            {t.descricao}
          </button>
        </li>
      ))}
    </ul>
  );
}

interface LinhaProps extends Props {
  aoSoltar: (t: TarefaNaLista, dias: number, soPrazo: boolean) => void;
}

function LinhaDoTempo({ tarefas, escala, inicio, ...p }: LinhaProps) {
  const { pxPorDia, dias } = MEDIDAS[escala];
  const altura = tarefas.length * ALTURA_DA_LINHA;
  const grade = { inicio, dias, pxPorDia, hoje: hoje() };
  return (
    <div className="shrink-0" style={{ width: dias * pxPorDia }}>
      <div className="relative h-8 border-b text-xs text-muted-foreground">
        {marcasDoCabecalho(escala, inicio, dias).map((m) => (
          <span
            key={m.dia}
            className="absolute top-2 tabular-nums"
            style={{ left: (m.dia - inicio) * pxPorDia + 2 }}
          >
            {m.texto}
          </span>
        ))}
      </div>
      <div className="relative" style={{ height: altura }}>
        <FundoDoGantt {...grade} altura={altura} />
        <SetasDoGantt {...grade} tarefas={tarefas} />
        {tarefas.map((t, i) => {
          const trecho = trechoDa(t);
          return trecho === undefined ? null : (
            <BarraDoGantt
              key={t.id}
              tarefa={t}
              trecho={trecho}
              linha={i}
              inicio={inicio}
              pxPorDia={pxPorDia}
              aoSoltar={(n, soPrazo) => p.aoSoltar(t, n, soPrazo)}
              aoAbrir={() => p.aoAbrirTarefa(t.id)}
            />
          );
        })}
      </div>
    </div>
  );
}
