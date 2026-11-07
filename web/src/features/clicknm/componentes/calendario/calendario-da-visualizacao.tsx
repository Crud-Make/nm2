import { useState, type DragEvent } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useConsultaDoPeriodo, useMudarTarefa } from "../../api/periodo";
import type { TarefaNaLista } from "../../api/tipos";
import type { PropsDaVisualizacao } from "../../api/visualizacoes";
import { AvisoDoTeto } from "../aviso-do-teto";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import {
  andar,
  datasAoSoltar,
  hoje,
  periodoVisivel,
  rotuloDoPeriodo,
  semanasVisiveis,
  type Escala,
} from "./regras-do-calendario";
import { SemData } from "./sem-data";
import { SemanaDoCalendario, type Arraste } from "./semana-do-calendario";

interface Props extends PropsDaVisualizacao {
  aoMudarEscala: (escala: Escala) => void;
}

const ESCALAS: { valor: Escala; rotulo: string }[] = [
  { valor: "mes", rotulo: "Mês" },
  { valor: "semana", rotulo: "Semana" },
  { valor: "dia", rotulo: "Dia" },
];

const NOMES_DOS_DIAS = ["dom", "seg", "ter", "qua", "qui", "sex", "sáb"];

function useArrasteDeDatas(): Arraste & { erro: string | undefined } {
  const mudar = useMudarTarefa();
  const [pega, setPega] = useState<TarefaNaLista>();
  return {
    arrastando: pega !== undefined,
    erro: mensagemDoErro(mudar.error),
    pegar: (t) => (e: DragEvent<HTMLElement>) => {
      e.dataTransfer?.setData("text/plain", t.id);
      setPega(t);
    },
    soltar: (dia) => {
      setPega(undefined);
      if (pega === undefined) return;
      const corpo = datasAoSoltar(pega, dia);
      if (corpo !== undefined) mudar.mutate({ id: pega.id, corpo });
    },
    largar: () => setPega(undefined),
  };
}

export function CalendarioDaVisualizacao(props: Props) {
  const escala = props.config.escala ?? "mes";
  const [ancora, setAncora] = useState(hoje);
  const semanas = semanasVisiveis(escala, ancora);
  const arraste = useArrasteDeDatas();
  return (
    <div className="flex min-w-0 flex-col gap-2 p-2">
      <Navegacao
        escala={escala}
        rotulo={rotuloDoPeriodo(escala, ancora, semanas)}
        aoAndar={(sentido) => setAncora((a) => andar(escala, a, sentido))}
        aoHoje={() => setAncora(hoje())}
        aoMudarEscala={props.aoMudarEscala}
      />
      <ErroPerto texto={arraste.erro} />
      <div className="flex min-w-0 gap-3">
        <Grade {...props} escala={escala} ancora={ancora} semanas={semanas} arraste={arraste} />
        <SemData
          dono={props.dono}
          config={props.config}
          arraste={arraste}
          aoAbrir={props.aoAbrirTarefa}
        />
      </div>
    </div>
  );
}

interface NavegacaoProps {
  escala: Escala;
  rotulo: string;
  aoAndar: (sentido: 1 | -1) => void;
  aoHoje: () => void;
  aoMudarEscala: (escala: Escala) => void;
}

function Navegacao(p: NavegacaoProps) {
  return (
    <div role="toolbar" aria-label="Período do calendário" className="flex items-center gap-1">
      <Button
        variante="contorno"
        className="h-8 px-2"
        aria-label="Período anterior"
        onClick={() => p.aoAndar(-1)}
      >
        ‹
      </Button>
      <Button variante="contorno" className="h-8" onClick={p.aoHoje}>
        Hoje
      </Button>
      <Button
        variante="contorno"
        className="h-8 px-2"
        aria-label="Próximo período"
        onClick={() => p.aoAndar(1)}
      >
        ›
      </Button>
      <h2 className="ml-2 flex-1 text-sm font-medium first-letter:uppercase">{p.rotulo}</h2>
      {ESCALAS.map((e) => (
        <Button
          key={e.valor}
          variante={e.valor === p.escala ? "padrao" : "fantasma"}
          className="h-8 px-3"
          aria-pressed={e.valor === p.escala}
          onClick={() => p.aoMudarEscala(e.valor)}
        >
          {e.rotulo}
        </Button>
      ))}
    </div>
  );
}

interface GradeProps extends Props {
  escala: Escala;
  ancora: string;
  semanas: string[][];
  arraste: Arraste;
}

function Grade({ dono, config, escala, ancora, semanas, arraste, aoAbrirTarefa }: GradeProps) {
  const consulta = useConsultaDoPeriodo(dono, config, periodoVisivel(semanas));
  if (consulta.isPending) {
    return (
      <div className="flex-1">
        <Carregando rotulo="Carregando o calendário">
          <Esqueleto className="h-96" />
        </Carregando>
      </div>
    );
  }
  if (consulta.isError) {
    return (
      <div className="flex-1">
        <EstadoErro
          mensagem="Não foi possível carregar o calendário. Confira a conexão e tente de novo."
          aoTentar={() => void consulta.refetch()}
        />
      </div>
    );
  }
  return (
    <div className="flex min-w-0 flex-1 flex-col gap-1">
      <AvisoDoTeto total={consulta.data.total} />
      <Semanas
        {...{ escala, ancora, semanas, arraste, aoAbrirTarefa }}
        tarefas={consulta.data.tarefas}
      />
    </div>
  );
}

interface SemanasProps extends Omit<GradeProps, "dono" | "config" | "aoMudarEscala"> {
  tarefas: readonly TarefaNaLista[];
}

function Semanas({ escala, ancora, semanas, tarefas, arraste, aoAbrirTarefa }: SemanasProps) {
  const diaDeHoje = hoje();
  return (
    <div
      role="grid"
      aria-label="Calendário"
      className="min-w-0 flex-1 rounded-lg border-t border-l"
    >
      {escala !== "dia" && (
        <div role="row" className="grid grid-cols-7 border-r border-b text-xs text-texto-2">
          {NOMES_DOS_DIAS.map((d) => (
            <span key={d} role="columnheader" className="px-1.5 py-1">
              {d}
            </span>
          ))}
        </div>
      )}
      {semanas.map((dias) => (
        <SemanaDoCalendario
          key={dias[0]}
          dias={dias}
          tarefas={tarefas}
          mes={escala === "mes" ? ancora.slice(0, 7) : undefined}
          hoje={diaDeHoje}
          arraste={arraste}
          aoAbrir={aoAbrirTarefa}
        />
      ))}
    </div>
  );
}
