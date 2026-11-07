import { cn } from "cn";

import type { EdicaoDaTarefa } from "../../api/ficha";
import type { TarefaNaLista } from "../../api/tipos";
import type { ColunaVisualizacao } from "../../api/visualizacoes";
import { textoDaColuna } from "../lista/celula";
import type { DadosDoNo } from "../visualizacoes/use-dados-do-no";
import type { Edicao } from "./colunas-da-tabela";
import { EditorDaCelula } from "./editor-da-celula";
import type { Foco } from "./use-navegacao";

export interface EstadoDaGrade {
  foco: Foco;
  editando: boolean;
  escolher: (f: Foco) => void;
  editar: () => void;
  fechar: () => void;
}

interface Props {
  tarefa: TarefaNaLista;
  linha: number;
  colunas: ColunaVisualizacao[];
  dados: DadosDoNo;
  nav: EstadoDaGrade;
  edicaoNa: (c: number) => Edicao | undefined;
  aoMudar: (corpo: EdicaoDaTarefa) => void;
  aoMover: (statusId: string) => void;
  aoGravarCampo: (campoId: string, valor: unknown) => void;
  aoAbrirTarefa: (id: string) => void;
}

const NUMERICAS = new Set<ColunaVisualizacao["campo"]>([
  "estimativa",
  "pontos",
  "subtarefas",
  "checklist",
]);
const CELULA =
  "flex h-9 min-w-36 flex-1 items-center truncate border-r px-2 outline-none focus:ring-2 focus:ring-inset focus:ring-canal-acento/50";

export function LinhaDaTabela({ tarefa: t, linha, colunas, ...p }: Props) {
  return (
    <div role="row" className="flex w-max min-w-full border-b">
      <button
        type="button"
        aria-label={`Abrir ${t.descricao}`}
        onClick={() => p.aoAbrirTarefa(t.id)}
        className="flex h-9 w-12 items-center justify-end border-r px-2 text-xs text-muted-foreground tabular-nums hover:underline"
      >
        {linha + 1}
      </button>
      <Celula
        {...p}
        tarefa={t}
        linha={linha}
        coluna={0}
        classe="w-72 flex-none"
        texto={t.descricao}
      />
      {colunas.map((c, i) => (
        <Celula
          key={i}
          {...p}
          tarefa={t}
          linha={linha}
          coluna={i + 1}
          campo={c}
          classe={NUMERICAS.has(c.campo) ? "justify-end tabular-nums" : undefined}
          texto={textoDaColuna(c, t, p.dados.nomes)}
        />
      ))}
    </div>
  );
}

interface CelulaProps extends Omit<Props, "colunas"> {
  coluna: number;
  campo?: ColunaVisualizacao;
  classe: string | undefined;
  texto: string;
}

// a focada vira editor no Enter (ou no clique duplo) quando a coluna edita na linha
function Celula({ tarefa, linha, coluna, nav, ...p }: CelulaProps) {
  const focada = nav.foco.linha === linha && nav.foco.coluna === coluna;
  const edicao = p.edicaoNa(coluna);
  return (
    <span
      role="gridcell"
      data-celula={`${linha}-${coluna}`}
      tabIndex={focada ? 0 : -1}
      onClick={() => nav.escolher({ linha, coluna })}
      onDoubleClick={() => edicao !== undefined && nav.editar()}
      className={cn(CELULA, p.classe)}
    >
      {focada && nav.editando && edicao !== undefined ? (
        <EditorDaCelula
          tarefa={tarefa}
          coluna={p.campo}
          edicao={edicao}
          dados={p.dados}
          aoMudar={p.aoMudar}
          aoMover={p.aoMover}
          aoGravarCampo={p.aoGravarCampo}
          aoFechar={nav.fechar}
        />
      ) : (
        p.texto
      )}
    </span>
  );
}
