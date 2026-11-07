import { useMudarTarefa } from "../../api/periodo";
import type { TarefaNaLista } from "../../api/tipos";
import { useMoverTarefa } from "../../api/visualizacoes";
import { ErroPerto } from "../erro-perto";
import { CabecalhoDaTabela, RodapeDaTabela } from "./bordas-da-tabela";
import {
  colunasDaTabela,
  edicaoDa,
  type Calculo,
  type Edicao,
  type PropsDaTabela,
} from "./colunas-da-tabela";
import { LinhaDaTabela } from "./linha-da-tabela";
import { useNavegacao } from "./use-navegacao";

interface Props extends PropsDaTabela {
  tarefas: TarefaNaLista[];
  aoMudarCalculo: ((chave: string, calculo: Calculo | undefined) => void) | undefined;
}

const ERRO = "Não foi possível gravar a célula; a tabela voltou ao que era.";

// a coluna 0 é o nome; as outras, as da visualização
function colunasDaGrade(p: Props) {
  const colunas = colunasDaTabela(p.config);
  const campos = p.dados.nomes.campos;
  const edicaoNa = (c: number): Edicao | undefined => {
    if (c === 0) return "nome";
    const coluna = colunas[c - 1];
    return coluna && edicaoDa(coluna, campos);
  };
  return { colunas, campos, edicaoNa };
}

export function GradeDaTabela(p: Props) {
  const { colunas, campos, edicaoNa } = colunasDaGrade(p);
  const { grade, aoTeclar, ...nav } = useNavegacao(
    p.tarefas.length,
    colunas.length + 1,
    (f) => edicaoNa(f.coluna) !== undefined,
  );
  const mudar = useMudarTarefa();
  const mover = useMoverTarefa();
  return (
    <div className="flex flex-col gap-1">
      <ErroPerto texto={mudar.isError || mover.isError ? ERRO : undefined} />
      <div
        ref={grade}
        role="grid"
        aria-label="Tabela de tarefas"
        onKeyDown={aoTeclar}
        className="w-full overflow-x-auto border-t text-[13px]"
      >
        <CabecalhoDaTabela colunas={colunas} campos={campos} />
        {p.tarefas.map((t, linha) => (
          <LinhaDaTabela
            key={t.id}
            tarefa={t}
            linha={linha}
            colunas={colunas}
            dados={p.dados}
            nav={nav}
            edicaoNa={edicaoNa}
            aoMudar={(corpo) => mudar.mutate({ id: t.id, corpo })}
            aoMover={(statusId) => mover.mutate({ tarefaId: t.id, statusId })}
            aoAbrirTarefa={p.aoAbrirTarefa}
          />
        ))}
        <RodapeDaTabela {...p} colunas={colunas} campos={campos} />
      </div>
    </div>
  );
}
