import { useGravarCampoDaLinha } from "../../api/campos-valores";
import { useMudarTarefa } from "../../api/periodo";
import type { EdicaoDaTarefa } from "../../api/ficha";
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

// as gravações da linha ficam aqui, fora do editor (que some ao gravar), para o erro aparecer perto da grade
function useGravacoesDaLinha() {
  const mudar = useMudarTarefa();
  const mover = useMoverTarefa();
  const gravarCampo = useGravarCampoDaLinha();
  return {
    erro: mudar.isError || mover.isError || gravarCampo.isError,
    daTarefa: (id: string) => ({
      aoMudar: (corpo: EdicaoDaTarefa) => mudar.mutate({ id, corpo }),
      aoMover: (statusId: string) => mover.mutate({ tarefaId: id, statusId }),
      aoGravarCampo: (campoId: string, valor: unknown) =>
        gravarCampo.mutate({ tarefaId: id, campoId, valor }),
    }),
  };
}

export function GradeDaTabela(p: Props) {
  const { colunas, campos, edicaoNa } = colunasDaGrade(p);
  const { grade, aoTeclar, ...nav } = useNavegacao(
    p.tarefas.length,
    colunas.length + 1,
    (f) => edicaoNa(f.coluna) !== undefined,
  );
  const { erro, daTarefa } = useGravacoesDaLinha();
  return (
    <div className="flex flex-col gap-1">
      <ErroPerto texto={erro ? ERRO : undefined} />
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
            {...daTarefa(t.id)}
            aoAbrirTarefa={p.aoAbrirTarefa}
          />
        ))}
        <RodapeDaTabela {...p} colunas={colunas} campos={campos} />
      </div>
    </div>
  );
}
