import { EstadoVazio } from "@/ui/estado";
import { Linhas, numero, type Formatar } from "@/ui/grafico";

import type { CardPainel, DadosDeMetas, DadosDeSprint } from "../../api/paineis";
import { useSprintsDaPasta } from "../../api/sprints";
import { formatarDia } from "../../metas";
import { formatarMedida } from "../../sprints";
import { BarraDeProgresso } from "../metas/partes";

type CardSprint = Extract<CardPainel, { tipo: "sprint" }>;

// o dado do card não traz a medida da pasta: ela vem da config das sprints (mesma consulta da faixa da sprint)
function useFormatoDaPasta(pastaId: string): Formatar {
  const medida = useSprintsDaPasta(pastaId).data?.config.medida;
  return medida === undefined ? numero : (v) => formatarMedida(v, medida);
}

// burndown: total e concluído de cada sprint em linhas; velocidade: o número
export function SprintDoCard({ card, dados }: { card: CardSprint; dados: DadosDeSprint }) {
  const formatar = useFormatoDaPasta(card.pastaId);
  if (card.modo === "velocidade") {
    if (dados.velocidade === undefined || dados.velocidade === null) {
      return <EstadoVazio titulo="Nenhuma sprint fechada ainda" />;
    }
    return (
      <div className="flex flex-col gap-0.5">
        <p className="text-2xl font-semibold tabular-nums">{formatar(dados.velocidade)}</p>
        <p className="text-xs text-muted-foreground">por sprint, média das 3 últimas fechadas</p>
      </div>
    );
  }
  if (dados.sprints.length === 0) return <EstadoVazio titulo="Nenhuma sprint nesta pasta ainda" />;
  const x = (n: number) => String(n);
  const series = [
    { rotulo: "Total", pontos: dados.sprints.map((s) => ({ x: x(s.numero), y: s.total })) },
    {
      rotulo: "Concluído",
      pontos: dados.sprints.map((s) => ({ x: x(s.numero), y: s.concluido })),
    },
  ];
  return (
    <Linhas
      titulo={card.titulo}
      series={series}
      formatar={formatar}
      rotuloDoX={(n) => `Sprint ${n}`}
    />
  );
}

// uma barra por meta, na cor dela; a privada que a pessoa não vê já vem fora da lista
export function MetasDoCard({ dados }: { dados: DadosDeMetas }) {
  if (dados.metas.length === 0) return <EstadoVazio titulo="Nenhuma meta para mostrar" />;
  return (
    <ul className="flex flex-col gap-2.5">
      {dados.metas.map((m) => (
        <li key={m.id} className="flex flex-col gap-1 text-[13px]">
          <span className="flex items-baseline gap-2">
            <span className="text-xs text-muted-foreground tabular-nums">#{m.numero}</span>
            <span className="min-w-0 flex-1 truncate">{m.nome}</span>
            <span className="shrink-0 text-xs text-texto-2 tabular-nums">
              {m.prazo === undefined ? "Sem prazo" : `Prazo ${formatarDia(m.prazo)}`}
            </span>
          </span>
          <BarraDeProgresso progresso={m.progresso} cor={m.cor} rotulo={`Progresso de ${m.nome}`} />
        </li>
      ))}
    </ul>
  );
}
