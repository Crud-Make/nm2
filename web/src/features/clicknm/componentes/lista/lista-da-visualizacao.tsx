import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useArvore } from "../../api/arvore";
import {
  useConsultaTarefas,
  type PropsDaVisualizacao,
  type ResultadoConsulta,
} from "../../api/visualizacoes";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { BarraDeLote } from "../lote/barra-de-lote";
import { agrupamentoDe, colunasDe, emOrdemManual } from "../visualizacoes/config";
import { listasDoDono, type DadosDoNo } from "../visualizacoes/use-dados-do-no";
import { porColunas } from "./arrumar";
import { GrupoDaLista } from "./grupo-da-lista";
import { CabecalhoDaLista } from "./linha-da-lista";
import { useMoverNaLista } from "./use-mover-na-lista";

interface Props extends PropsDaVisualizacao {
  dados: DadosDoNo;
  tarefaAberta: string | undefined;
}

export function ListaDaVisualizacao(p: Props) {
  const { config } = p;
  const consulta = useConsultaTarefas(p.dono, config);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Carregando tarefas">
        <div className="flex flex-col gap-2">
          {[1, 2, 3, 4].map((i) => (
            <Esqueleto key={i} className="h-10" />
          ))}
        </div>
      </Carregando>
    );
  }
  if (consulta.isLoadingError) {
    const mensagem = ehStatus(consulta.error, 422)
      ? `A configuração não vale: ${mensagemDoErro(consulta.error) ?? "confira o filtro"}.`
      : "Não foi possível carregar as tarefas desta visualização.";
    return <EstadoErro mensagem={mensagem} aoTentar={() => void consulta.refetch()} />;
  }
  if (consulta.data.total === 0) {
    const filtrada = (config.filtros?.condicoes.length ?? 0) > 0 || config.incluirFechadas !== true;
    return (
      <EstadoVazio titulo="Nenhuma tarefa nesta visualização">
        {filtrada ? "Confira o filtro ou marque Incluir fechadas." : undefined}
      </EstadoVazio>
    );
  }
  return (
    <>
      <AvisoDeFalha consulta={consulta} />
      <Grupos {...p} resultado={consulta.data} />
    </>
  );
}

function alternar(ids: readonly string[], id: string) {
  return ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id];
}

function Grupos(p: Props & { resultado: ResultadoConsulta }) {
  const [selecionadas, setSelecionadas] = useState<string[]>([]);
  const arrastavel = emOrdemManual(p.config) && agrupamentoDe(p.config).tipo === "status";
  const mover = useMoverNaLista(arrastavel);
  const erro = "Não foi possível mudar a tarefa de lugar; a lista voltou ao que era.";
  return (
    <div className="flex flex-col gap-3">
      <Lote {...p} selecionadas={selecionadas} aoLimpar={() => setSelecionadas([])} />
      <ErroPerto texto={mover.erro === null ? undefined : erro} />
      <p className="text-xs text-muted-foreground tabular-nums">
        {p.resultado.total} {p.resultado.total === 1 ? "tarefa" : "tarefas"}
      </p>
      <Tabela
        {...p}
        selecionadas={selecionadas}
        mover={mover}
        aoSelecionar={(id) => setSelecionadas((s) => alternar(s, id))}
      />
    </div>
  );
}

interface TabelaProps extends Props {
  resultado: ResultadoConsulta;
  selecionadas: string[];
  mover: ReturnType<typeof useMoverNaLista>;
  aoSelecionar: (id: string) => void;
}

// grupo sem tarefa (status em vigor, faixa de prazo) fica de fora da Lista; o Quadro mostra
function Tabela(p: TabelaProps) {
  const colunas = porColunas(colunasDe(p.config));
  return (
    <div role="table" aria-label="Tarefas" className="overflow-x-auto">
      <div className="flex w-max min-w-full flex-col gap-3">
        <CabecalhoDaLista colunas={colunas} nomes={p.dados.nomes} />
        {p.resultado.grupos
          .filter((g) => g.total > 0)
          .map((grupo) => (
            <GrupoDaLista
              key={grupo.chave}
              {...p}
              grupo={grupo}
              colunas={colunas}
              nomes={p.dados.nomes}
              statusDaLista={p.dados.statusDaLista}
            />
          ))}
      </div>
    </div>
  );
}

// o lote da 055-B continua: a lista de referência é a da primeira tarefa escolhida
function Lote(
  p: Props & { resultado: ResultadoConsulta; selecionadas: string[]; aoLimpar: () => void },
) {
  const todas = listasDoDono(useArvore().data ?? [], { tipo: "escritorio" });
  if (p.selecionadas.length === 0) return null;
  const tarefas = p.resultado.grupos.flatMap((g) => g.tarefas);
  const primeira = tarefas.find((t) => t.id === p.selecionadas[0]);
  const lista = todas.find((l) => l.id === primeira?.listaId) ?? p.dados.listas[0];
  if (lista === undefined) return null;
  return (
    <BarraDeLote
      ids={p.selecionadas}
      nomes={new Map(tarefas.map((t) => [t.id, t.descricao]))}
      lista={lista}
      listas={todas}
      status={p.dados.status}
      aoLimpar={p.aoLimpar}
    />
  );
}
