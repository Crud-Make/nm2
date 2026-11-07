import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useConsultaDoPeriodo } from "../../api/periodo";
import type { PropsDaVisualizacao } from "../../api/visualizacoes";
import { MEDIDAS, hoje, inicioDaJanela, textoDoDia, type Escala } from "./escala";
import { AvisoDoTeto } from "../aviso-do-teto";
import { GradeDoGantt } from "./grade-do-gantt";

interface Props extends PropsDaVisualizacao {
  // a escala fica no rascunho da visualização, como o resto da config
  aoMudarEscala?: (escala: Escala) => void;
}

const ESCALAS: readonly { valor: Escala; rotulo: string }[] = [
  { valor: "dia", rotulo: "Dia" },
  { valor: "semana", rotulo: "Semana" },
  { valor: "mes", rotulo: "Mês" },
];

// a janela visível é o periodo da consulta; as dependências vêm junto para as setas
export function GanttDaVisualizacao(p: Props) {
  const escala = p.config.escala ?? "semana";
  const { dias } = MEDIDAS[escala];
  const [base, setBase] = useState(hoje);
  const inicio = inicioDaJanela(escala, base);
  const periodo = { de: textoDoDia(inicio), ate: textoDoDia(inicio + dias - 1) };
  const consulta = useConsultaDoPeriodo(p.dono, p.config, periodo, true);
  const andar = (sinal: number) => setBase((b) => b + sinal * Math.round(dias / 2));
  return (
    <div className="flex flex-col gap-2">
      <Ferramentas
        escala={escala}
        aoMudarEscala={p.aoMudarEscala}
        aoAndar={andar}
        aoHoje={() => setBase(hoje())}
      />
      {consulta.isPending ? (
        <Carregando rotulo="Carregando o Gantt">
          <Esqueleto className="h-40" />
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível carregar as tarefas deste período."
          aoTentar={() => void consulta.refetch()}
        />
      ) : (
        <>
          <AvisoDoTeto total={consulta.data.total} />
          <GradeDoGantt
            tarefas={consulta.data.tarefas}
            escala={escala}
            inicio={inicio}
            aoAbrirTarefa={p.aoAbrirTarefa}
          />
        </>
      )}
    </div>
  );
}

interface FerramentasProps {
  escala: Escala;
  aoMudarEscala: ((escala: Escala) => void) | undefined;
  aoAndar: (sinal: number) => void;
  aoHoje: () => void;
}

function Ferramentas(p: FerramentasProps) {
  return (
    <div className="flex flex-wrap items-center gap-2">
      <label className="flex items-center gap-1.5 text-xs text-muted-foreground">
        Escala
        <select
          value={p.escala}
          onChange={(e) => {
            const escolhida = ESCALAS.find((x) => x.valor === e.target.value);
            if (escolhida) p.aoMudarEscala?.(escolhida.valor);
          }}
          disabled={p.aoMudarEscala === undefined}
          className="h-7 rounded-md border border-input bg-card px-2 text-xs text-foreground"
        >
          {ESCALAS.map((e) => (
            <option key={e.valor} value={e.valor}>
              {e.rotulo}
            </option>
          ))}
        </select>
      </label>
      <Button variante="contorno" className="h-7" onClick={() => p.aoAndar(-1)}>
        Período anterior
      </Button>
      <Button variante="contorno" className="h-7" onClick={p.aoHoje}>
        Hoje
      </Button>
      <Button variante="contorno" className="h-7" onClick={() => p.aoAndar(1)}>
        Próximo período
      </Button>
    </div>
  );
}
