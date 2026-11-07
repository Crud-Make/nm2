import type { CardPainel } from "../../api/paineis";
import { POR } from "./cards";
import { Escolha, Numero } from "./escolha";

type Grafico = Extract<CardPainel, { tipo: "grafico" }>;
type Tempo = NonNullable<Grafico["tempo"]>;

interface Props {
  card: Grafico;
  aoMudar: (c: CardPainel) => void;
}

const FORMAS = [
  ["barras", "Barras"],
  ["linhas", "Linhas"],
  ["pizza", "Pizza"],
  ["bateria", "Bateria"],
] as const;

const TEMPO_PADRAO: Tempo = { medida: "criadas", periodo: "semana", periodos: 8 };

// "no tempo" pede a medida e os períodos; sair dele tira a config de tempo
export function CamposDoGrafico({ card, aoMudar }: Props) {
  const mudarPor = (por: Grafico["por"]) => {
    const { tempo, ...resto } = card;
    aoMudar(por === "tempo" ? { ...resto, por, tempo: tempo ?? TEMPO_PADRAO } : { ...resto, por });
  };
  return (
    <>
      <div className="flex gap-2">
        <Escolha
          rotulo="Forma"
          valor={card.forma}
          opcoes={FORMAS}
          aoMudar={(forma) => aoMudar({ ...card, forma })}
        />
        <Escolha
          rotulo="Por"
          valor={card.por}
          opcoes={[...POR, ["tempo", "No tempo"]]}
          aoMudar={mudarPor}
        />
      </div>
      {card.por === "tempo" && (
        <NoTempo
          tempo={card.tempo ?? TEMPO_PADRAO}
          aoMudar={(tempo) => aoMudar({ ...card, tempo })}
        />
      )}
    </>
  );
}

function NoTempo({ tempo, aoMudar }: { tempo: Tempo; aoMudar: (t: Tempo) => void }) {
  return (
    <div className="flex gap-2">
      <Escolha
        rotulo="Tarefas"
        valor={tempo.medida}
        opcoes={[
          ["criadas", "Criadas"],
          ["concluidas", "Concluídas"],
        ]}
        aoMudar={(medida) => aoMudar({ ...tempo, medida })}
      />
      <Escolha
        rotulo="A cada"
        valor={tempo.periodo}
        opcoes={[
          ["dia", "Dia"],
          ["semana", "Semana"],
        ]}
        aoMudar={(periodo) => aoMudar({ ...tempo, periodo })}
      />
      <Numero
        rotulo="Períodos"
        valor={tempo.periodos}
        minimo={1}
        maximo={12}
        aoMudar={(periodos) => aoMudar({ ...tempo, periodos })}
      />
    </div>
  );
}
