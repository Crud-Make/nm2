import { ehStatus } from "@/api/erro";
import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import type { TarefaNaLista } from "../../api/tipos";
import { useConsultaTarefas, type ConfigVisualizacao } from "../../api/visualizacoes";
import { mensagemDoErro } from "../erro-perto";
import type { Calculo, PropsDaTabela } from "./colunas-da-tabela";
import { GradeDaTabela } from "./grade-da-tabela";

// a planilha é uma lista só, sem grupo; a ordem e o filtro são os da visualização
export function TabelaDaVisualizacao(p: PropsDaTabela) {
  const config: ConfigVisualizacao = { ...p.config, agruparPor: { tipo: "nenhum" } };
  const consulta = useConsultaTarefas(p.dono, config);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Carregando a tabela">
        <div className="flex flex-col gap-1">
          {[1, 2, 3, 4, 5].map((i) => (
            <Esqueleto key={i} className="h-8" />
          ))}
        </div>
      </Carregando>
    );
  }
  if (consulta.isLoadingError) {
    const mensagem = ehStatus(consulta.error, 422)
      ? `A configuração não vale: ${mensagemDoErro(consulta.error) ?? "confira o filtro"}.`
      : "Não foi possível carregar as tarefas desta tabela.";
    return <EstadoErro mensagem={mensagem} aoTentar={() => void consulta.refetch()} />;
  }
  if (consulta.data.total === 0) {
    return (
      <EstadoVazio titulo="Nenhuma tarefa nesta tabela">
        Confira o filtro ou marque Incluir fechadas.
      </EstadoVazio>
    );
  }
  return (
    <>
      <AvisoDeFalha consulta={consulta} />
      <Planilha
        {...p}
        tarefas={consulta.data.grupos.flatMap((g) => g.tarefas)}
        total={consulta.data.total}
      />
    </>
  );
}

function Planilha({
  tarefas,
  total,
  ...p
}: PropsDaTabela & { tarefas: TarefaNaLista[]; total: number }) {
  const mudarCalculo = (chave: string, calculo: Calculo | undefined) => {
    const calculos = { ...p.config.calculos };
    if (calculo === undefined) delete calculos[chave];
    else calculos[chave] = calculo;
    p.aoMudarCalculos?.(calculos);
  };
  return (
    <div className="flex flex-col gap-2">
      <p className="text-xs text-muted-foreground tabular-nums">
        {tarefas.length < total
          ? `${tarefas.length} de ${total} tarefas; o rodapé conta todas`
          : `${total} ${total === 1 ? "tarefa" : "tarefas"}`}
      </p>
      <GradeDaTabela
        {...p}
        tarefas={tarefas}
        aoMudarCalculo={p.aoMudarCalculos === undefined ? undefined : mudarCalculo}
      />
    </div>
  );
}
