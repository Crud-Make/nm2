import { useEquipe } from "../../api/arvore";
import { useTagsDoEspaco, useTiposDeTarefa } from "../../api/cadastros";
import { useEditarTarefa, type EdicaoDaTarefa } from "../../api/ficha";
import type { TarefaCompleta } from "../../api/tipos";
import { ROTULO_DO_TIPO, TIPOS_DO_SISTEMA } from "../../rotulos";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { EscolhaMultipla } from "../escolha-multipla";
import { CampoNumero } from "./campo-numero";
import { DatasDaTarefa } from "./datas-da-tarefa";
import { Linha } from "./linha-do-campo";
import { RecorrenciaDaTarefa } from "./recorrencia-da-tarefa";

interface Props {
  tarefa: TarefaCompleta;
  espacoId: string | undefined;
}

type Gravar = (corpo: EdicaoDaTarefa) => void;

const ids = (itens: readonly { id: string }[] | undefined) => (itens ?? []).map((x) => x.id);

export function CamposDaTarefa({ tarefa, espacoId }: Props) {
  const editar = useEditarTarefa(tarefa.id);
  const gravar: Gravar = (corpo) => editar.mutate(corpo);
  return (
    <section aria-label="Campos da tarefa" className="flex flex-col gap-1">
      <Pessoas tarefa={tarefa} gravar={gravar} />
      <Linha rotulo="Tags">
        <Tags tarefa={tarefa} espacoId={espacoId} gravar={gravar} />
      </Linha>
      <DatasDaTarefa tarefa={tarefa} gravar={gravar} />
      <Linha rotulo="Estimativa (min)">
        <CampoNumero
          rotulo="Estimativa em minutos"
          valor={tarefa.estimativaMin}
          min={1}
          max={100000}
          aoGravar={(estimativaMin) => gravar({ estimativaMin })}
        />
      </Linha>
      <Linha rotulo="Pontos">
        <CampoNumero
          rotulo="Pontos"
          valor={tarefa.pontos}
          min={0}
          max={1000}
          aoGravar={(pontos) => gravar({ pontos })}
        />
      </Linha>
      <Linha rotulo="Tipo">
        <Tipo tarefa={tarefa} gravar={gravar} />
      </Linha>
      <RecorrenciaDaTarefa tarefa={tarefa} gravar={gravar} />
      <ErroPerto texto={mensagemDoErro(editar.error)} />
    </section>
  );
}

function Pessoas({ tarefa, gravar }: { tarefa: TarefaCompleta; gravar: Gravar }) {
  const equipe = useEquipe();
  if (equipe.isError) return <ErroPerto texto="Não foi possível carregar a equipe." />;
  const opcoes = equipe.data ?? [];
  return (
    <>
      <Linha rotulo="Responsáveis">
        <EscolhaMultipla
          rotulo="Responsáveis"
          opcoes={opcoes}
          escolhidos={ids(tarefa.responsaveis)}
          vazio="Sem responsável"
          aoMudar={(responsavelIds) => gravar({ responsavelIds })}
        />
      </Linha>
      <Linha rotulo="Observadores">
        <EscolhaMultipla
          rotulo="Observadores"
          opcoes={opcoes}
          escolhidos={ids(tarefa.observadores)}
          vazio="Ninguém acompanhando"
          aoMudar={(observadorIds) => gravar({ observadorIds })}
        />
      </Linha>
    </>
  );
}

function Tags({ tarefa, espacoId, gravar }: Props & { gravar: Gravar }) {
  const tags = useTagsDoEspaco(espacoId);
  if (tags.isError) return <ErroPerto texto="Não foi possível carregar as tags." />;
  return (
    <EscolhaMultipla
      rotulo="Tags"
      opcoes={tags.data ?? []}
      escolhidos={ids(tarefa.tags)}
      vazio="Sem tag"
      aoMudar={(tagIds) => gravar({ tagIds })}
    />
  );
}

// os tipos do escritório são "tarefa" com tipoId; os do sistema são o TipoEvento
function Tipo({ tarefa, gravar }: { tarefa: TarefaCompleta; gravar: Gravar }) {
  const tipos = useTiposDeTarefa();
  const valor =
    tarefa.tipoId === undefined ? `sistema:${tarefa.tipo ?? "tarefa"}` : `proprio:${tarefa.tipoId}`;
  const escolher = (v: string) => {
    const [origem, id = ""] = v.split(":");
    const sistema = TIPOS_DO_SISTEMA.find((t) => t === id);
    if (origem === "proprio") gravar({ tipo: "tarefa", tipoId: id });
    else if (sistema !== undefined) gravar({ tipo: sistema, tipoId: null });
  };
  return (
    <select
      aria-label="Tipo"
      value={valor}
      onChange={(e) => escolher(e.target.value)}
      className="h-8 w-full rounded-md border border-input bg-card px-2 text-[13px]"
    >
      {TIPOS_DO_SISTEMA.map((t) => (
        <option key={t} value={`sistema:${t}`}>
          {ROTULO_DO_TIPO[t]}
        </option>
      ))}
      {(tipos.data ?? []).map((t) => (
        <option key={t.id} value={`proprio:${t.id}`}>
          {t.nome}
        </option>
      ))}
    </select>
  );
}
