import { useState } from "react";

import { AvisoDeFalha, EstadoErro, EstadoVazio } from "@/ui/estado";
import { Quadro } from "@/ui/quadro/quadro";

import { usePaginasDosGrupos } from "../../api/quadro";
import {
  useConsultaTarefas,
  type ConfigVisualizacao,
  type GrupoConsulta,
  type PropsDaVisualizacao,
} from "../../api/visualizacoes";
import { ErroPerto } from "../erro-perto";
import type { Nomes } from "../lista/celula";
import { useDadosDoNo } from "../visualizacoes/use-dados-do-no";
import { CabecalhoDaColuna } from "./cabecalho-da-coluna";
import { CartaoDaTarefa } from "./cartao-da-tarefa";
import { CarregandoQuadro, CarregarMais, VazioDaColuna } from "./partes-do-quadro";
import {
  podeArrastar,
  rotuloDoGrupo,
  type Agrupamento,
  type ColunaDaTarefa,
} from "./regras-do-quadro";
import { useSoltarNoQuadro } from "./use-soltar-no-quadro";

export function QuadroDaVisualizacao(props: PropsDaVisualizacao) {
  const consulta = useConsultaTarefas(props.dono, props.config);
  const { nomes } = useDadosDoNo(props.dono);
  if (consulta.isPending) return <CarregandoQuadro />;
  if (consulta.isLoadingError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar o quadro. Confira a conexão e tente de novo."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (consulta.data.grupos.length === 0) {
    return (
      <EstadoVazio titulo="Nenhuma tarefa nesta visualização.">
        Mude o filtro ou crie uma tarefa.
      </EstadoVazio>
    );
  }
  return (
    <>
      <AvisoDeFalha consulta={consulta} />
      <QuadroComTarefas {...props} grupos={consulta.data.grupos} nomes={nomes} />
    </>
  );
}

interface Props extends PropsDaVisualizacao {
  grupos: readonly GrupoConsulta[];
  nomes: Nomes;
}

function useColunas({ dono, config, grupos }: Omit<Props, "aoAbrirTarefa" | "nomes">) {
  const [pedidas, setPedidas] = useState<Record<string, number>>({});
  const paginas = usePaginasDosGrupos(dono, config, pedidas);
  const agrupamento: Agrupamento = config.agruparPor?.tipo ?? "status";
  const soltura = useSoltarNoQuadro(agrupamento, ordemManual(config));
  const recolher = config.cartao?.recolherVazias ?? false;
  // recolhe depois do otimista: a coluna que recebe o cartão abre na hora
  const colunas = soltura
    .aplicar(colunasDe(grupos, paginas.grupos, agrupamento))
    .map((c) => ({ ...c, recolhida: recolher && c.total === 0 }));
  const pedirMais = (chave: string) =>
    setPedidas((antes) => ({ ...antes, [chave]: (antes[chave] ?? 0) + 1 }));
  return { colunas, paginas, soltura, pedirMais, arrastavel: podeArrastar(agrupamento) };
}

function QuadroComTarefas(props: Props) {
  const { config, nomes, aoAbrirTarefa } = props;
  const { colunas, paginas, soltura, pedirMais, arrastavel } = useColunas(props);
  return (
    <div className="flex min-w-0 flex-col gap-2 overflow-x-auto p-2">
      <ErroPerto texto={soltura.erro} />
      <Quadro
        colunas={colunas}
        idDoItem={(tarefa) => tarefa.id}
        larguraDaColuna="minmax(15rem, 1fr)"
        arrastavel={arrastavel}
        renderCabecalho={(coluna) => <CabecalhoDaColuna coluna={coluna} />}
        renderCartao={(tarefa) => (
          <CartaoDaTarefa
            tarefa={tarefa}
            tamanho={config.cartao?.tamanho ?? "medio"}
            campos={config.cartao?.campos ?? []}
            nomes={nomes}
            aoAbrir={() => aoAbrirTarefa(tarefa.id)}
          />
        )}
        renderVazio={(alvo) => <VazioDaColuna alvo={alvo} />}
        renderRodape={(coluna) => (
          <CarregarMais
            coluna={coluna}
            carregando={paginas.carregando}
            erro={paginas.erros.includes(coluna.id)}
            aoCarregar={() => pedirMais(coluna.id)}
          />
        )}
        aoSoltar={(s) => soltura.soltar(colunas, s)}
      />
    </div>
  );
}

// sem ordenação (ou ordem manual primeiro), arrastar dentro da coluna muda a ordem
function ordemManual(config: ConfigVisualizacao) {
  const primeira = config.ordenarPor?.[0];
  return primeira === undefined || primeira.campo === "ordem";
}

function colunasDe(
  grupos: readonly GrupoConsulta[],
  paginas: readonly GrupoConsulta[],
  agrupamento: Agrupamento,
): ColunaDaTarefa[] {
  return grupos.map((grupo) => {
    const mais = paginas.filter((p) => p.chave === grupo.chave);
    return {
      id: grupo.chave,
      rotulo: rotuloDoGrupo(agrupamento, grupo.chave, grupo.rotulo),
      itens: mais.length > 0 ? mais.flatMap((p) => p.tarefas) : grupo.tarefas,
      total: grupo.total,
      limite: grupo.limiteAndamento,
      cor: grupo.cor,
    };
  });
}
