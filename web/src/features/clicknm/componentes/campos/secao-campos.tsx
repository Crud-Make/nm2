import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import {
  useCamposDaLista,
  useGravarCampo,
  type CampoEmVigor,
  type ValorCampo,
} from "../../api/campos-valores";
import type { TarefaCompleta } from "../../api/tipos";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { Linha } from "../painel/linha-do-campo";
import { Calculado, Votacao } from "./calculados";
import { EditorDoCampo } from "./editor-do-campo";
import type { Contexto } from "./tipos";

interface Props {
  tarefa: TarefaCompleta;
  listaId: string;
}

// os valores vêm na ficha; nome, tipo e opções vêm dos campos em vigor na lista
export function SecaoCampos({ tarefa, listaId }: Props) {
  return (
    <section aria-label="Campos personalizados" className="flex flex-col gap-1">
      <h3 className="text-xs font-semibold text-texto-2">Campos</h3>
      <Conteudo tarefa={tarefa} listaId={listaId} />
    </section>
  );
}

function Conteudo({ tarefa, listaId }: Props) {
  const campos = useCamposDaLista(listaId);
  if (campos.isPending) {
    return (
      <Carregando rotulo="Carregando os campos">
        <div className="flex flex-col gap-2">
          <Esqueleto className="h-8" />
          <Esqueleto className="h-8" />
        </div>
      </Carregando>
    );
  }
  if (campos.isLoadingError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os campos desta lista."
        aoTentar={() => void campos.refetch()}
      />
    );
  }
  const porId = new Map(campos.data.map((c) => [c.id, c]));
  const linhas = tarefa.campos.flatMap((v) => {
    const campo = porId.get(v.campoId);
    return campo === undefined ? [] : [{ campo, valor: v }];
  });
  if (linhas.length === 0) {
    return <p className="text-[13px] text-muted-foreground">Nenhum campo nesta lista.</p>;
  }
  const contexto = { listaId, tarefaId: tarefa.id, anexos: tarefa.anexos };
  return linhas.map(({ campo, valor }) => (
    <Linha key={campo.id} rotulo={campo.nome}>
      <ValorDoCampo campo={campo} valor={valor} contexto={contexto} tarefaId={tarefa.id} />
    </Linha>
  ));
}

interface ValorProps {
  tarefaId: string;
  campo: CampoEmVigor;
  valor: ValorCampo;
  contexto: Contexto;
}

function ValorDoCampo({ tarefaId, campo, valor, contexto }: ValorProps) {
  if (campo.tipo === "votacao") {
    return <Votacao tarefaId={tarefaId} campo={campo} valor={valor.valor} />;
  }
  if (valor.calculado) return <Calculado campo={campo} valor={valor.valor} />;
  return <CampoEditavel tarefaId={tarefaId} campo={campo} valor={valor} contexto={contexto} />;
}

// o 422 (valor que não serve para o tipo) aparece embaixo do próprio campo
function CampoEditavel({ tarefaId, campo, valor, contexto }: ValorProps) {
  const gravar = useGravarCampo(tarefaId, campo.id);
  return (
    <div className="flex flex-col gap-1">
      <EditorDoCampo
        key={JSON.stringify(valor.valor)}
        campo={campo}
        valor={valor.valor}
        contexto={contexto}
        aoGravar={(v) => gravar.mutate(v)}
      />
      <ErroPerto texto={mensagemDoErro(gravar.error)} />
    </div>
  );
}
