import { useEffect } from "react";

import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import {
  estaAtiva,
  falhasNaoListadas,
  useImportacao,
  useRelerArvore,
  useRelerImportacoes,
  type Importacao,
} from "../../api/importacoes";
import { formatarData } from "../../datas";
import { Bloqueios } from "./bloqueios";
import { Cobertura } from "./cobertura";
import { Conflitos } from "./conflitos";
import { Previa } from "./previa";
import { Relatorio } from "./relatorio";
import { Retomar } from "./retomar";
import {
  FASES,
  ROTULO_DA_FASE,
  TEXTO_DO_MOTIVO,
  rotuloDoEstado,
  rotuloDoItem,
  rotuloDosEspacos,
} from "./textos";

interface Props {
  id: string;
  aoAbrirTarefa: (id: string) => void;
}

export function Acompanhamento({ id, aoAbrirTarefa }: Props) {
  const consulta = useImportacao(id);
  const relerArvore = useRelerArvore();
  const relerImportacoes = useRelerImportacoes();
  const estado = consulta.data?.estado;
  useEffect(() => {
    if (estado === "concluida") void relerArvore();
    if (estado !== undefined && !estaAtiva({ estado })) void relerImportacoes();
  }, [estado, relerArvore, relerImportacoes]);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Carregando a importação">
        <Esqueleto className="h-32" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar a importação."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  return <Detalhe importacao={consulta.data} aoAbrirTarefa={aoAbrirTarefa} />;
}

interface DetalheProps {
  importacao: Importacao;
  aoAbrirTarefa: Props["aoAbrirTarefa"];
}

function Detalhe({ importacao: i, aoAbrirTarefa }: DetalheProps) {
  const comResultado = i.estado === "aguardando" || i.estado === "concluida";
  return (
    <section aria-label={`Importação de ${i.workspaceNome}`} className="flex flex-col gap-4">
      <header className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
        <h2 className="text-[14px] font-semibold">{i.workspaceNome}</h2>
        <span className="text-[13px]">{rotuloDoEstado(i)}</span>
        <span className="text-xs text-muted-foreground tabular-nums">
          {rotuloDosEspacos(i.espacoIds)} · criada em {formatarData(i.criadaEm, true)}
          {i.concluidaEm !== undefined && ` · concluída em ${formatarData(i.concluidaEm, true)}`}
        </span>
        {i.sincronizadaAte !== undefined && (
          <span className="text-xs text-muted-foreground tabular-nums">
            Sincronizada até {formatarData(i.sincronizadaAte, true)}
          </span>
        )}
      </header>
      {estaAtiva(i) && <Progresso importacao={i} />}
      {i.estado === "falhou" && (
        <p role="alert" className="text-sm text-destructive">
          {TEXTO_DO_MOTIVO[i.motivo ?? "falha"]}
        </p>
      )}
      {i.estado === "aguardando" && <Previa importacao={i} />}
      {!estaAtiva(i) && <Retomar key={i.estado} importacao={i} />}
      {i.relatorio !== undefined && i.estado === "concluida" && (
        <Relatorio relatorio={i.relatorio} />
      )}
      {i.cobertura !== undefined && (
        <Cobertura
          itens={i.cobertura}
          noCaco={i.indexarNoCaco === true}
          foraDaConta={falhasNaoListadas(i.relatorio)}
        />
      )}
      {comResultado && <Bloqueios id={i.id} />}
      {comResultado && <Conflitos aoAbrirTarefa={aoAbrirTarefa} />}
    </section>
  );
}

function Progresso({ importacao: i }: { importacao: Importacao }) {
  const { fase, tipos } = i.progresso;
  const posicao = FASES.indexOf(fase);
  const etapa =
    posicao < 0
      ? ROTULO_DA_FASE[fase]
      : `Fase ${posicao + 1} de ${FASES.length}: ${ROTULO_DA_FASE[fase]}`;
  const contando = fase === "previa" && i.estado === "rodando";
  const linhas = Object.entries(tipos);
  return (
    <div className="flex flex-col gap-2" aria-live="polite">
      <p className="text-[13px]">
        {i.estado === "na_fila" ? "Na fila: começa em instantes." : etapa}
      </p>
      {contando && (
        <p className="text-[13px] text-muted-foreground">
          Nada é gravado nesta etapa. O ClickUp limita os pedidos: 500 tarefas levam uns 17 minutos.
          Pode sair desta tela, a contagem continua.
        </p>
      )}
      {linhas.length > 0 && (
        <table className="w-full max-w-sm text-[13px]">
          <tbody>
            {linhas.map(([tipo, c]) => (
              <tr key={tipo} className="h-7 border-b last:border-b-0">
                <th scope="row" className="text-left font-normal text-texto-2">
                  {rotuloDoItem(tipo)}
                </th>
                <td className="text-right tabular-nums">
                  {c.feitos}/{c.total}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
