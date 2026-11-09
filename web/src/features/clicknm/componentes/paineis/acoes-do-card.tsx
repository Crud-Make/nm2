import type { CardPainel } from "../../api/paineis";
import type { DonoVisualizacao } from "../../api/visualizacoes";
import { Flutuante } from "../visualizacoes/flutuante";
import type { DadosDoNo } from "../visualizacoes/use-dados-do-no";
import { guardar, mover, tirar } from "./cards";
import { EditorDoCard } from "./editor-do-card";

interface Props {
  card: CardPainel;
  cards: readonly CardPainel[];
  dono: DonoVisualizacao;
  dados: DadosDoNo;
  aoMudar: (cards: CardPainel[]) => void;
}

const BOTAO =
  "flex h-7 items-center rounded-md px-1.5 text-xs text-texto-2 hover:bg-pairar hover:text-foreground disabled:opacity-40";

// só aparece no modo de edição, para quem pode editar a visualização
export function AcoesDoCard({ card, cards, dono, dados, aoMudar }: Props) {
  return (
    <div className="flex items-center">
      <Mover card={card} cards={cards} aoMudar={aoMudar} />
      <Flutuante
        titulo={`Editar ${card.titulo}`}
        rotulo="Editar"
        largura="right-0 left-auto w-[36rem] max-w-[90vw]"
      >
        {(fechar) => (
          <EditorDoCard
            inicial={card}
            dono={dono}
            dados={dados}
            aoGuardar={(c) => {
              aoMudar(guardar(cards, c));
              fechar();
            }}
          />
        )}
      </Flutuante>
      <button type="button" className={BOTAO} onClick={() => aoMudar(tirar(cards, card.id))}>
        Tirar
      </button>
    </div>
  );
}

function Mover({ card, cards, aoMudar }: Pick<Props, "card" | "cards" | "aoMudar">) {
  const i = cards.findIndex((c) => c.id === card.id);
  const lados = [
    [-1, "antes", "←", i <= 0],
    [1, "depois", "→", i === cards.length - 1],
  ] as const;
  return lados.map(([delta, lado, seta, parado]) => (
    <button
      key={lado}
      type="button"
      className={BOTAO}
      aria-label={`Mover ${card.titulo} para ${lado}`}
      disabled={parado}
      onClick={() => aoMudar(mover(cards, card.id, delta))}
    >
      {seta}
    </button>
  ));
}
