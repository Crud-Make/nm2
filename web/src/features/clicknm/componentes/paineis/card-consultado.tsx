import type { ReactNode } from "react";

import { ErroDaApi } from "@/api/erro";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";
import { Barras, Bateria, Linhas, Pizza, type Fatia } from "@/ui/grafico";

import {
  useConsultaCard,
  type CardConsultado as Card,
  type DadosCard,
  type FiltrosVisualizacao,
} from "../../api/paineis";
import type { DonoVisualizacao } from "../../api/visualizacoes";
import { cardCompleto } from "./cards";
import {
  fatias,
  fatiasDasSeries,
  formatarValor,
  formatoDoCard,
  rotuloDoDia,
  seriesDe,
} from "./formatos";
import { MetasDoCard, SprintDoCard } from "./dados-de-sprint-e-metas";
import { Moldura } from "./moldura";
import { TarefasDoCard } from "./tarefas-do-card";

interface Props {
  card: Card;
  dono: DonoVisualizacao;
  filtroGlobal: FiltrosVisualizacao | undefined;
  edicao?: ReactNode;
  aoAbrirTarefa: (id: string) => void;
}

// 422 traz no título o que está errado no card; o resto é falha de rede ou do servidor
function mensagem(erro: Error) {
  if (erro instanceof ErroDaApi && erro.status === 422 && erro.titulo) return erro.titulo;
  if (erro instanceof ErroDaApi && erro.status === 503)
    return "A consulta demorou demais. Estreite o filtro ou tente de novo.";
  return "Não foi possível carregar este card.";
}

export function CardConsultado(p: Props) {
  const q = useConsultaCard({
    no: p.dono,
    card: cardCompleto(p.card),
    ...(p.filtroGlobal && { filtroGlobal: p.filtroGlobal }),
  });
  return (
    <Moldura
      card={p.card}
      edicao={p.edicao}
      atualizar={{ aoAtualizar: () => void q.refetch(), atualizando: q.isFetching }}
    >
      {q.isPending ? (
        <Carregando rotulo={`Carregando ${p.card.titulo}`}>
          <Esqueleto className="h-20 w-full" />
        </Carregando>
      ) : q.isError ? (
        <EstadoErro mensagem={mensagem(q.error)} aoTentar={() => void q.refetch()} />
      ) : (
        <Dado card={p.card} dados={q.data} aoAbrirTarefa={p.aoAbrirTarefa} />
      )}
    </Moldura>
  );
}

const VAZIO = "Nenhuma tarefa neste recorte";

function Dado({
  card,
  dados,
  aoAbrirTarefa,
}: {
  card: Card;
  dados: DadosCard;
  aoAbrirTarefa: (id: string) => void;
}) {
  switch (dados.tipo) {
    case "valor":
      return <Valor dados={dados} />;
    case "tarefas":
      return <TarefasDoCard dados={dados} aoAbrirTarefa={aoAbrirTarefa} />;
    case "sprint":
      return card.tipo === "sprint" ? <SprintDoCard card={card} dados={dados} /> : null;
    case "metas":
      return <MetasDoCard dados={dados} />;
    case "serie":
      if (dados.serie.length === 0) return <EstadoVazio titulo={VAZIO} />;
      return <Grafico card={card} dados={fatias(dados.serie, card)} />;
    case "series": {
      const series = seriesDe(dados);
      if (series.every((s) => s.pontos.length === 0)) return <EstadoVazio titulo={VAZIO} />;
      if (card.tipo === "grafico" && card.forma === "linhas") {
        return <Linhas titulo={card.titulo} series={series} rotuloDoX={rotuloDoDia} />;
      }
      return <Grafico card={card} dados={fatiasDasSeries(series)} />;
    }
  }
}

function Valor({ dados }: { dados: Extract<DadosCard, { tipo: "valor" }> }) {
  return (
    <div className="flex flex-col gap-0.5">
      <p className="text-2xl font-semibold tabular-nums">{formatarValor(dados)}</p>
      {dados.unidade !== "tarefas" && dados.total !== undefined && (
        <p className="text-xs text-muted-foreground tabular-nums">
          {dados.total === 0
            ? "Nenhuma tarefa com esse número"
            : `em ${dados.total} ${dados.total === 1 ? "tarefa" : "tarefas"}`}
        </p>
      )}
    </div>
  );
}

// carga e tempo em barras; o gráfico na forma escolhida
function Grafico({ card, dados }: { card: Card; dados: Fatia[] }) {
  const props = { titulo: card.titulo, dados, formatar: formatoDoCard(card) };
  if (card.tipo !== "grafico") return <Barras {...props} />;
  switch (card.forma) {
    case "pizza":
      return <Pizza {...props} />;
    case "bateria":
      return <Bateria {...props} />;
    case "linhas":
      return (
        <Linhas
          titulo={card.titulo}
          formatar={props.formatar}
          series={[
            { rotulo: card.titulo, pontos: dados.map((d) => ({ x: d.rotulo, y: d.valor })) },
          ]}
        />
      );
    case "barras":
      return <Barras {...props} />;
  }
}
