import type { ReactNode } from "react";

import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  useVisualizacoes,
  type ConfigVisualizacao,
  type DonoVisualizacao,
  type PropsDaVisualizacao,
  type Visualizacao,
} from "../../api/visualizacoes";
import { CalendarioDaVisualizacao } from "../calendario/calendario-da-visualizacao";
import { GanttDaVisualizacao } from "../gantt/gantt-da-visualizacao";
import { ListaDaVisualizacao } from "../lista/lista-da-visualizacao";
import { PainelDaVisualizacao } from "../paineis/painel-da-visualizacao";
import { QuadroDaVisualizacao } from "../quadro/quadro-da-visualizacao";
import { TabelaDaVisualizacao } from "../tabela/tabela-da-visualizacao";
import { BarraDeFerramentas } from "./barra-de-ferramentas";
import { configDaConsulta } from "./config";
import { BarraDeVisualizacoes } from "./barra-de-visualizacoes";
import { useDadosDoNo, type DadosDoNo } from "./use-dados-do-no";
import { useRascunho, type Rascunho } from "./use-rascunho";

// "Todas as tarefas" e "Minhas tarefas" são o mesmo dono (escritório): o recorte separa as abas
export type Recorte = "tudo" | "minhas";

interface Props {
  dono: DonoVisualizacao;
  titulo: string;
  recorte?: Recorte;
  visId: string | undefined;
  tarefaAberta: string | undefined;
  // o link que o "Copiar link" copia para esta visualização
  linkDe: (visId: string) => string;
  aoTrocarVis: (visId: string | undefined) => void;
  // a criada em "Minhas tarefas" fica no escritório (o contrato não marca minhas): a tela vai para ela em "Todas"
  aoCriarEmTodas?: (visId: string) => void;
  aoAbrirTarefa: (id: string) => void;
  aoEditarLayout?: (visId: string) => void;
  acoes?: ReactNode;
  // a faixa da sprint (055-J), entre o título e as visualizações
  faixa?: ReactNode;
}

function doRecorte(itens: readonly Visualizacao[], recorte: Recorte | undefined) {
  if (recorte === undefined) return [...itens];
  return itens.filter((v) => v.minhas === (recorte === "minhas"));
}

// a nova criada em "Minhas tarefas" já nasce só com as tarefas da pessoa (o eu é resolvido no servidor)
const CONFIG_DE_MINHAS: ConfigVisualizacao = {
  filtros: {
    ligacao: "e",
    condicoes: [{ campo: "responsavel", operador: "e", valores: ["eu"] }],
  },
};

// a aberta: a do link, senão a padrão do nó, senão a primeira
function escolher(itens: readonly Visualizacao[], visId: string | undefined) {
  return itens.find((v) => v.id === visId) ?? itens.find((v) => v.padrao) ?? itens[0];
}

export function PaginaDoNo(p: Props) {
  const lista = useVisualizacoes(p.dono);
  return (
    <section aria-label={p.titulo} className="flex flex-col gap-3">
      <header className="flex items-center gap-3">
        <h1 className="flex-1 text-[15px] font-semibold">{p.titulo}</h1>
        {p.acoes}
      </header>
      {p.faixa}
      <Conteudo {...p} consulta={lista} />
    </section>
  );
}

function Conteudo(p: Props & { consulta: ReturnType<typeof useVisualizacoes> }) {
  const { consulta } = p;
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Carregando visualizações">
        <Esqueleto className="h-8 w-80" />
      </Carregando>
    );
  }
  if (consulta.isLoadingError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as visualizações."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const itens = doRecorte(consulta.data, p.recorte);
  const ativa = escolher(itens, p.visId);
  const deMinhas = p.recorte === "minhas";
  return (
    <>
      <AvisoDeFalha consulta={consulta} />
      <BarraDeVisualizacoes
        dono={p.dono}
        itens={itens}
        ativa={ativa}
        configDaNova={deMinhas ? CONFIG_DE_MINHAS : undefined}
        linkDe={p.linkDe}
        aoEscolher={p.aoTrocarVis}
        aoCriar={deMinhas ? p.aoCriarEmTodas : undefined}
      />
      {ativa === undefined ? (
        <EstadoVazio titulo="Nenhuma visualização aqui ainda" />
      ) : (
        <VisualizacaoAberta key={ativa.id} {...p} vis={ativa} />
      )}
    </>
  );
}

// a key pela visualização zera o rascunho ao trocar de aba
function VisualizacaoAberta(p: Props & { vis: Visualizacao }) {
  const rascunho = useRascunho(p.vis);
  const dados = useDadosDoNo(p.dono);
  if (p.vis.tipo === "painel") {
    return (
      <PainelDaVisualizacao
        dono={p.dono}
        vis={p.vis}
        rascunho={rascunho}
        dados={dados}
        aoAbrirTarefa={p.aoAbrirTarefa}
        aoEditarLayout={p.aoEditarLayout}
      />
    );
  }
  const props = {
    dono: p.dono,
    config: configDaConsulta(rascunho.config),
    aoAbrirTarefa: p.aoAbrirTarefa,
  };
  return (
    <>
      <BarraDeFerramentas dono={p.dono} vis={p.vis} rascunho={rascunho} dados={dados} />
      <PeloTipo {...p} props={props} rascunho={rascunho} dados={dados} />
    </>
  );
}

interface PeloTipoProps extends Props {
  vis: Visualizacao;
  props: PropsDaVisualizacao;
  rascunho: Rascunho;
  dados: DadosDoNo;
}

// o componente pelo tipo; o painel já saiu antes, com a barra própria
function PeloTipo({ vis, props, rascunho, dados, ...p }: PeloTipoProps) {
  switch (vis.tipo) {
    case "quadro":
      return <QuadroDaVisualizacao {...props} />;
    case "calendario":
      return (
        <CalendarioDaVisualizacao
          {...props}
          aoMudarEscala={(escala) => rascunho.mudar((c) => ({ ...c, escala }))}
        />
      );
    case "gantt":
      return (
        <GanttDaVisualizacao
          {...props}
          aoMudarEscala={(escala) => rascunho.mudar((c) => ({ ...c, escala }))}
        />
      );
    case "tabela":
      return (
        <TabelaDaVisualizacao
          {...props}
          dados={dados}
          aoMudarCalculos={(calculos) => rascunho.mudar((c) => ({ ...c, calculos }))}
        />
      );
    default:
      return <ListaDaVisualizacao {...props} dados={dados} tarefaAberta={p.tarefaAberta} />;
  }
}
